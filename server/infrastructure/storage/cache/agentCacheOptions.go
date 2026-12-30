package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"Noviterra/server/domain/model"

	"github.com/redis/go-redis/v9"
)

// sessionTitleMaxRunes 会话标题保留的最大字符数
const sessionTitleMaxRunes = 50

type MemoryConfig struct {
	TTL         time.Duration
	MaxMessages int
	FlushDelay  time.Duration
}

func (c MemoryConfig) withDefaults() MemoryConfig {
	if c.TTL <= 0 {
		c.TTL = 24 * time.Hour
	}
	if c.MaxMessages <= 0 {
		c.MaxMessages = 40
	}
	if c.FlushDelay <= 0 {
		c.FlushDelay = 2 * time.Second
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

// ======================================================== Agent对话持久存储 Cache相关操作 =====================================================================

// AgentSessionState 单个会话的完整写回缓存
type AgentSessionState struct {
	SessionID      int64               `json:"session_id"`
	UserID         string              `json:"user_id"`
	Title          string              `json:"title"`
	ChatContent    []model.ChatMessage `json:"chat_content"`
	ContentVersion int64               `json:"content_version"`
	CreatedAt      int64               `json:"created_at"`
	UpdatedAt      int64               `json:"updated_at"`
}

var errAgentSessionVersionChanged = errors.New("会话缓存版本已变化")

func (ac *AgentCache) Get(ctx context.Context, sessionID int64) (*AgentSessionState, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return nil, nil
	}

	raw, err := ac.rdb.Get(ctx, agentSessionDataKey(sessionID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取会话缓存失败：%w", err)
	}

	var state AgentSessionState
	if err = json.Unmarshal(raw, &state); err != nil {
		return nil, fmt.Errorf("解析会话缓存失败：%w", err)
	}
	if state.ChatContent == nil {
		state.ChatContent = []model.ChatMessage{}
	}
	return &state, nil
}

// HydrateIfAbsent 缓存未命中后从 MySQL 回填，绝不覆盖已经更新的缓存
func (ac *AgentCache) HydrateIfAbsent(ctx context.Context, state *AgentSessionState) (bool, error) {
	if ac == nil || ac.rdb == nil || state == nil || state.SessionID <= 0 {
		return false, nil
	}

	raw, err := json.Marshal(state)
	if err != nil {
		return false, fmt.Errorf("序列化会话缓存失败：%w", err)
	}

	ok, err := ac.rdb.SetNX(ctx, agentSessionDataKey(state.SessionID),
		raw, ac.cfg.TTL).Result()
	if err != nil {
		return false, fmt.Errorf("回填会话缓存失败：%w", err)
	}

	return ok, nil
}

// SaveIfVersion 使用 Redis WATCH 实现 CAS，多个实例同时追加也不会丢消息。
// 更新缓存与加入脏队列在同一个 Redis 事务中完成。
func (ac *AgentCache) SaveIfVersion(ctx context.Context,
	state *AgentSessionState, expectedVersion int64) (bool, error) {
	if ac == nil || ac.rdb == nil || state == nil || state.SessionID <= 0 {
		return false, nil
	}

	if state.ChatContent == nil {
		state.ChatContent = []model.ChatMessage{}
	}

	raw, err := json.Marshal(state)
	if err != nil {
		return false, fmt.Errorf("序列化会话缓存失败：%w", err)
	}

	key := agentSessionDataKey(state.SessionID)
	dueAt := time.Now().Add(ac.cfg.FlushDelay).UnixMilli()

	err = ac.rdb.Watch(ctx, func(tx *redis.Tx) error {
		currentRaw, getErr := tx.Get(ctx, key).Bytes()
		switch {
		case errors.Is(getErr, redis.Nil):
			if expectedVersion != 0 {
				return errAgentSessionVersionChanged
			}
		case getErr != nil:
			return getErr
		default:
			var current AgentSessionState
			if err = json.Unmarshal(currentRaw, &current); err != nil {
				return fmt.Errorf("解析会话缓存失败：%w", err)
			}
			if current.ContentVersion != expectedVersion {
				return errAgentSessionVersionChanged
			}
		}

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, key, raw, ac.cfg.TTL)
			// NX保留首次到期时间 持续聊天不会不断推迟落库
			pipe.ZAddNX(ctx, agentSessionDirtyKey(), redis.Z{
				Score:  float64(dueAt),
				Member: strconv.FormatInt(state.SessionID, 10),
			})
			return nil
		})
		return err
	}, key)

	if errors.Is(err, redis.TxFailedErr) ||
		errors.Is(err, errAgentSessionVersionChanged) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("保存会话缓存失败：%w", err)
	}

	return true, nil
}

// DueSessionIDs 获取到期需要批量落库的会话。
func (ac *AgentCache) DueSessionIDs(ctx context.Context, now time.Time,
	limit int) ([]int64, error) {
	if ac == nil || ac.rdb == nil || limit <= 0 {
		return nil, nil
	}

	// 找出已经到期、需要由后台 Worker 写入 MySQL 的会话 ID
	values, err := ac.rdb.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key:     agentSessionDirtyKey(),
		Start:   "-inf",
		Stop:    strconv.FormatInt(now.UnixMilli(), 10),
		ByScore: true,
		Offset:  0,
		Count:   int64(limit),
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("读取待同步会话失败：%w", err)
	}

	sessionIDs := make([]int64, 0, len(values))
	for _, value := range values {
		sessionID, err := strconv.ParseInt(value, 10, 64)
		if err == nil {
			sessionIDs = append(sessionIDs, sessionID)
		}
	}
	return sessionIDs, nil
}

// AckDirty 仅当缓存版本仍等于已落库版本时移除脏标记。
// 如果期间又追加了新消息，脏标记会保留，下一轮继续同步。
func (ac *AgentCache) AckDirty(ctx context.Context,
	sessionID int64, persistedVersion int64) (bool, error) {
	if ac == nil || ac.rdb == nil || sessionID <= 0 {
		return false, nil
	}

	key := agentSessionDataKey(sessionID)
	acked := false

	err := ac.rdb.Watch(ctx, func(tx *redis.Tx) error {
		raw, getErr := tx.Get(ctx, key).Bytes()
		if getErr == nil {
			var current AgentSessionState
			if err := json.Unmarshal(raw, &current); err != nil {
				return fmt.Errorf("解析会话缓存失败：%w", err)
			}
			if current.ContentVersion != persistedVersion {
				return nil
			}
		} else if !errors.Is(getErr, redis.Nil) {
			return getErr
		}

		_, err := tx.TxPipelined(ctx, func(pipeliner redis.Pipeliner) error {
			pipeliner.ZRem(ctx, agentSessionDirtyKey(),
				strconv.FormatInt(sessionID, 10))
			return nil
		})
		if err == nil {
			acked = true
		}

		return err
	}, key)

	if errors.Is(err, redis.TxFailedErr) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("确认会话同步状态失败：%w", err)
	}

	return acked, nil
}
