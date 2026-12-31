package repo

import (
	"Noviterra/server/app/model"
	"context"
	"time"

	"gorm.io/gorm"
)

type NoticeRepository struct {
	db *gorm.DB
}

func NewNoticeRepository(repoConfig RepoConfig, field string) *NoticeRepository {
	return &NoticeRepository{
		db: NewDB(repoConfig, field),
	}
}

func (nr *NoticeRepository) PublishNoticeInfo(ctx context.Context, notice model.Notices) error {
	// 部分字段初始化
	notice.DeletedAt = gorm.DeletedAt{}
	notice.Deleter = ""
	notice.IsDeleted = false

	// 插入操作
	if err := nr.db.WithContext(ctx).
		Model(&model.Notices{}).
		Create(&notice).Error; err != nil {
		return err
	}

	return nil
}

func (nr *NoticeRepository) GetNoticeInfo(ctx context.Context, page, pageSize int) ([]model.NoticeLookDTO, int64, error) {
	var dtos []model.NoticeLookDTO
	var total int64

	query := nr.db.WithContext(ctx).
		Model(&model.Notices{}).
		Where("is_deleted = ?", false).
		Session(&gorm.Session{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int64(page-1) * int64(pageSize)
	if offset >= total {
		return dtos, total, nil
	}
	err := query.Order("created_at DESC, id DESC").
		Offset(int(offset)).Limit(pageSize).Find(&dtos).Error
	return dtos, total, err
}

// GetAllNoticeInfo 后台读取全部有效公告 不做时间窗过滤
func (nr *NoticeRepository) GetAllNoticeInfo(ctx context.Context) ([]model.NoticeAdminDTO, int64, error) {
	var dtos []model.NoticeAdminDTO
	var total int64

	// 获取全部公告的数量
	if err := nr.db.WithContext(ctx).
		Model(&model.Notices{}).
		Where("is_deleted = ?", false).
		Count(&total).
		Error; err != nil {
		return nil, 0, err
	}

	if err := nr.db.WithContext(ctx).
		Model(&model.Notices{}).
		Where("is_deleted = ?", false).
		Order("created_at DESC, id DESC").
		Find(&dtos).
		Error; err != nil {
		return nil, 0, err
	}

	return dtos, total, nil
}

// DeleteNoticeInfo 软删除公告 记录删除人 结构体字段为零值 这里改用map保证更新生效
func (nr *NoticeRepository) DeleteNoticeInfo(ctx context.Context, id int64, deleter string) (bool, error) {
	result := nr.db.WithContext(ctx).
		Model(&model.Notices{}).
		Where("id = ? AND is_deleted = ?", id, false).
		Updates(map[string]any{
			"is_deleted": true,
			"deleter":    deleter,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		})
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected > 0, nil
}
