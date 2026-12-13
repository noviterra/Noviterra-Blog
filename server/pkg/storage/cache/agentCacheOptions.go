package cache

import (
	"Noviterra/server/app/model"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// sessionTitleMaxRunes 会话标题保留的最大字符数
const sessionTitleMaxRunes = 50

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
		// 解析失败的脏数据跳过 之前条件写反 只在报错时追加 导致历史永远为空
		if err := json.Unmarshal([]byte(item), &message); err != nil {
			continue
		}
		messages = append(messages, message)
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

// ListUserSessions 获取当前用户的所有会话ID列表
func (ac *AgentCache) ListUserSessions(ctx context.Context, userID string) ([]int64, error) {
	if ac == nil || ac.rdb == nil {
		return nil, nil
	}

	owner := NormalizeUser(userID)
	pattern := fmt.Sprintf("%s:*", prefixSessionOwner)

	var cursor uint64
	var sessionIDs []int64

	for {
		keys, nextCursor, err := ac.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, fmt.Errorf("扫描会话归属失败：%w", err)
		}

		for _, key := range keys {
			// 验证该会话是否属于当前用户
			currentOwner, err := ac.rdb.Get(ctx, key).Result()
			if err != nil {
				continue // 跳过无法读取的会话
			}

			if currentOwner == owner {
				// 从key中提取sessionID: agent:session:owner:{sessionID} -> {sessionID}
				parts := strings.Split(key, ":")
				if len(parts) >= 3 {
					if sid, err := strconv.ParseInt(parts[len(parts)-1], 10, 64); err == nil {
						sessionIDs = append(sessionIDs, sid)
					}
				}
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return sessionIDs, nil
}

// GetSessionPreview 获取会话的预览信息（首条消息）
func (ac *AgentCache) GetSessionPreview(ctx context.Context, sessionID int64) (string, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return "", nil
	}

	key := sessionIDKey(sessionID)
	// 只获取第一条消息
	items, err := ac.rdb.LRange(ctx, key, 0, 0).Result()
	if err != nil {
		return "", fmt.Errorf("读取会话预览失败：%w", err)
	}

	if len(items) == 0 {
		return "", nil
	}

	var firstMsg model.ChatMessage
	if err := json.Unmarshal([]byte(items[0]), &firstMsg); err != nil {
		return "", err
	}

	// 提取首条用户消息的前50个字符作为标题
	return truncateSessionTitle(firstMsg.Content), nil
}

// truncateSessionTitle 按rune截断标题
// 按字节截断会把汉字切成半个 非法UTF-8会让gRPC序列化整个响应失败
func truncateSessionTitle(content string) string {
	runes := []rune(strings.TrimSpace(content))
	if len(runes) <= sessionTitleMaxRunes {
		return string(runes)
	}
	return string(runes[:sessionTitleMaxRunes]) + "..."
}

// LoadSessionOwner 获取会话的归属用户
func (ac *AgentCache) LoadSessionOwner(ctx context.Context, sessionID int64) (string, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return "", nil
	}

	key := sessionOwnerIDKey(sessionID)
	owner, err := ac.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", nil
		}
		return "", err
	}
	return owner, nil
}
