package rag

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/storage/chunkstore"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"encoding/json"
	"errors"
	"strings"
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
	ArticleCount  int64
	ChunkCount    int64
	EmbeddedCount int64
	SkippedCount  int64
	FailedCount   int64
	RemovedCount  int64
	Duration      time.Duration
}

// Indexer 文章->切片->MySQL->向量库
// 建索引和同步程序 将知识库（如文章等内容）整理成可查的资料
type Indexer struct {
	agentRepository *repo.AgentRepository
	embedder        Embedder
	chunkstore      chunkstore.VectorStore
	chunker         *Chunker
	cfg             IndexConfig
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

		if article.IsDeleted {
			if err := i.agentRepository.DeleteSourceChunks(ctx, repo.SourceTypeArticle, article.ArticleID); err != nil {
				logx.WithContext(ctx).Errorf("清理已删除的文章切片失败",
					logx.Field("article_id", article.ArticleID),
					logx.Field("error", err),
				)
				report.FailedCount++
				continue
			}
			_ = i.deleteVectoreStore(ctx, article.ArticleID)
			continue
		}

		contentHash := i.chunker.SourceHash(article.Title, article.Content)
		if oldHash, ok := hashes[article.ArticleID]; ok && oldHash == contentHash && !full {
			report.SkippedCount++
			continue
		}

		chunks, err := i.buildChunks(ctx, article, embedModel, report)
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

		// 回查数据库
		stored, err := i.agentRepository.ListChunksBySource(ctx, repo.SourceTypeArticle, article.ArticleID)
		if err != nil {
			logx.WithContext(ctx).Error("会查文章失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			report.FailedCount++
			continue
		}
		if len(stored) == 0 {
			_ = i.deleteVectoreStore(ctx, article.ArticleID)
			continue
		}
		if err := i.chunkstore.Upsert(ctx, i.toEntries(chunks)); err != nil {
			logx.WithContext(ctx).Error("写入向量数据库失败",
				logx.Field("article_id", article.ArticleID),
				logx.Field("error", err),
			)
			report.FailedCount++
		}
	}

	// 清理孤儿：先删向量库点 再删除MySQL行
	if orphanIDs, err := i.agentRepository.ListOrphanSourceIDs(ctx, repo.SourceTypeArticle); err != nil {
		logx.WithContext(ctx).Error("查询孤儿来源失败",
			logx.Field("error", err),
		)
	} else {
		for _, sourceID := range orphanIDs {
			_ = i.deleteVectoreStore(ctx, sourceID)
		}
	}
	if removed, err := i.agentRepository.DeleteOrphanChunks(ctx, repo.SourceTypeArticle); err != nil {
		logx.WithContext(ctx).Error("清理孤儿切片失败",
			logx.Field("error", err),
		)
	} else {
		report.RemovedCount = removed
	}

	report.Duration = time.Since(startTime)
	return report, nil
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
		logx.WithContext(ctx).Errorf("向量模型%s探测失败，本次只建词面索引：%w", m, err)
		return 0, nil
	}
	dim := len(vectors[0])

	if full {
		if err := i.chunkstore.Reset(ctx, dim); err != nil {
			return 0, err
		}
	}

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

// deleteVectoreStore 根据文章ID清理向量
func (i *Indexer) deleteVectoreStore(ctx context.Context, sourceID int64) error {
	if err := i.chunkstore.DeleteBySource(ctx, sourceID); err != nil {
		logx.WithContext(ctx).Errorf("删除向量库来源失败",
			logx.Field("source_id", sourceID),
			logx.Field("error", err),
		)
		return nil
	}
	return nil
}

// toEntries 把MySQL切片记录转换成向量库能接收的格式
func (i *Indexer) toEntries(chunks []model.AgentKnowledgeChunk) []chunkstore.Entry {
	entries := make([]chunkstore.Entry, 0, len(chunks))
	for _, chunk := range chunks {
		entries = append(entries, chunkstore.Entry{
			ID:         chunk.ID,
			SourceID:   chunk.SourceID,
			ChunkIndex: chunk.ChunkIndex,
			Title:      chunk.Title,
			Content:    chunk.Content,
			Vector:     chunk.Embedding,
		})
	}
	return entries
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
	embedModel string, report *SyncReport) ([]model.AgentKnowledgeChunk, error) {
	text := article.Content
	if tags := i.parseTags(article.Tags); len(tags) > 0 {
		text = strings.TrimSpace(text) + "\n\n标签" + strings.Join(tags, "、")
	}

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
				logx.WithContext(ctx).Errorf(
					"[%d:%d]切片向量化失败", start, end,
					logx.Field("article_title", article.Title),
					logx.Field("error", err),
				)
				report.FailedCount++
				continue
			}
			if len(batchVectors) != len(inputs) {
				report.FailedCount++
				continue
			}

			// 将生成的向量放回它们在整篇文章中对应的位置 在向量数组的位置加上在总体数组的起步位置
			for i := range batchVectors {
				vectors[start+i] = batchVectors[i]
			}
		}
	}

	contentHash := i.chunker.SourceHash(article.Title, article.Content)
	chunks := make([]model.AgentKnowledgeChunk, 0, len(pieces))
	for ix, piece := range pieces {
		chunk := model.AgentKnowledgeChunk{
			SourceType:   repo.SourceTypeArticle,
			SourceID:     article.ArticleID,
			ChunkIndex:   piece.Index,
			Title:        article.Title,
			Content:      article.Content,
			CharCount:    piece.CharCount,
			SourceHash:   contentHash,
			SourceUpdate: article.UpdatedAt,
		}
		if len(vectors[ix]) > 0 {
			chunk.Embedding = vectors[ix]
			chunk.EmbedModel = embedModel
			report.EmbeddedCount++
		}
		chunks = append(chunks, chunk)
	}
	return chunks, nil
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
