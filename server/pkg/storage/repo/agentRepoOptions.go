package repo

import (
	"Noviterra/server/app/model"
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultAgentModelID = 1
	SourceTypeArticle   = "article"
)

var (
	ErrModelConfigMissing = errors.New("站点助手尚未配置模型")
	ErrAgentDisabled      = errors.New("站点助手已关闭")
)

type AgentRepository struct {
	db *gorm.DB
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

// ListOrphanSourceIDs 找出原文已不存在、但切片还在的文章 ID
func (ar *AgentRepository) ListOrphanSourceIDs(ctx context.Context,
	sourceType string,
) ([]int64, error) {
	var ids []int64
	if err := ar.db.WithContext(ctx).
		Model(&model.AgentKnowledgeChunk{}).
		Where("source_type = ? AND "+
			"source_id NOT IN (SELECT article_id FROM article WHERE is_deleted = 0)",
			sourceType).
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
			"source_id NOT IN (SELECT article_id FROM article WHERE is_deleted = ?)",
			sourceType, false).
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
			"CAST(UNIX_TIMESTAMP(updated_at) AS SIGNED) AS updated_at").
		Where("updated_at IS NOT NULL")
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
