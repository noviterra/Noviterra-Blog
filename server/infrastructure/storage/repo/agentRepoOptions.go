package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"Noviterra/server/domain/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultAgentModelID = 1
	SourceTypeArticle   = "article"
	SourceTypeBlog      = "blog"
)

var (
	ErrModelConfigMissing = errors.New("站点助手尚未配置模型")
	ErrAgentDisabled      = errors.New("站点助手已关闭")
)

const agentSessionWriteBatchSize = 100

type AgentRepository struct {
	db *gorm.DB
}

type KnowledgeCatalogItem struct {
	SourceID     int64  `gorm:"column:source_id"`
	Title        string `gorm:"column:title"`
	Content      string `gorm:"column:content"`
	SourceUpdate int64  `gorm:"column:source_update"`
}

func NewAgentRepository(repoConfig RepoConfig, field string) *AgentRepository {
	return &AgentRepository{
		db: NewDB(repoConfig, field),
	}
}

// ========================================= 模型配置 =========================================

// GetModelConfig 得到模型配置
func (ar *AgentRepository) GetModelConfig(ctx context.Context) (*model.AgentModelConfig, error) {
	cfg := new(model.AgentModelConfig)
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentModelConfig{}).
		Where("id = ?", defaultAgentModelID).
		First(cfg).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrModelConfigMissing
		}
		return nil, fmt.Errorf("读取站点助手模型配置失败：%w", err)
	}
	return cfg, nil
}

// SaveModelConfig 保存模型配置
func (ar *AgentRepository) SaveModelConfig(ctx context.Context,
	cfg *model.AgentModelConfig) error {
	if cfg == nil {
		return errors.New("模型配置为空")
	}

	cfg.ID = defaultAgentModelID

	if err := ar.db.WithContext(ctx).
		Model(&model.AgentModelConfig{}).
		Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(cfg).
		Error; err != nil {
		return fmt.Errorf("保存站点助手模型配置失败：%w", err)
	}
	return nil
}

// SetModelEnabled 独立切换站点助手对话开关，不修改模型凭据。
func (ar *AgentRepository) SetModelEnabled(ctx context.Context, enabled bool) error {
	result := ar.db.WithContext(ctx).
		Model(&model.AgentModelConfig{}).
		Where("id = ?", defaultAgentModelID).
		Update("enabled", enabled)
	if result.Error != nil {
		return fmt.Errorf("更新站点助手开关失败：%w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrModelConfigMissing
	}
	return nil
}

// =========================================== 知识库真实存储 ===============================================

// ReplaceSourceChunks 用新切片替换一篇文章的全部旧切片
func (ar *AgentRepository) ReplaceSourceChunks(ctx context.Context,
	sourceType string,
	sourceID int64,
	chunks []model.AgentKnowledgeChunk,
) error {
	return ar.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("source_type = ? AND source_id = ?", sourceType, sourceID).
			Delete(&model.AgentKnowledgeChunk{}).Error; err != nil {
			return fmt.Errorf("清理旧切片失败：%w", err)
		}
		if len(chunks) == 0 {
			return nil
		}
		if err := tx.CreateInBatches(chunks, 100).Error; err != nil {
			return fmt.Errorf("写入新切片失败：%w", err)
		}
		return nil
	})
}

// DeleteSourceChunks 只删除指定文章的切片
func (ar *AgentRepository) DeleteSourceChunks(ctx context.Context,
	sourceType string,
	sourceID int64,
) error {
	if err := ar.db.WithContext(ctx).
		Where("source_type = ? AND source_id = ?", sourceType, sourceID).
		Delete(&model.AgentKnowledgeChunk{}).
		Error; err != nil {
		return fmt.Errorf("删除来源切片失败：%w", err)
	}
	return nil
}

// ListChunksBySource 读取一篇文章的全部切片
func (ar *AgentRepository) ListChunksBySource(ctx context.Context,
	sourceType string,
	sourceID int64,
) ([]model.AgentKnowledgeChunk, error) {
	var chunks []model.AgentKnowledgeChunk
	if err := ar.db.WithContext(ctx).
		Where("source_type = ? AND source_id = ?", sourceType, sourceID).
		Order("chunk_index ASC").
		Find(&chunks).Error; err != nil {
		return nil, fmt.Errorf("读取来源切片失败：%w", err)
	}
	return chunks, nil
}

