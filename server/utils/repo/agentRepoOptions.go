package repo

import (
	"Noviterra/server/app/model"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultAgentModelID = 1

type AgentRepository struct {
	db *gorm.DB
}

func NewAgentRepository(repoConfig RepoConfig, field string) *ArticleRepository {
	return &ArticleRepository{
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
			return nil, errors.New("站点助手尚未配置模型")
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
