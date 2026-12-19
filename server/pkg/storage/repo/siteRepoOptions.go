package repo

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"
	"time"

	"errors"

	"gorm.io/gorm"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	mysqlDuplicateEntry          = 1062
	friendLinkApplyLockName      = "noviterra_friend_link_apply"
	friendLinkApplyLockTimeout   = 5
	friendLinkApplyLockBusyError = "友链申请正在处理中，请稍后重试！"
)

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

	// 固定使用同一条数据库连接，使 GET_LOCK 和当事务处于同一会话。
	// 锁需要覆盖“查重 + 插入 + 提交”全过程，避免并发请求同时读到 count=0。
	return sr.db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		var acquired int
		if err := conn.Raw("SELECT GET_LOCK(?, ?)", friendLinkApplyLockName,
			friendLinkApplyLockTimeout).Scan(&acquired).Error; err != nil {
			return fmt.Errorf("获取友链申请锁失败：%w", err)
		}
		if acquired != 1 {
			return errcode.NewRepoError(friendLinkApplyLockBusyError)
		}

		// 事务提交或回滚后再释放锁。使用独立 context，避免请求取消后无法释放锁。
		defer func() {
			var released int
			releaseDB := conn.WithContext(context.Background())
			if err := releaseDB.Raw("SELECT RELEASE_LOCK(?)", friendLinkApplyLockName).
				Scan(&released).Error; err != nil {
				logx.Errorw("释放友链申请锁失败",
					logx.Field("lock", friendLinkApplyLockName),
					logx.Field("error", err),
				)
			} else if released != 1 {
				logx.Errorw("释放友链申请锁未生效",
					logx.Field("lock", friendLinkApplyLockName),
					logx.Field("released", released),
				)
			}
		}()

		// 使用事务保证查重与插入的原子性。
		return conn.Transaction(func(tx *gorm.DB) error {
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

// ApproveFriendLink 将待审核申请标记为已通过 返回值设置为(string, error) 修改成功后返回email数据 方便后续发送邮件
func (sr *SiteRepository) ApproveFriendLink(ctx context.Context, id int64) (string, string, error) {
	var f model.FriendLink

	err := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND status = ? AND is_canceled = ?", id, model.FriendLinkPending, false).
		Select("email", "link").
		First(&f).Error
	if err != nil {
		return "", "", fmt.Errorf("数据库查询友链绑定邮箱失败：%w", err)
	}

	// 更新友链状态
	result := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND status = ? AND is_canceled = ?", id, model.FriendLinkPending, false).
		Update("status", model.FriendLinkApproved)
	if result.Error != nil {
		return "", "", fmt.Errorf("更新友链申请状态失败：%w", result.Error)
	}

	if result.RowsAffected > 0 {
		return f.Email, f.Link, nil
	}

	return "", "", nil
}

// DeleteFriendLink 取消并软删除友链记录，返回被删除记录的 email 和 link 方便后续发送邮件。
func (sr *SiteRepository) DeleteFriendLink(ctx context.Context,
	id int64, operator string) (string, string, error) {
	var f model.FriendLink

	// 先查询出 email 和 link
	err := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND is_canceled = ?", id, false).
		Select("email, link").
		First(&f).Error
	if err != nil {
		return "", "", fmt.Errorf("数据库查询待删除友链绑定邮箱和链接失败：%w", err)
	}

	// 取消并软删除友链记录
	result := sr.db.WithContext(ctx).
		Model(&model.FriendLink{}).
		Where("id = ? AND is_canceled = ?", id, false).
		Updates(map[string]any{
			"status":      model.FriendLinkCanceled,
			"is_canceled": true,
			"canceler":    operator,
			"deleted_at":  time.Now(),
		})
	if result.Error != nil {
		return "", "", fmt.Errorf("取消并删除友链记录失败：%w", result.Error)
	}

	if result.RowsAffected > 0 {
		return f.Email, f.Link, nil
	}

	return "", "", nil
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

// ListSubscriptionEmails 读取全部有效订阅邮箱，供文章发布通知批量发送。
func (sr *SiteRepository) ListSubscriptionEmails(ctx context.Context) ([]string, error) {
	emails := make([]string, 0)
	if err := sr.db.WithContext(ctx).
		Model(&model.SiteSubscription{}).
		Where("email <> ''").
		Order("created_at ASC").
		Pluck("email", &emails).Error; err != nil {
		return nil, fmt.Errorf("读取订阅邮箱列表失败：%w", err)
	}
	return emails, nil
}

// IsSubscribed 判断邮箱是否存在于订阅表中。
func (sr *SiteRepository) IsSubscribed(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := sr.db.WithContext(ctx).
		Model(&model.SiteSubscription{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("查询订阅状态失败：%w", err)
	}
	return count > 0, nil
}
