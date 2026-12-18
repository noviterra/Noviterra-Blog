package worker

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type AgentSessionSyncWorker struct {
	sessionCache    *cache.AgentCache
	agentRepository *repo.AgentRepository
	batchSize       int
	interval        time.Duration
	stopCh          chan struct{}
}

func NewAgentSessionSyncWorker(
	sessionCache *cache.AgentCache,
	agentRepository *repo.AgentRepository,
) *AgentSessionSyncWorker {
	return &AgentSessionSyncWorker{
		sessionCache:    sessionCache,
		agentRepository: agentRepository,
		batchSize:       100,
		interval:        time.Second,
		stopCh:          make(chan struct{}),
	}
}

func (w *AgentSessionSyncWorker) Start(ctx context.Context) {
	go w.loop(ctx)
}

func (w *AgentSessionSyncWorker) Stop() {
	close(w.stopCh)
}

func (w *AgentSessionSyncWorker) loop(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.flushWithTimeout()
			return
		case <-w.stopCh:
			w.flushWithTimeout()
			return
		case <-ticker.C:
			w.flush(ctx)
		}
	}
}

func (w *AgentSessionSyncWorker) flushWithTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	w.flush(ctx)
}

func (w *AgentSessionSyncWorker) flush(ctx context.Context) {
	logger := logx.WithContext(ctx)

	sessionIDs, err := w.sessionCache.DueSessionIDs(ctx, time.Now(), w.batchSize)
	if err != nil {
		logger.Errorf("读取待落库会话失败",
			logx.Field("error", err),
		)
		return
	}
	if len(sessionIDs) == 0 {
		return
	}

	records := make([]repo.AgentSessionAggregate, 0, len(sessionIDs))
	versions := make(map[int64]int64, len(sessionIDs))

	for _, sessionID := range sessionIDs {
		state, err := w.sessionCache.Get(ctx, sessionID)
		if err != nil {
			logger.Error("读取待落库会话缓存失败",
				logx.Field("session-id", sessionID),
				logx.Field("error", err),
			)
			continue
		}

		// 脏队列存在但缓存已经丢失，只能移除脏标记，等待下次查询从 MySQL 重建
		if state == nil {
			logger.Error("待落库会话缓存已丢失",
				logx.Field("session-id", sessionID),
			)
			_, _ = w.sessionCache.AckDirty(ctx, sessionID, 0)
			continue
		}

		records = append(records, toAgentSessionAggregate(state))
		versions[sessionID] = state.ContentVersion
	}

	if len(records) == 0 {
		return
	}

	if err := w.agentRepository.BatchUpsertAgentSessions(ctx, records); err != nil {
		// 不清除脏标记，下一轮自动重试。
		logger.Error("批量同步会话到 MySQL 失败",
			logx.Field("session-count", len(records)),
			logx.Field("error", err),
		)
		return
	}

	for sessionID, version := range versions {
		acked, err := w.sessionCache.AckDirty(ctx, sessionID, version)
		if err != nil {
			logger.Error("确认会话落库版本失败",
				logx.Field("session-id", sessionID),
				logx.Field("error", err),
			)
			continue
		}
		if !acked {
			// 落库期间又出现了新消息，保留脏标记等待下一轮继续写入。
			continue
		}
	}
}

func toAgentSessionAggregate(state *cache.AgentSessionState) repo.AgentSessionAggregate {
	createdAt := time.UnixMilli(state.CreatedAt)
	updatedAt := time.UnixMilli(state.UpdatedAt)
	if updatedAt.Before(createdAt) {
		updatedAt = createdAt
	}

	message := make([]model.ChatMessage, len(state.ChatContent))
	copy(message, state.ChatContent)

	return repo.AgentSessionAggregate{
		Session: model.AgentSession{
			SessionID: state.SessionID,
			Title:     state.Title,
			UserID:    state.UserID,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		},
		Content: model.AgentSessionContent{
			SessionID:      state.SessionID,
			ChatContent:    message,
			ContentVersion: state.ContentVersion,
			CreatedAt:      createdAt,
			UpdatedAt:      updatedAt,
		},
	}
}