// ListIndexedSourceIDs 读取切片表中仍然存在的全部来源ID。
// article 和 blog 都以切片表为准，供 Qdrant 清理数据库中已经不存在的来源。
func (ar *AgentRepository) ListIndexedSourceIDs(ctx context.Context) ([]int64, error) {
	var ids []int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Distinct().
		Where("source_type IN ?", []string{SourceTypeArticle, SourceTypeBlog}).
		Pluck("source_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("读取知识库有效来源失败：%w", err)
	}
	return ids, nil
}

// ListChunksBySourceType 按来源类型读取全部切片，供后台查看手动输入的知识库内容。
func (ar *AgentRepository) ListChunksBySourceType(ctx context.Context,
	sourceType string,
) ([]model.AgentKnowledgeChunk, error) {
	var chunks []model.AgentKnowledgeChunk
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Select("source_id, chunk_index, title, content").
		Where("source_type = ?", sourceType).
		Order("source_id ASC, chunk_index ASC").
		Find(&chunks).Error; err != nil {
		return nil, fmt.Errorf("读取知识库来源切片失败：%w", err)
	}
	return chunks, nil
}

// ListKnowledgeCatalog 读取知识库中每个来源的首个切片，用于给站点助手提供真实文章目录。
func (ar *AgentRepository) ListKnowledgeCatalog(ctx context.Context,
	sourceType string,
	limit int,
) ([]KnowledgeCatalogItem, error) {
	if limit <= 0 {
		limit = 12
	}
	var items []KnowledgeCatalogItem
	query := ar.db.WithContext(ctx).
		Table("agent_knowledge_chunk AS chunks").
		Select("chunks.source_id, chunks.title, chunks.content, chunks.source_update").
		Where("chunks.source_type = ? AND chunks.chunk_index = ?", sourceType, 0)
	if sourceType == SourceTypeArticle {
		query = query.
			Joins("JOIN article ON article.article_id = chunks.source_id").
			Where("article.is_deleted = ? AND article.status = ?", false, model.ArticlePublished)
	}
	if err := query.
		Order("chunks.source_update DESC, chunks.source_id DESC").
		Limit(limit).
		Scan(&items).Error; err != nil {
		return nil, fmt.Errorf("读取知识库来源概览失败：%w", err)
	}
	return items, nil
}

// CountIndexedSources 统计某一来源类型下已入库的来源数量。
func (ar *AgentRepository) CountIndexedSources(ctx context.Context,
	sourceType string,
) (int64, error) {
	var count int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Where("source_type = ?", sourceType).
		Distinct("source_id").
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计知识库来源数量失败：%w", err)
	}
	return count, nil
}

// GetSourceTypes 批量读取来源类型，供回答展示前区分文章与手动输入内容。
func (ar *AgentRepository) GetSourceTypes(ctx context.Context,
	sourceIDs []int64,
) (map[int64]string, error) {
	sourceTypes := make(map[int64]string, len(sourceIDs))
	if len(sourceIDs) == 0 {
		return sourceTypes, nil
	}

	var rows []struct {
		SourceID   int64
		SourceType string
	}
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Select("source_id, MIN(source_type) AS source_type").
		Where("source_id IN ?", sourceIDs).
		Group("source_id").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("读取知识库来源类型失败：%w", err)
	}
	for _, row := range rows {
		sourceTypes[row.SourceID] = row.SourceType
	}
	return sourceTypes, nil
}

// LoadChunks 分页读取整个数据库
func (ar *AgentRepository) LoadChunks(ctx context.Context,
	offset, limit int,
) ([]model.AgentKnowledgeChunk, error) {
	var chunks []model.AgentKnowledgeChunk
	if err := ar.db.WithContext(ctx).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&chunks).Error; err != nil {
		return nil, fmt.Errorf("加载知识库切片失败：%w", err)
	}
	return chunks, nil
}

// CountChunks 统计切片总数
func (ar *AgentRepository) CountChunks(ctx context.Context) (int64, error) {
	var total int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Count(&total).
		Error; err != nil {
		return 0, fmt.Errorf("统计知识库切片数量失败：%w", err)
	}
	return total, nil
}

