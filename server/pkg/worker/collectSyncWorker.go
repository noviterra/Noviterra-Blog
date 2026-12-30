package worker

import (
	"context"
	"fmt"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/pkg/shared/logging"

	"go.uber.org/zap"
)

// CollectSyncWorker 只同步收藏状态与收藏总数
type CollectSyncWorker struct {
	commentCache      *cache.CommentCache
	commentRepository *repo.CommentRepository
	batchSize         int
	interval          time.Duration
	stopCh            chan struct{}
}

func NewCollectSyncWorker(
	commentCache *cache.CommentCache,
	commentRepository *repo.CommentRepository,
) *CollectSyncWorker {
	return &CollectSyncWorker{
		commentCache:      commentCache,
		commentRepository: commentRepository,
		batchSize:         200,
		interval:          5 * time.Second,
		stopCh:            make(chan struct{}),
	}
}

func (w *CollectSyncWorker) Start(ctx context.Context) {
	logging.Logger(ctx, "worker.collect-sync", "start").Info(
		"收藏同步 Worker 启动",
		zap.Any("interval", w.interval.String()),
		zap.Any("batch-size", w.batchSize),
	)
	go w.loop(ctx)
}

func (w *CollectSyncWorker) Stop() {
	logging.Logger(context.Background(), "worker.collect-sync", "stop").Info(
		"收藏同步 Worker 收到停止信号",
	)
	close(w.stopCh)
}

func (w *CollectSyncWorker) loop(ctx context.Context) {
	defer logging.Recover(ctx, "worker.collect-sync", "loop")
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logging.Logger(ctx, "worker.collect-sync", "shutdown").Info(
				"收藏同步 Worker 上下文取消，开始执行最后一次刷新",
			)
			w.flush(context.Background())
			logging.Logger(ctx, "worker.collect-sync", "shutdown").Info(
				"收藏同步 Worker 已退出",
			)
			return
		case <-w.stopCh:
			logging.Logger(ctx, "worker.collect-sync", "shutdown").Info(
				"收藏同步 Worker 开始执行最后一次刷新",
			)
			w.flush(context.Background())
			logging.Logger(ctx, "worker.collect-sync", "shutdown").Info(
				"收藏同步 Worker 已退出",
			)
			return
		case <-ticker.C:
			w.flush(context.Background())
		}
	}
}

func (w *CollectSyncWorker) flush(ctx context.Context) {
	startedAt := time.Now()
	logger := logging.Logger(ctx, "worker.collect-sync", "flush")
	events, err := w.commentCache.PeekCollectSyncEvents(ctx, w.batchSize)
	if err != nil {
		logger.Error(
			"读取收藏同步事件失败，等待下轮重试",
			zap.Any("error", err),
			logging.Duration(startedAt),
		)
		return
	}
	if len(events) == 0 {
		return
	}

	if err := w.processEvents(ctx, events); err != nil {
		logger.Error(
			"同步收藏数据到 MySQL 失败，事件保留在队列等待重试",
			zap.Any("event-count", len(events)),
			zap.Any("error", err),
			logging.Duration(startedAt),
		)
		return
	}

	if err := w.commentCache.AckCollectSyncEvents(ctx, len(events)); err != nil {
		logger.Error(
			"收藏同步事件已写入 MySQL，但确认队列失败",
			zap.Any("event-count", len(events)),
			zap.Any("error", err),
			logging.Duration(startedAt),
		)
		return
	}

	logger.Info(
		"收藏同步完成",
		zap.Any("event-count", len(events)),
		logging.Duration(startedAt),
	)
}

func (w *CollectSyncWorker) processEvents(ctx context.Context, events []model.SyncEvent) error {
	userCollectArticleSet := make(map[string]map[int64]struct{})
	articleCollectSet := make(map[int64]struct{})

	for _, event := range events {
		if event.UserID == "" || event.ArticleID <= 0 {
			continue
		}
		if event.Action != "collect" && event.Action != "uncollect" {
			continue
		}

		if userCollectArticleSet[event.UserID] == nil {
			userCollectArticleSet[event.UserID] = make(map[int64]struct{})
		}
		userCollectArticleSet[event.UserID][event.ArticleID] = struct{}{}
		articleCollectSet[event.ArticleID] = struct{}{}
	}

	articleCollectCount := make(map[int64]int64, len(articleCollectSet))
	for articleID := range articleCollectSet {
		count, err := w.commentCache.GetCollectCount(ctx, articleID)
		if err != nil {
			return fmt.Errorf("获取文章%d收藏总数失败：%w", articleID, err)
		}
		articleCollectCount[articleID] = count
	}

	userCollectArticles := make(map[string][]int64, len(userCollectArticleSet))
	for userID := range userCollectArticleSet {
		articles, err := w.commentCache.GetUserCollectedArticles(ctx, userID)
		if err != nil {
			return fmt.Errorf("获取用户%s收藏文章列表失败：%w", userID, err)
		}
		userCollectArticles[userID] = articles
	}

	if err := w.commentRepository.UpsertCollectStatus(
		ctx,
		userCollectArticles,
		articleCollectCount,
	); err != nil {
		return err
	}

	return nil
}
