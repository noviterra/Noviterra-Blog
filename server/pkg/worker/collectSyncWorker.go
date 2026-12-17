package worker

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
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
	go w.loop(ctx)
}

func (w *CollectSyncWorker) Stop() {
	close(w.stopCh)
}

func (w *CollectSyncWorker) loop(ctx context.Context) {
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

func (w *CollectSyncWorker) flush(ctx context.Context) {
	events, err := w.commentCache.PeekCollectSyncEvents(ctx, w.batchSize)
	if err != nil {
		logx.Errorf("读取收藏同步事件失败：%v", err)
		return
	}
	if len(events) == 0 {
		return
	}

	if err := w.processEvents(ctx, events); err != nil {
		logx.Errorf("同步收藏数据到MySQL失败：%v", err)
		return
	}

	if err := w.commentCache.AckCollectSyncEvents(ctx, len(events)); err != nil {
		logx.Errorf("确认收藏同步事件失败：%v", err)
	}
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
