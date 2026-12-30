package agentcore

import (
	"context"
	"errors"
	"strings"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
)

const agentSessionTitleMaxRunes = 50

var (
	ErrSessionNotFound  = errors.New("会话不存在")
	ErrSessionForbidden = errors.New("无权访问该会话")
)

type SessionStore struct {
	repository *repo.AgentRepository
	cache      *cache.AgentCache
}

func NewSessionStore(
	repository *repo.AgentRepository,
	cache *cache.AgentCache,
) *SessionStore {
	return &SessionStore{
		repository: repository,
		cache:      cache,
	}
}

func (s *SessionStore) load(ctx context.Context, sessionID int64) (*cache.AgentSessionState, error) {
	state, err := s.cache.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if state != nil {
		return state, nil
	}

	aggregate, err := s.repository.GetAgentSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if aggregate == nil {
		return nil, nil
	}

	createdAt := aggregate.Session.CreatedAt.UnixMilli()
	updatedAt := aggregate.Session.UpdatedAt.UnixMilli()
	if updatedAt < createdAt {
		updatedAt = createdAt
	}

	state = &cache.AgentSessionState{
		SessionID:      aggregate.Session.SessionID,
		UserID:         aggregate.Session.UserID,
		Title:          aggregate.Session.Title,
		ChatContent:    aggregate.Content.ChatContent,
		ContentVersion: aggregate.Content.ContentVersion,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}

	created, err := s.cache.HydrateIfAbsent(ctx, state)
	if err != nil {
		return nil, err
	}
	if created {
		return state, nil
	}

	// 回填过程中可能已有其他请求更新了缓存 因此直接读取新版本
	return s.cache.Get(ctx, sessionID)
}

// Open 打开会话 新会话只在缓存中创建，等第一条助手回复成功后统一落库。
func (s *SessionStore) Open(ctx context.Context, userID string,
	sessionID int64) (*cache.AgentSessionState, error) {
	if userID == "" || sessionID <= 0 {
		return nil, ErrSessionForbidden
	}

	state, err := s.load(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if state != nil {
		if state.UserID != userID {
			return nil, ErrSessionForbidden
		}
		return state, nil
	}

	now := time.Now().UnixMilli()
	return &cache.AgentSessionState{
		SessionID:   sessionID,
		UserID:      userID,
		ChatContent: []model.ChatMessage{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Get 仅读取已经存在的会话，供详情接口使用
func (s *SessionStore) Get(ctx context.Context,
	userID string, sessionID int64) (*cache.AgentSessionState, error) {
	state, err := s.load(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, ErrSessionNotFound
	}
	if state.UserID != userID {
		return nil, ErrSessionForbidden
	}
	return state, nil
}

// Append 把一轮或多条消息合并进会话缓存，不直接访问 MySQL
func (s *SessionStore) Append(ctx context.Context, userID string,
	sessionID int64, messages ...model.ChatMessage) error {
	if len(messages) == 0 {
		return nil
	}

	for attempt := 0; attempt < 8; attempt++ {
		state, err := s.load(ctx, sessionID)
		if err != nil {
			return err
		}

		now := time.Now().UnixMilli()
		if state == nil {
			state = &cache.AgentSessionState{
				SessionID:   sessionID,
				UserID:      userID,
				ChatContent: []model.ChatMessage{},
				CreatedAt:   now,
			}
		}
		if state.UserID != userID {
			return ErrSessionForbidden
		}

		expectedVersion := state.ContentVersion
		state.ChatContent = append(state.ChatContent, messages...)
		if state.Title == "" {
			state.Title = buildAgentSessionTitle(messages)
		}
		state.ContentVersion = expectedVersion + 1
		state.UpdatedAt = now

		saved, err := s.cache.SaveIfVersion(ctx, state, expectedVersion)
		if err != nil {
			return err
		}
		if saved {
			return nil
		}
	}

	return errors.New("会话并发更新频繁，请稍后重试")
}

func buildAgentSessionTitle(messages []model.ChatMessage) string {
	for _, message := range messages {
		if message.Role != "user" {
			continue
		}
		content := strings.TrimSpace(message.Content)
		if content == "" {
			continue
		}

		runes := []rune(content)
		if len(runes) <= agentSessionTitleMaxRunes {
			return string(runes)
		}
		return string(runes[:agentSessionTitleMaxRunes]) + "..."
	}
	return "新对话"
}