// GetSourceHashes 读取每篇文章已经入库的指纹
// 类似文章ID 文章ID是一篇文章的身份凭证
// 指纹是用来判断 这个文章和上次入库相比 内容变了吗  文章如果修改了内容or标题 指纹都会变化
func (ar *AgentRepository) GetSourceHashes(ctx context.Context,
	sourceType string,
) (map[int64]string, error) {
	var rows []struct {
		SourceID   int64
		SourceHash string
	}
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Select("source_id, MIN(source_hash) AS source_hash").
		Where("source_type = ?", sourceType).
		Group("source_id").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("读取知识库指纹失败：%w", err)
	}
	hashes := make(map[int64]string, len(rows))
	for _, row := range rows {
		hashes[row.SourceID] = row.SourceHash
	}
	return hashes, nil
}

// GetIndexWatermark 读取已经入库的最大的来源更新时间
func (ar *AgentRepository) GetIndexWatermark(ctx context.Context,
	sourceType string,
) (int64, error) {
	var watermark int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Select("COALESCE(MAX(source_update), 0)").
		Where("source_type = ?", sourceType).
		Scan(&watermark).Error; err != nil {
		return 0, fmt.Errorf("读取知识库水位失败：%w", err)
	}
	return watermark, nil
}

// ListOrphanSourceIDs 找出原文已不存在、已删除或不再发布，但切片还在的文章 ID。
func (ar *AgentRepository) ListOrphanSourceIDs(ctx context.Context,
	sourceType string,
) ([]int64, error) {
	var ids []int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Where("source_type = ? AND "+
			"source_id NOT IN (SELECT article_id FROM article WHERE is_deleted = ? AND status = ?)",
			sourceType, false, model.ArticlePublished).
		Distinct().
		Pluck("source_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("查询孤儿来源失败：%w", err)
	}
	return ids, nil
}

// DeleteOrphanChunks 真正清理这些残片
func (ar *AgentRepository) DeleteOrphanChunks(ctx context.Context,
	sourceType string,
) (int64, error) {
	result := ar.db.WithContext(ctx).
		Where("source_type = ? AND "+
			"source_id NOT IN (SELECT article_id FROM article WHERE is_deleted = ? AND status = ?)",
			sourceType, false, model.ArticlePublished).
		Delete(&model.AgentKnowledgeChunk{})
	if result.Error != nil {
		return 0, fmt.Errorf("清理孤儿切片失败：%w", result.Error)
	}
	return result.RowsAffected, nil
}

// ListArticlesForIndex 从原文表中取出待处理的文章
func (ar *AgentRepository) ListArticlesForIndex(ctx context.Context,
	updateAfter int64,
	limit int,
) ([]model.ArticleIndexSource, error) {
	var rows []model.ArticleIndexSource

	query := ar.db.WithContext(ctx).
		Table("article").
		Select("article_id, title, content, information, tags, status, is_deleted," +
			"CAST(UNIX_TIMESTAMP(updated_at) AS SIGNED) AS updated_at")
	if updateAfter > 0 {
		query = query.Where(
			"updated_at >= FROM_UNIXTIME(?) OR status <> ? OR is_deleted = ?",
			updateAfter, model.ArticlePublished, true,
		)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Order("updated_at ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询待索引文章失败：%w", err)
	}

	return rows, nil
}

// SearchChunksLexical 用关键词从切片表找候选结果
func (ar *AgentRepository) SearchChunksLexical(ctx context.Context,
	keywords []string,
	limit int,
) ([]model.AgentKnowledgeChunk, error) {
	if len(keywords) == 0 || limit <= 0 {
		return nil, nil
	}

	query := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Select("id, source_type, source_id, chunk_index, title, content, char_count, embed_model").
		Where("1 = 0")
	for _, keyword := range keywords {
		like := "%" + ar.escapeLike(keyword) + "%"
		query = query.Or("title LIKE ? OR content LIKE ?", like, like)
	}

	var chunks []model.AgentKnowledgeChunk
	if err := query.Limit(limit).Find(&chunks).Error; err != nil {
		return nil, fmt.Errorf("关键词召回失败：%w", err)
	}
	return chunks, nil
}

// escapeLike 把关键词里的通配符当作普通字符
func (ar *AgentRepository) escapeLike(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return replacer.Replace(s)
}

// ================================================= Agent会话持久化存储==================================================

// AgentSessionAggregate 两张会话表的一行聚合 作为存储DTO
type AgentSessionAggregate struct {
	Session model.AgentSession
	Content model.AgentSessionContent
}

