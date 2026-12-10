package repo

import (
	"Noviterra/server/app/model"
	"errors"
	"fmt"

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
	dbStr := fmt.Sprintf("%s:%s@(%s:%d)/%s?charset=utf8&parseTime=True&loc=Local",
		repoconfig.UserName,
		repoconfig.Password,
		repoconfig.Host,
		repoconfig.Port,
		repoconfig.DBName,
	)

	db, err := gorm.Open(mysql.Open(dbStr), &gorm.Config{})
	if err != nil {
		panic(fmt.Errorf("数据库连接失败:%v", err))
	}

	// 数据库迁移
	switch field {
	case "user":
		err = db.AutoMigrate(&model.UserAccount{}, &model.UserInfo{})
	case "article":
		err = db.AutoMigrate(&model.ArticleInfo{})
	case "identity":
		err = db.AutoMigrate(&model.UserRefreshToken{})
	case "site":
		err = db.AutoMigrate(&model.FriendLink{}, &model.SiteFeedback{})
	case "comment":
		err = db.AutoMigrate(&model.ArticleComment{},
			&model.UserLike{}, &model.ArticleStat{})
	case "notice":
		err = db.AutoMigrate(&model.Notices{})
	case "agent":
		err = db.AutoMigrate(&model.AgentModelConfig{}, &model.AgentKnowledgeChunk{})
	default:
		err = errors.New("数据库模式创建失败！")
	}
	if err != nil {
		panic(fmt.Errorf("数据库表迁移失败:%v", err))
	}

	return db
}
