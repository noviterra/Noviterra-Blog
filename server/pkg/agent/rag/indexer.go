package rag

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/storage/chunkstore"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type IndexConfig struct {
	ChunkSize       int  // 每段取多少个字符
	ChunkOverlap    int  // 相邻字段希望重复多少个字符
	EmbedBatch      int  // 以此给Embedding模型多个段文本
	MaxChunks       int  // 内存索引在启动时从MySQL读取多少条数据
	EnableEmbedding bool // 是否切片生成向量
}

func (c IndexConfig) withDefault() IndexConfig {
	if c.ChunkSize <= 0 {
		c.ChunkSize = DefaultChunkSize
	}
	if c.ChunkOverlap <= 0 {
		c.ChunkOverlap = DefaultChunkOverlap
	}
	if c.ChunkOverlap >= c.ChunkSize {
		c.ChunkOverlap = c.ChunkSize / 4
	}
	if c.EmbedBatch <= 0 {
		c.EmbedBatch = 16
	}
	if c.MaxChunks <= 0 {
		c.MaxChunks = 20000
	}
	return c
}

// SyncReport 当前同步的结果单
type SyncReport struct {
	ArticleCount       int64
	ChunkCount         int64
	EmbeddedCount      int64
	SkippedCount       int64
	FailedCount        int64
	RemovedCount       int64
	VectorRemovedCount int64
	Duration           time.Duration
}

// BlogInputReport 手动输入知识库内容的处理结果
type BlogInputReport struct {
	BlogID        int64
	ChunkCount    int64
	EmbeddedCount int64
}

// indexRepository 汇总索引器需要的数据访问能力，方便测试时替换存储实现。
type indexRepository interface {
	GetIndexWatermark(ctx context.Context, sourceType string) (int64, error)
	GetSourceHashes(ctx context.Context, sourceType string) (map[int64]string, error)
	ListArticlesForIndex(ctx context.Context,
		updateAfter int64, limit int) ([]model.ArticleIndexSource, error)
	DeleteSourceChunks(ctx context.Context, sourceType string, sourceID int64) error
	ReplaceSourceChunks(ctx context.Context,
		sourceType string, sourceID int64, chunks []model.AgentKnowledgeChunk) error
	ListChunksBySource(ctx context.Context,
		sourceType string, sourceID int64) ([]model.AgentKnowledgeChunk, error)
	ListIndexedSourceIDs(ctx context.Context) ([]int64, error)
	ListOrphanSourceIDs(ctx context.Context, sourceType string) ([]int64, error)
	DeleteOrphanChunks(ctx context.Context, sourceType string) (int64, error)
	CountChunks(ctx context.Context) (int64, error)
	LoadChunks(ctx context.Context, offset, limit int) ([]model.AgentKnowledgeChunk, error)
}

// Indexer 文章->切片->MySQL->向量库
// 建索引和同步程序 将知识库（如文章等内容）整理成可查的资料
type Indexer struct {
	agentRepository indexRepository
	embedder        Embedder
	chunkstore      chunkstore.VectorStore
	chunker         *Chunker
	cfg             IndexConfig
	mu              sync.Mutex
}

func NewIndexer(
	agentRepository *repo.AgentRepository,
	embedder Embedder,
	chunkStore chunkstore.VectorStore,
	chunker *Chunker,
	cfg IndexConfig,
) *Indexer {
	return &Indexer{
		agentRepository: agentRepository,
		embedder:        embedder,
		chunkstore:      chunkStore,
		chunker:         chunker,
		cfg:             cfg.withDefault(),
	}
}