// GetAgentSession 读取一个完整会话
func (ar *AgentRepository) GetAgentSession(ctx context.Context, sessionID int64) (*AgentSessionAggregate, error) {
	if sessionID <= 0 {
		return nil, nil
	}

	session := new(model.AgentSession)
	if err := ar.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Take(session).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取会话归属失败：%w", err)
	}

	var content model.AgentSessionContent
	if err := ar.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Take(&content).
		Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("读取会话内容失败：%w", err)
		}
		content = model.AgentSessionContent{
			SessionID:   sessionID,
			ChatContent: []model.ChatMessage{},
			CreatedAt:   session.CreatedAt,
			UpdatedAt:   session.UpdatedAt,
		}
	}
	if content.ChatContent == nil {
		content.ChatContent = []model.ChatMessage{}
	}

	return &AgentSessionAggregate{
		Session: *session,
		Content: content,
	}, nil
}

// BatchUpsertAgentSession 一次事务批量写入多个会话
// 无论这些会话期间新增多少消息 每个火花都只占两行 并且一次刷新最多两张批量SQL
func (ar *AgentRepository) BatchUpsertAgentSessions(ctx context.Context,
	items []AgentSessionAggregate) error {
	if len(items) == 0 {
		return nil
	}

	sessions := make([]model.AgentSession, 0, len(items))
	contents := make([]model.AgentSessionContent, 0, len(items))

	for _, item := range items {
		if item.Session.SessionID <= 0 || item.Session.UserID == "" {
			return errors.New("会话归属数据不完整！")
		}

		session := item.Session
		content := item.Content
		content.SessionID = session.SessionID
		if content.ChatContent == nil {
			content.ChatContent = []model.ChatMessage{}
		}
		if content.ContentVersion <= 0 {
			content.ContentVersion = 1
		}
		if content.CreatedAt.IsZero() {
			content.CreatedAt = session.CreatedAt
		}
		if content.UpdatedAt.IsZero() {
			content.UpdatedAt = session.UpdatedAt
		}

		sessions = append(sessions, session)
		contents = append(contents, content)
	}

	return ar.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 归属表只更新标题和更新时间 不允许覆盖user_id
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "session_id"},
			},
			DoUpdates: clause.Set{
				{
					Column: clause.Column{Name: "title"},
					Value:  gorm.Expr("IF(title = '', VALUES(title), title)"),
				},
				{
					Column: clause.Column{Name: "updated_at"},
					Value:  gorm.Expr("GREATEST(updated_at, VALUES(updated_at))"),
				},
			},
		}).CreateInBatches(&sessions, agentSessionWriteBatchSize).Error; err != nil {
			return fmt.Errorf("批量写入会话归属失败：%w", err)
		}

		// 只有版本不低于当前数据库版本才覆盖对话内容。
		// content_version 放在最后更新，前面的 IF 比较的是更新前的版本。
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "session_id"}},
			DoUpdates: clause.Set{
				{
					Column: clause.Column{Name: "chat_content"},
					Value: gorm.Expr(
						"IF(VALUES(content_version) >= COALESCE(content_version, 0), " +
							"VALUES(chat_content), chat_content)",
					),
				},
				{
					Column: clause.Column{Name: "updated_at"},
					Value: gorm.Expr(
						"IF(VALUES(content_version) >= COALESCE(content_version, 0), " +
							"VALUES(updated_at), updated_at)",
					),
				},
				{
					Column: clause.Column{Name: "content_version"},
					Value: gorm.Expr(
						"GREATEST(COALESCE(content_version, 0), VALUES(content_version))",
					),
				},
			},
		}).CreateInBatches(&contents, agentSessionWriteBatchSize).Error; err != nil {
			return fmt.Errorf("批量写入会话内容失败：%w", err)
		}

		return nil
	})
}

// ListAgentSessions 查询用户的会话列表
func (ar *AgentRepository) ListAgentSessions(ctx context.Context,
	userID string, limit int) ([]model.AgentSession, error) {
	if userID == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	sessions := make([]model.AgentSession, 0, limit)
	if err := ar.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&sessions).
		Error; err != nil {
		return nil, fmt.Errorf("查询用户会话列表失败：%w", err)
	}
	return sessions, nil
}
