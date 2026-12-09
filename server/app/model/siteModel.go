package model

import (
	"time"

	"gorm.io/gorm"
)

// FriendLink 友链记录表
type FriendLink struct {
	ID          int64          `gorm:"type:bigint;primaryKey;autoIncrement;comment:主键" json:"id"`
	Link        string         `gorm:"type:varchar(255);not null;comment:链接地址" json:"link"`
	LinkName    string         `gorm:"type:varchar(100);not null;comment:链接名称" json:"linkName"`
	LinkLogo    string         `gorm:"type:varchar(255);not null;default:'';comment:站点Logo" json:"linkLogo"`
	Information string         `gorm:"type:varchar(500);comment:站点简介" json:"information"`
	Applicant   string         `gorm:"type:varchar(100);not null;index:idx_applicant;comment:申请人" json:"applicant"`
	Email       string         `gorm:"type:varchar(100);not null;comment:申请者联系邮箱" json:"email"`
	Status      int            `gorm:"type:bigint;not null;default:0;comment:友链当前状态 0申请中 1申请成功 2取消或已被删除"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	IsCanceled  bool           `gorm:"type:tinyint(1);not null;default:0;index:idx_is_canceled;comment:是否已取消" json:"isCanceled"`
	Canceler    string         `gorm:"type:varchar(100);comment:取消人（美式拼写；英式为 Canceller）" json:"canceler"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (FriendLink) TableName() string {
	return "friend_links"
}

const (
	FriendLinkPending = iota
	FriendLinkApproved
	FriendLinkCanceled
)

const (
	FeedbackPending = iota
	FeedbackApproved
)

// SiteSubscription 仅保存账号已验证的订阅邮箱；退订时删除记录。
type SiteSubscription struct {
	Email     string `gorm:"size:254;primaryKey"`
	CreatedAt time.Time
}

func (SiteSubscription) TableName() string { return "site_subscriptions" }

type SiteFeedback struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;index:idx_feedback_status_id,priority:2;index:idx_feedback_root_status_id,priority:3"`
	AuthorID  string         `gorm:"size:36;not null"`
	ParentID  int64          `gorm:"not null;default:0;index:idx_feedback_parent"`
	RootID    int64          `gorm:"not null;default:0;index:idx_feedback_root_status_id,priority:1"`
	Comment   string         `gorm:"size:280;not null"`
	Status    int            `gorm:"type:tinyint;not null;default:0;index:idx_feedback_status_id,priority:1;index:idx_feedback_root_status_id,priority:2"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (SiteFeedback) TableName() string { return "site_feedback" }
