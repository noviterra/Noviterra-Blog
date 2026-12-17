package worker

import (
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// ViewSyncWorker 独立同步文章浏览量增量到 MySQL
// 与点赞/收藏队列完全解耦，不再依赖事件触发
type ViewSyncWorker struct {
	commentCache      *cache.CommentCache
	commentRepository *repo.CommentRepository
	interval          time.Duration
	stopCh            chan struct{}
}

func NewViewSyncWorker(commentCache *cache.CommentCache,
	commentRepository *repo.CommentRepository) *ViewSyncWorker {
	return &ViewSyncWorker{
		commentCache:      commentCache,
		commentRepository: commentRepository,
		interval:          5 * time.Second,
		stopCh:            make(chan struct{}),
	}
}

// Start 启动后台循环
func (w *ViewSyncWorker) Start(ctx context.Context) {
	logging.Logger(ctx, "worker.view-sync", "start").Info(
		"浏览量同步 Worker 启动",
		logx.Field("interval", w.interval.String()),
	)
	go w.loop(ctx)
}

// Stop 优雅关闭
func (w *ViewSyncWorker) Stop() {
	logging.Logger(context.Background(), "worker.view-sync", "stop").Info(
		"浏览量同步 Worker 收到停止信号",
	)
	close(w.stopCh)
}

func (w *ViewSyncWorker) loop(ctx context.Context) {
	defer logging.Recover(ctx, "worker.view-sync", "loop")
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			logging.Logger(ctx, "worker.view-sync", "shutdown").Info(
				"浏览量同步 Worker 上下文取消，开始执行最后一次刷新",
			)
			w.flush(context.Background())
			logging.Logger(ctx, "worker.view-sync", "shutdown").Info(
				"浏览量同步 Worker 已退出",
			)
			return
		case <-w.stopCh:
			logging.Logger(ctx, "worker.view-sync", "shutdown").Info(
				"浏览量同步 Worker 开始执行最后一次刷新",
			)
			w.flush(context.Background())
			logging.Logger(ctx, "worker.view-sync", "shutdown").Info(
				"浏览量同步 Worker 已退出",
			)
			return
		case <-ticker.C:
			w.flush(context.Background())
		}
	}
}

func (w *ViewSyncWorker) flush(ctx context.Context) {
	startedAt := time.Now()
	logger := logging.Logger(ctx, "worker.view-sync", "flush")
	articleIDs, err := w.commentCache.ScanViewKeys(ctx)
	if err != nil {
		logger.Error(
			"扫描文章浏览量 keys 失败，等待下轮重试",
			logx.Field("error", err),
			logging.Duration(startedAt),
		)
		return
	}
	if len(articleIDs) == 0 {
		return
	}

	deltas := make(map[int64]int64, len(articleIDs))
	drainFailed := 0
	for _, articleID := range articleIDs {
		count, err := w.commentCache.DrainView(ctx, articleID)
		if err != nil {
			drainFailed++
			logger.Error(
				"读取并清理文章浏览量失败，下一轮重新扫描",
				logx.Field("article-id", articleID),
				logx.Field("error", err),
			)
			continue
		}
		if count > 0 {
			deltas[articleID] = count
		}
	}
	if len(deltas) == 0 {
		if drainFailed > 0 {
			logger.Error(
				"本轮浏览量同步未取得有效增量",
				logx.Field("scanned-count", len(articleIDs)),
				logx.Field("drain-failed", drainFailed),
				logging.Duration(startedAt),
			)
		}
		return
	}

	if err := w.commentRepository.UpsertViewStatus(ctx, deltas); err != nil {
		logger.Error(
			"同步浏览量到 MySQL 失败，开始将增量回写 Redis",
			logx.Field("article-count", len(deltas)),
			logx.Field("error", err),
			logging.Duration(startedAt),
		)

		restoreFailed := 0
		for articleID, count := range deltas {
			if restoreErr := w.commentCache.IncrByView(ctx, articleID, count); restoreErr != nil {
				restoreFailed++
				logger.Error(
					"浏览量增量回写 Redis 失败，存在数据丢失风险",
					logx.Field("article-id", articleID),
					logx.Field("count", count),
					logx.Field("error", restoreErr),
				)
			}
		}
		logger.Error(
			"浏览量同步失败后的 Redis 回写结束",
			logx.Field("article-count", len(deltas)),
			logx.Field("restore-failed", restoreFailed),
			logging.Duration(startedAt),
		)
		return
	}

	var totalDelta int64
	for _, count := range deltas {
		totalDelta += count
	}
	logger.Info(
		"浏览量同步完成",
		logx.Field("article-count", len(deltas)),
		logx.Field("view-delta", totalDelta),
		logx.Field("drain-failed", drainFailed),
		logging.Duration(startedAt),
	)
}
