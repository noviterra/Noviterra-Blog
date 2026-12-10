package repo

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"time"

	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/go-sql-driver/mysql"
)

const mysqlDuplicateEntry = 1062

type SiteRepository struct {
	db *gorm.DB
}

func NewSiteRepository(repoConfig RepoConfig, field string) *SiteRepository {
	return &SiteRepository{
		db: NewDB(repoConfig, field),
	}
}

// ApplyFriendLink 添加友链申请 申请的
func (sr *SiteRepository) ApplyFriendLink(ctx context.Context, linkInfo model.FriendLink) error {
	// 此方法为申请的函数 防止外部传入初始状态失败 此处强制初始化状态
	linkInfo.Status = model.FriendLinkPending
	linkInfo.IsCanceled = false
	linkInfo.Canceler = ""
	linkInfo.DeletedAt = gorm.DeletedAt{}

	// 使用事务操作 筛滤掉无效请求
	return sr.db.WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			var count int64
			// 同一申请人不能有未处理的申请
			if err := tx.Model(&model.FriendLink{}).
				Where("applicant = ? AND status = ? AND is_canceled = ?", linkInfo.Applicant, model.FriendLinkPending, false).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errcode.NewRepoError("您已有待处理的友链申请，请勿重复提交！")
			}

			// 同一链接不能重复申请
			if err := tx.Model(&model.FriendLink{}).
				Where("link = ? AND status IN ? AND is_canceled = ?",
					linkInfo.Link, []int{model.FriendLinkPending, model.FriendLinkApproved}, false).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errcode.NewRepoError("该链接已存在申请或已通过审核！")
			}

			// 插入
			return tx.Create(&linkInfo).Error
		})
}

// GetApprovedFriendLinks 返回审核通过且未取消的友链。
func (sr *SiteRepository) GetApprovedFriendLinks(ctx context.Context) ([]model.FriendLink, error) {
	var links []model.FriendLink
	err := sr.db.WithContext(ctx).
		Select("link", "link_name", "link_logo", "information", "status").
		Where("status = ? AND is_canceled = ?", model.FriendLinkApproved, false).
		Order("created_at ASC, id ASC").
		Find(&links).Error
	return links, err
}

// ListPendingFriendLinks 返回待审核友链申请。
func (sr *SiteRepository) ListPendingFriendLinks(ctx context.Context) ([]model.FriendLink, error) {
	links := make([]model.FriendLink, 0)
	err := sr.db.WithContext(ctx).
		Where("status = ? AND is_canceled = ?", model.FriendLinkPending, false).
		Order("created_at ASC, id ASC").
		Find(&links).Error
	return links, err
}

// ListFriendLinksAdmin 返回后台可见的全部未取消友链，待审记录优先。
func (sr *SiteRepository) ListFriendLinksAdmin(ctx context.Context) ([]model.FriendLink, error) {
	links := make([]model.FriendLink, 0)
	err := sr.db.WithContext(ctx).
		Where("is_canceled = ?", false).
		Order("status ASC, created_at DESC, id DESC").
		Find(&links).Error
	return links, err
}

// ApproveFriendLink 将待审核申请标记为已通过。
func (sr *SiteRepository) ApproveFriendLink(ctx context.Context, id int64) (bool, error) {
	result := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND status = ? AND is_canceled = ?", id, model.FriendLinkPending, false).
		Update("status", model.FriendLinkApproved)
	return result.RowsAffected > 0, result.Error
}

// DeleteFriendLink 取消并软删除友链记录。
func (sr *SiteRepository) DeleteFriendLink(
	ctx context.Context,
	id int64,
	operator string,
) (bool, error) {
	result := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND is_canceled = ?", id, false).
		Updates(map[string]any{
			"status":      model.FriendLinkCanceled,
			"is_canceled": true,
			"canceler":    operator,
			"deleted_at":  time.Now(),
		})
	if result.Error != nil || result.RowsAffected == 0 {
		return result.RowsAffected > 0, result.Error
	}
	return true, nil
}

