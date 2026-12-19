package repo

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/logging"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type RepoConfig struct {
	UserName string
	Password string
	Host     string
	Port     int
	DBName   string
}

func NewDB(repoconfig RepoConfig, field string) *gorm.DB {
	startedAt := time.Now()
	logger := logging.Logger(
		context.Background(),
		"storage.mysql",
		"initialize",
		logx.Field("service-field", field),
		logx.Field("database", repoconfig.DBName),
		logx.Field("host", repoconfig.Host),
		logx.Field("port", repoconfig.Port),
	)
	logger.Info("开始连接 MySQL 并初始化数据表")

	dbStr := fmt.Sprintf(
		"%s:%s@(%s:%d)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True&loc=Local",
		repoconfig.UserName,
		repoconfig.Password,
		repoconfig.Host,
		repoconfig.Port,
		repoconfig.DBName,
	)

	db, err := gorm.Open(mysql.Open(dbStr), &gorm.Config{})
	if err != nil {
		logger.Error(
			"MySQL 连接失败",
			logx.Field("error", err),
			logging.Duration(startedAt),
		)
		panic(fmt.Errorf("数据库连接失败:%v", err))
	}
	logger.Info(
		"MySQL 连接成功",
		logging.Duration(startedAt),
	)

	// 数据库迁移
	migrationStartedAt := time.Now()
	switch field {
	case "user":
		err = db.AutoMigrate(&model.UserAccount{}, &model.UserInfo{})
	case "article":
		err = db.AutoMigrate(&model.ArticleInfo{})
	case "identity":
		err = db.AutoMigrate(&model.UserRefreshToken{})
	case "site":
		err = db.AutoMigrate(&model.FriendLink{},
			&model.SiteSubscription{})
	case "comment":
		err = db.AutoMigrate(&model.ArticleComment{},
			&model.UserLike{}, &model.UserCollect{}, &model.ArticleStat{})
	case "notice":
		err = db.AutoMigrate(&model.Notices{})
	case "agent":
		err = db.AutoMigrate(
			&model.AgentModelConfig{},
			&model.AgentKnowledgeChunk{},
			&model.AgentSession{},
			&model.AgentSessionContent{},
		)
	default:
		err = errors.New("数据库模式创建失败！")
	}
	if err != nil {
		logger.Error(
			"数据库表自动迁移失败",
			logx.Field("error", err),
			logging.Duration(migrationStartedAt),
		)
		panic(fmt.Errorf("数据库表迁移失败:%v", err))
	}
	logger.Info(
		"数据库表自动迁移完成",
		logging.Duration(migrationStartedAt),
		logx.Field("total-duration-ms", time.Since(startedAt).Milliseconds()),
	)

	return db
}
