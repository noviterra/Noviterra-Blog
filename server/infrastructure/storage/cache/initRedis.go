package cache

import (
	"context"
	"time"

	"Noviterra/server/pkg/shared/logging"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func NewRDB(redisConfig RedisConfig) *redis.Client {
	startedAt := time.Now()
	logger := logging.Logger(
		context.Background(),
		"cache.redis",
		"initialize",
		zap.Any("addr", redisConfig.Addr),
		zap.Any("db", redisConfig.DB),
	)
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisConfig.Addr,
		Password: redisConfig.Password,
		DB:       redisConfig.DB,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logger.Error(
			"Redis 连接检测失败，后续调用时会继续重试",
			zap.Any("error", err),
			logging.Duration(startedAt),
		)
	} else {
		logger.Info(
			"Redis 连接成功",
			logging.Duration(startedAt),
		)
	}

	return rdb
}