// SetSubscription 幂等写入订阅状态，changed 表示本次是否改动数据。
func (sr *SiteRepository) SetSubscription(ctx context.Context, email string, subscribed bool) (changed bool, err error) {
	db := sr.db.WithContext(ctx)
	if subscribed {
		result := db.Create(&model.SiteSubscription{Email: email})
		var duplicate *mysql.MySQLError
		if errors.As(result.Error, &duplicate) && duplicate.Number == mysqlDuplicateEntry {
			return false, nil
		}
		return result.RowsAffected == 1, result.Error
	}
	result := db.Where("email = ?", email).Delete(&model.SiteSubscription{})
	return result.RowsAffected > 0, result.Error
}

// CreateFeedback 每次提交独立入库，回复继承父评论的根节点。
func (sr *SiteRepository) CreateFeedback(ctx context.Context, feedback *model.SiteFeedback) error {
	feedback.Status = model.FeedbackPending
	return sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		feedback.RootID = 0
		if feedback.ParentID > 0 {
			var parent model.SiteFeedback
			if err := tx.Where("id = ? AND status = ?", feedback.ParentID, model.FeedbackApproved).
				First(&parent).Error; err != nil {
				return err
			}
			// 同一评论树的创建与删除通过根节点锁串行执行。
			var root model.SiteFeedback
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND status = ?", parent.RootID, model.FeedbackApproved).
				First(&root).Error; err != nil {
				return err
			}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND status = ?", feedback.ParentID, model.FeedbackApproved).
				First(&parent).Error; err != nil {
				return err
			}
			feedback.RootID = parent.RootID
		}
		if err := tx.Create(feedback).Error; err != nil {
			return err
		}
		if feedback.ParentID == 0 {
			feedback.RootID = feedback.ID
			return tx.Model(feedback).Update("root_id", feedback.ID).Error
		}
		return nil
	})
}

// ListFeedback 公开列表默认读取首评，rootID 指定展开的评论树。
func (sr *SiteRepository) ListFeedback(
	ctx context.Context,
	status int,
	rootID int64,
	page, pageSize int,
) ([]model.SiteFeedback, int64, error) {
	var total int64
	rows := make([]model.SiteFeedback, 0)
	err := sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&model.SiteFeedback{}).Where("status = ?", status)
		order := "id DESC"
		if rootID > 0 {
			var rootCount int64
			if err := tx.Model(&model.SiteFeedback{}).
				Where("id = ? AND parent_id = ? AND status = ?", rootID, 0, model.FeedbackApproved).
				Count(&rootCount).Error; err != nil {
				return err
			}
			if rootCount == 0 {
				return nil
			}
			query = query.Where("root_id = ? AND id <> ?", rootID, rootID)
			order = "id ASC"
		} else if status == model.FeedbackApproved {
			query = query.Where("parent_id = ?", 0)
		}
		if err := query.Count(&total).Error; err != nil {
			return err
		}
		return query.Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	})
	return rows, total, err
}

func (sr *SiteRepository) ApproveFeedback(ctx context.Context, id int64) (bool, error) {
	result := sr.db.WithContext(ctx).Model(&model.SiteFeedback{}).
		Where("id = ? AND status = ?", id, model.FeedbackPending).Update("status", model.FeedbackApproved)
	return result.RowsAffected > 0, result.Error
}

// DeleteFeedback 软删除目标及其全部子回复，避免留下失去父节点的评论。
func (sr *SiteRepository) DeleteFeedback(ctx context.Context, id int64) (bool, error) {
	changed := false
	err := sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var feedback model.SiteFeedback
		if err := tx.First(&feedback, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		var root model.SiteFeedback
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&root, feedback.RootID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		if feedback.ParentID == 0 {
			result := tx.Where("root_id = ?", feedback.ID).Delete(&model.SiteFeedback{})
			changed = result.RowsAffected > 0
			return result.Error
		}
		ids := []int64{id}
		for len(ids) > 0 {
			var children []int64
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Model(&model.SiteFeedback{}).Where("parent_id IN ?", ids).
				Pluck("id", &children).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", ids).Delete(&model.SiteFeedback{})
			if result.Error != nil {
				return result.Error
			}
			changed = changed || result.RowsAffected > 0
			ids = children
		}
		return nil
	})
	return changed, err
}
