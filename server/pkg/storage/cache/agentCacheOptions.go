package cache

import (
	"Noviterra/server/app/model"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type MemoryConfig struct {
	TTL         time.Duration
	MaxMessages int
}

func (c MemoryConfig) withDefaults() MemoryConfig {
	if c.TTL <= 0 {
		c.TTL = 24 * time.Hour
	}
	if c.MaxMessages <= 0 {
		c.MaxMessages = 40
	}
	return c
}

// AgentCache 基于Redis List的会话记忆 滑动过期 + 最近N条
type AgentCache struct {
	rdb *redis.Client
	cfg MemoryConfig
}

func NewMemory(
	rdb *redis.Client,
	cfg MemoryConfig,
) *AgentCache {
	return &AgentCache{
		rdb: rdb,
		cfg: cfg.withDefaults(),
	}
}

func NormalizeUser(userID string) string {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return "guest"
	}
	return userID
}

// Bind 绑定会话归属 返回false表示该会话属于别的用户
func (ac *AgentCache) Bind(ctx context.Context, sessionID int64, userID string) (bool, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return true, nil
	}

	owner := NormalizeUser(userID)
	key := sessionOwnerIDKey(sessionID)

	ok, err := ac.rdb.SetNX(ctx, key, owner, ac.cfg.TTL).Result()
	if ok {
		return true, nil
	}

	current, err := ac.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) { // 无记录 绑定会话
		if err := ac.rdb.Set(ctx, key, owner, ac.cfg.TTL).Err(); err != nil {
			return false, fmt.Errorf("绑定会话失败：%w", err)
		}
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("读取会话归属失败：%w", err)
	}
	return current == owner, nil
}

// Load 加载对话历史信息
func (ac *AgentCache) Load(ctx context.Context, sessionID int64) ([]model.ChatMessage, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return nil, nil
	}

	items, err := ac.rdb.LRange(ctx, sessionIDKey(sessionID), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("读取会话历史失败：%w", err)
	}

	messages := make([]model.ChatMessage, 0, len(items))
	for _, item := range items {
		var message model.ChatMessage
		if err := json.Unmarshal([]byte(item), &message); err != nil {
			messages = append(messages, message)
		}
	}
	return messages, nil
}

// Append 追加消息 裁剪历史 刷新过期时间
func (ac *AgentCache) Append(ctx context.Context, sessionID int64, messages ...model.ChatMessage) error {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return nil
	}

	payLoads := make([]any, 0, len(messages))
	for _, message := range messages {
		raw, err := json.Marshal(message)
		if err != nil {
			continue
		}
		payLoads = append(payLoads, raw)
	}
	if len(payLoads) == 0 {
		return nil
	}

	key := sessionIDKey(sessionID)
	pipe := ac.rdb.Pipeline()
	pipe.RPush(ctx, key, payLoads...)                    // 把两条消息加到列表末尾 变成41条
	pipe.LTrim(ctx, key, int64(-ac.cfg.MaxMessages), -1) // 保留最近40条 删除最早的一条
	pipe.Expire(ctx, key, ac.cfg.TTL)
	pipe.Expire(ctx, sessionOwnerIDKey(sessionID), ac.cfg.TTL)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("写入会话历史失败：%w", err)
	}
	return nil
}

// Clear 清空整个会话的记忆
func (ac *AgentCache) Clear(ctx context.Context, sessionID int64) error {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return nil
	}

	if err := ac.rdb.Del(ctx, sessionIDKey(sessionID), sessionOwnerIDKey(sessionID)).Err(); err != nil {
		return fmt.Errorf("清空历史对话失败：%w", err)
	}
	return nil
}
