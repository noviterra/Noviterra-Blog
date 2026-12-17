package worker

import (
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
	go w.loop(ctx)
}

// Stop 优雅关闭
func (w *ViewSyncWorker) Stop() {
	close(w.stopCh)
}

func (w *ViewSyncWorker) loop(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.flush(context.Background())
			return
		case <-w.stopCh:
			w.flush(context.Background())
			return
		case <-ticker.C:
			w.flush(context.Background())
		}
	}
}

func (w *ViewSyncWorker) flush(ctx context.Context) {
	articleIDs, err := w.commentCache.ScanViewKeys(ctx)
	if err != nil {
		logx.Errorf("扫描文章浏览量keys失败：%v", err)
		return
	}
	if len(articleIDs) == 0 {
		return
	}

	deltas := make(map[int64]int64, len(articleIDs))
	for _, articleID := range articleIDs {
		count, err := w.commentCache.DrainView(ctx, articleID)
		if err != nil {
			logx.Errorf("读取并清理文章%d浏览量失败：%v", articleID, err)
			continue
		}
		if count > 0 {
			deltas[articleID] = count
		}
	}
	if len(deltas) == 0 {
		return
	}

	if err := w.commentRepository.UpsertViewStatus(ctx, deltas); err != nil {
		logx.Errorf("同步浏览量到MySQL失败：%v", err)

		for articleID, count := range deltas {
			if restoreErr := w.commentCache.IncrByView(ctx, articleID, count); restoreErr != nil {
				logx.Errorf(
					"浏览量回写Redis失败，articleID=%d, count=%d, err=%v",
					articleID,
					count,
					restoreErr,
				)
			}
		}
	}
}