// Sync 构建/更新知识库
// full=false 按updated_at水位+内容指纹增量
// full=true 重建全部切片 按向量模型后必须全量
func (i *Indexer) Sync(ctx context.Context, full bool) (*SyncReport, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	startTime := time.Now()
	report := &SyncReport{}

	// 向量库结构准备
	dim, err := i.ensureStore(ctx, full)
	if err != nil {
		return nil, err
	}

	watermark := int64(0)
	if !full {
		value, err := i.agentRepository.GetIndexWatermark(ctx, repo.SourceTypeArticle)
		if err != nil {
			return nil, err
		}
		watermark = value
	}

	hashes, err := i.agentRepository.GetSourceHashes(ctx, repo.SourceTypeArticle)
	if err != nil {
		return nil, err
	}

	embedModel := ""
	if dim > 0 && i.cfg.EnableEmbedding && i.embedder != nil {
		embedModel = strings.TrimSpace(i.embedder.Model(ctx))
	}

	articles, err := i.agentRepository.ListArticlesForIndex(ctx, watermark, 0)
	if err != nil {
		return nil, err
	}

	for _, article := range articles {
		report.ArticleCount++

		if article.IsDeleted || article.Status != model.ArticlePublished {
			// 先删向量再删切片，Qdrant 失败时 MySQL 记录仍在，下次同步可以继续重试。
			if err := i.deleteVectorStore(ctx, article.ArticleID); err != nil {
				report.FailedCount++
				continue
			}
			report.VectorRemovedCount++
			if err := i.agentRepository.DeleteSourceChunks(ctx, repo.SourceTypeArticle, article.ArticleID); err != nil {
				logx.WithContext(ctx).Error("清理不可检索文章的切片失败",
					logx.Field("article_id", article.ArticleID),
					logx.Field("status", article.Status),
					logx.Field("is_deleted", article.IsDeleted),
					logx.Field("error", err),
				)
				report.FailedCount++
			}
			continue
		}

		sourceText := i.sourceText(article)
		contentHash := i.chunker.SourceHash(article.Title, sourceText)
		if oldHash, ok := hashes[article.ArticleID]; ok && oldHash == contentHash && !full {
			report.SkippedCount++
			continue
		}

		chunks, err := i.buildChunks(ctx, article, embedModel)
		if err != nil {
			logx.WithContext(ctx).Error("构建文章切片失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			report.FailedCount++
			continue
		}

		if err := i.agentRepository.ReplaceSourceChunks(ctx, repo.SourceTypeArticle, article.ArticleID, chunks); err != nil {
			logx.WithContext(ctx).Error("写入文章切片失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			report.FailedCount++
			continue
		}
		report.ChunkCount += int64(len(chunks))

		stored, err := i.agentRepository.ListChunksBySource(ctx, repo.SourceTypeArticle, article.ArticleID)
		if err != nil {
			logx.WithContext(ctx).Error("回查文章切片失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			report.FailedCount++
			continue
		}
		if len(stored) == 0 {
			if err := i.deleteVectorStore(ctx, article.ArticleID); err != nil {
				report.FailedCount++
			} else {
				report.VectorRemovedCount++
			}
			continue
		}

		if err := i.deleteVectorStore(ctx, article.ArticleID); err != nil {
			i.markSourcePending(ctx, article.ArticleID, chunks)
			report.FailedCount++
			continue
		}
		if err := i.chunkstore.Upsert(ctx, i.toEntries(chunks)); err != nil {
			logx.WithContext(ctx).Error("写入向量数据库失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			i.markSourcePending(ctx, article.ArticleID, chunks)
			report.FailedCount++
			continue
		}
		for _, chunk := range chunks {
			if len(chunk.Embedding) > 0 {
				report.EmbeddedCount++
			}
		}
	}

	i.cleanupOrphanArticleChunks(ctx, report)
	i.cleanupVectorStoreOrphans(ctx, report)

	report.Duration = time.Since(startTime)
	return report, nil
}

// cleanupOrphanArticleChunks 清理文章已删除、未发布或原文已不存在时留下的切片。
// 仍保持先删 Qdrant、再删 MySQL，避免 Qdrant 删除失败后失去重试依据。
func (i *Indexer) cleanupOrphanArticleChunks(ctx context.Context, report *SyncReport) {
	if orphanIDs, err := i.agentRepository.ListOrphanSourceIDs(ctx, repo.SourceTypeArticle); err != nil {
		logx.WithContext(ctx).Error("查询孤儿来源失败",
			logx.Field("error", err),
		)
		report.FailedCount++
	} else {
		vectorCleanupOK := true
		for _, sourceID := range orphanIDs {
			if err := i.deleteVectorStore(ctx, sourceID); err != nil {
				vectorCleanupOK = false
				report.FailedCount++
				continue
			}
			report.VectorRemovedCount++
		}
		if vectorCleanupOK {
			if removed, err := i.agentRepository.DeleteOrphanChunks(ctx, repo.SourceTypeArticle); err != nil {
				logx.WithContext(ctx).Error("清理孤儿切片失败",
					logx.Field("error", err),
				)
				report.FailedCount++
			} else {
				report.RemovedCount += removed
			}
		}
	}
}

// cleanupVectorStoreOrphans 用 MySQL 中仍存在的切片来源核对 Qdrant。
// 数据库已经清空或文章被彻底删除时，Qdrant 中的历史来源也会在这里被移除。
func (i *Indexer) cleanupVectorStoreOrphans(ctx context.Context, report *SyncReport) {
	indexedIDs, err := i.agentRepository.ListIndexedSourceIDs(ctx)
	if err != nil {
		logx.WithContext(ctx).Error("读取知识库有效来源失败",
			logx.Field("error", err),
		)
		report.FailedCount++
		return
	}
	vectorIDs, err := i.chunkstore.ListSourceIDs(ctx)
	if err != nil {
		logx.WithContext(ctx).Error("读取向量库来源失败",
			logx.Field("error", err),
		)
		report.FailedCount++
		return
	}

	validIDs := make(map[int64]struct{}, len(indexedIDs))
	for _, sourceID := range indexedIDs {
		validIDs[sourceID] = struct{}{}
	}
	for _, sourceID := range vectorIDs {
		if _, ok := validIDs[sourceID]; ok {
			continue
		}
		if err := i.deleteVectorStore(ctx, sourceID); err != nil {
			report.FailedCount++
			continue
		}
		report.VectorRemovedCount++
	}
}

// InputBlogData 将手动输入的知识库内容切片、向量化并同步写入数据库和向量库。
func (i *Indexer) InputBlogData(ctx context.Context,
	blogID int64,
	title string,
	content string,
) (*BlogInputReport, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if blogID <= 0 {
		return nil, errors.New("知识库内容ID无效")
	}
	if title == "" || content == "" {
		return nil, errors.New("知识库标题和正文不能为空")
	}
	if len([]rune(title)) > 255 {
		return nil, errors.New("知识库标题不能超过255个字符")
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	dim, err := i.ensureStore(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("准备向量存储失败：%w", err)
	}

	embedModel := ""
	if dim > 0 && i.cfg.EnableEmbedding && i.embedder != nil {
		embedModel = strings.TrimSpace(i.embedder.Model(ctx))
	}

	source := model.ArticleIndexSource{
		ArticleID: blogID,
		Title:     title,
		Content:   content,
		UpdatedAt: time.Now().Unix(),
	}
	chunks, err := i.buildChunks(ctx, source, embedModel)
	if err != nil {
		return nil, fmt.Errorf("构建知识库切片失败：%w", err)
	}
	if len(chunks) == 0 {
		return nil, errors.New("知识库正文切片结果为空")
	}

	// buildChunks 与文章索引共用，构建完成后统一标记为 blog，避免影响文章同步。
	for index := range chunks {
		chunks[index].SourceType = repo.SourceTypeBlog
	}

	if err := i.agentRepository.ReplaceSourceChunks(
		ctx, repo.SourceTypeBlog, blogID, chunks,
	); err != nil {
		return nil, fmt.Errorf("写入知识库切片失败：%w", err)
	}

	if err := i.chunkstore.Upsert(ctx, i.toEntries(chunks)); err != nil {
		logx.WithContext(ctx).Error("写入博客向量数据库失败",
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
		// 向量库可能已写入部分批次，失败时同步清理数据库和向量库，避免留下不一致数据。
		i.rollbackBlogData(ctx, blogID)
		return nil, fmt.Errorf("写入向量数据库失败：%w", err)
	}

	report := &BlogInputReport{
		BlogID:     blogID,
		ChunkCount: int64(len(chunks)),
	}
	for _, chunk := range chunks {
		if len(chunk.Embedding) > 0 {
			report.EmbeddedCount++
		}
	}
	return report, nil
}

// DeleteBlogData 同步删除向量库与数据库中的手动知识库内容，不做软删除。
func (i *Indexer) DeleteBlogData(ctx context.Context, blogID int64) error {
	if blogID <= 0 {
		return errors.New("知识库内容ID无效")
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	// 先删向量再删数据库，避免 Qdrant 失败时已删除内容仍能被语义召回。
	if err := i.deleteVectorStore(ctx, blogID); err != nil {
		return err
	}
	if err := i.agentRepository.DeleteSourceChunks(
		ctx, repo.SourceTypeBlog, blogID,
	); err != nil {
		logx.WithContext(ctx).Error("删除知识库博客切片失败",
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
		return fmt.Errorf("删除数据库切片失败：%w", err)
	}
	return nil
}

// Warm 启动预热
func (i *Indexer) Warm(ctx context.Context) error {
	if !i.chunkstore.Persistent() {
		return i.reloadMemory(ctx)
	}

	dim, err := i.ensureStore(ctx, false)
	if err != nil {
		return err
	}

	count, err := i.chunkstore.Count(ctx)
	if err != nil {
		return err
	}
	logx.WithContext(ctx).Info("向量库就绪",
		logx.Field("driver", i.chunkstore.Name()),
		logx.Field("dim", dim),
		logx.Field("points", count),
	)

	if dim == 0 || count > 0 {
		return nil
	}

	mysqlCount, err := i.agentRepository.CountChunks(ctx)
	if err != nil {
		return err
	}
	if mysqlCount == 0 {
		return nil
	}

	logx.WithContext(ctx).Infof("向量库为空但MySQL已有%d条切片", mysqlCount)
	_, err = i.Sync(ctx, true)
	return err
}

// ============================================================== 结构体内部私有方法 ==============================================

// ensureStore 确认模型向量有多长 并准备向量库
func (i *Indexer) ensureStore(ctx context.Context, full bool) (int, error) {
	if !i.cfg.EnableEmbedding || i.embedder == nil {
		return 0, nil
	}

	m := strings.TrimSpace(i.embedder.Model(ctx))
	if m == "" {
		return 0, nil
	}

	// 模型测试
	vectors, err := i.embedder.Embed(ctx, []string{"dimension-prode"})
	if err != nil || len(vectors) != 1 || len(vectors[0]) == 0 {
		if err == nil {
			err = errors.New("向量模型未返回有效向量")
		}
		return 0, fmt.Errorf("向量模型%s探测失败：%w", m, err)
	}
	dim := len(vectors[0])

	err = i.chunkstore.EnsureCollection(ctx, dim)
	if errors.Is(err, chunkstore.ErrDimMismatch) {
		logx.WithContext(ctx).Infof("检测到向量维度变化（%w），自动全量重建", err)
		if err := i.chunkstore.Reset(ctx, dim); err != nil {
			return 0, err
		}
		return dim, nil
	}
	if err != nil {
		return 0, err
	}
	return dim, nil
}

// deleteVectorStore 根据文章ID清理向量
func (i *Indexer) deleteVectorStore(ctx context.Context, sourceID int64) error {
	if err := i.chunkstore.DeleteBySource(ctx, sourceID); err != nil {
		logx.WithContext(ctx).Errorf("删除向量库来源失败",
			logx.Field("source_id", sourceID),
			logx.Field("error", err),
		)
		return fmt.Errorf("删除向量库来源失败：%w", err)
	}
	return nil
}

// markSourcePending 标记来源需要在下一轮同步中重试向量写入。
func (i *Indexer) markSourcePending(ctx context.Context,
	articleID int64,
	chunks []model.AgentKnowledgeChunk,
) {
	for index := range chunks {
		chunks[index].SourceHash = ""
	}
	if err := i.agentRepository.ReplaceSourceChunks(
		ctx, repo.SourceTypeArticle, articleID, chunks,
	); err != nil {
		logx.WithContext(ctx).Error("标记文章向量待重试失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
	}
}

// rollbackBlogData 清理本次输入失败时可能残留的数据库和向量数据。
func (i *Indexer) rollbackBlogData(ctx context.Context, blogID int64) {
	if err := i.chunkstore.DeleteBySource(ctx, blogID); err != nil {
		logx.WithContext(ctx).Error("回滚博客向量数据失败",
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
	}
	if err := i.agentRepository.DeleteSourceChunks(
		ctx, repo.SourceTypeBlog, blogID,
	); err != nil {
		logx.WithContext(ctx).Error("回滚博客切片数据失败",
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
	}
}

// toEntries 把MySQL切片记录转换成向量库能接收的格式
func (i *Indexer) toEntries(chunks []model.AgentKnowledgeChunk) []chunkstore.Entry {
	entries := make([]chunkstore.Entry, 0, len(chunks))
	for _, chunk := range chunks {
		entries = append(entries, chunkstore.Entry{
			ID:         vectorPointID(chunk.SourceID, chunk.ChunkIndex),
			SourceID:   chunk.SourceID,
			ChunkIndex: chunk.ChunkIndex,
			Title:      chunk.Title,
			Content:    chunk.Content,
			Vector:     chunk.Embedding,
		})
	}
	return entries
}

// vectorPointID 生成稳定的向量点ID，避免MySQL切片重建后留下旧向量。
func vectorPointID(sourceID int64, chunkIndex int) int64 {
	var raw [16]byte
	binary.LittleEndian.PutUint64(raw[:8], uint64(sourceID))
	binary.LittleEndian.PutUint64(raw[8:], uint64(chunkIndex))
	hash := fnv.New64a()
	_, _ = hash.Write(raw[:])
	return int64(hash.Sum64() & (1<<63 - 1))
}

// reloadMemory 从MySQL中恢复内存索引
func (i *Indexer) reloadMemory(ctx context.Context) error {
	total, err := i.agentRepository.CountChunks(ctx)
	if err != nil {
		return err
	}
	if total == 0 {
		return i.chunkstore.ReplaceAll(ctx, nil)
	}
	if total > int64(i.cfg.MaxChunks) {
		logx.WithContext(ctx).Errorf("切片数%d超过内存索引上限%d，请调大Agent.MaxChunks", total, i.cfg.MaxChunks)
		total = int64(i.cfg.MaxChunks)
	}

	const pageSize = 500
	entries := make([]chunkstore.Entry, 0, total)
	for offset := 0; offset < int(total); offset += pageSize {
		limit := pageSize
		if offset+limit > int(total) {
			limit = int(total) - offset
		}
		rows, err := i.agentRepository.LoadChunks(ctx, offset, limit)
		if err != nil {
			return err
		}
		entries = append(entries, i.toEntries(rows)...)
		if len(rows) < limit {
			break
		}
	}
	return i.chunkstore.ReplaceAll(ctx, entries)
}

// buildChunks 把一篇文章变成可以入库的切片
func (i *Indexer) buildChunks(ctx context.Context, article model.ArticleIndexSource,
	embedModel string) ([]model.AgentKnowledgeChunk, error) {
	text := i.sourceText(article)

	// 将文章正文分割为多个片段
	pieces := i.chunker.Split(text, i.cfg.ChunkSize, i.cfg.ChunkOverlap)
	if len(pieces) == 0 {
		return nil, nil
	}

	vectors := make([][]float32, len(pieces))
	if embedModel != "" {
		// 单个循环处理部分文章片段
		for start := 0; start < len(pieces); start += i.cfg.EmbedBatch {
			end := start + i.cfg.EmbedBatch
			if end > len(pieces) {
				end = len(pieces)
			}

			inputs := make([]string, 0, end-start)
			for _, piece := range pieces[start:end] {
				inputs = append(inputs, i.chunker.EmbedInput(article.Title, piece.Content))
			}

			// 对部分片段进行向量化 生成数字标签vector
			batchVectors, err := i.embedder.Embed(ctx, inputs)
			if err != nil {
				return nil, fmt.Errorf("切片[%d:%d]向量化失败：%w", start, end, err)
			}
			if len(batchVectors) != len(inputs) {
				return nil, fmt.Errorf(
					"切片[%d:%d]向量数量不匹配：期望 %d，实际 %d",
					start, end, len(inputs), len(batchVectors),
				)
			}

			// 将生成的向量放回它们在整篇文章中对应的位置 在向量数组的位置加上在总体数组的起步位置
			for i := range batchVectors {
				vectors[start+i] = batchVectors[i]
			}
		}
	}

	contentHash := i.chunker.SourceHash(article.Title, text)
	chunks := make([]model.AgentKnowledgeChunk, 0, len(pieces))
	for ix, piece := range pieces {
		chunk := model.AgentKnowledgeChunk{
			SourceType:   repo.SourceTypeArticle,
			SourceID:     article.ArticleID,
			ChunkIndex:   piece.Index,
			Title:        article.Title,
			Content:      piece.Content,
			CharCount:    piece.CharCount,
			SourceHash:   contentHash,
			SourceUpdate: article.UpdatedAt,
		}
		if len(vectors[ix]) > 0 {
			chunk.Embedding = vectors[ix]
			chunk.EmbedModel = embedModel
		}
		chunks = append(chunks, chunk)
	}
	return chunks, nil
}

func (i *Indexer) sourceText(article model.ArticleIndexSource) string {
	text := strings.TrimSpace(article.Content)
	if tags := i.parseTags(article.Tags); len(tags) > 0 {
		text += "\n\n标签" + strings.Join(tags, "、")
	}
	return text
}

// parseTags 把标签JSON读成字符串切片
func (i *Indexer) parseTags(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return nil
	}
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			out = append(out, tag)
		}
	}
	return out
}
