package worker

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
	"context"
	"fmt"
	"time"
)

type LikeSyncWorker struct {
	commentCache      *cache.CommentCache
	commentRepository *repo.CommentRepository
	batchSize         int           // 每次最多拉取多少条队列数据
	interval          time.Duration // 拉取间隔
	stopCh            chan struct{}
}

func NewLikeSyncWorker(commentCache *cache.CommentCache,
	commentRepository *repo.CommentRepository) *LikeSyncWorker {
	return &LikeSyncWorker{
		commentCache:      commentCache,
		commentRepository: commentRepository,
		batchSize:         200,
		interval:          5 * time.Second,
		stopCh:            make(chan struct{}),
	}
}

// Start 启动后台循环
func (lsw *LikeSyncWorker) Start(ctx context.Context) {
	go lsw.loop(ctx)
}

// Stop 优雅关闭
func (lsw *LikeSyncWorker) Stop() {
	close(lsw.stopCh)
}

// loop 循环操作
func (lsw *LikeSyncWorker) loop(ctx context.Context) {
	ticker := time.NewTicker(lsw.interval)
	defer ticker.Stop()
	// 定时任务使用独立的 Background context，不受外部 cancel 影响
	for {
		select {
		case <-ctx.Done():
			// 退出前做最后一次flush 尽量不丢数据
			lsw.flush(context.Background())
			return
		case <-lsw.stopCh:
			lsw.flush(context.Background())
			return
		case <-ticker.C:
			lsw.flush(context.Background())
		}
	}
}

func (lsw *LikeSyncWorker) flush(ctx context.Context) {
	// 查看（不删除）事件
	events, err := lsw.commentCache.PeekLikeSyncEvents(ctx, lsw.batchSize)
	if err != nil {
		return
	}
	if len(events) == 0 {
		return
	}

	// 处理所有事件 去重聚合、写入DB
	if err := lsw.proccessEvents(ctx, events); err != nil {
		return
	}

	// 全部成功后再进行删除
	if err := lsw.commentCache.AckLikeSyncEvents(ctx, len(events)); err != nil {
		return
	}
}

// proccessEvents 将事件去重聚合后批量处理
// 事件记录的数据包含了点赞系列
func (lsw *LikeSyncWorker) proccessEvents(ctx context.Context, events []model.SyncEvent) error {
	// 去重聚合
	userLikeArticleSet := make(map[string]map[int64]struct{}) // 用户
	articleLikeSet := make(map[int64]struct{})

	// 区分action
	for _, event := range events {
		if event.UserID == "" || event.ArticleID <= 0 {
			continue
		}
		if event.Action != "like" && event.Action != "unlike" {
			continue
		}
		if userLikeArticleSet[event.UserID] == nil {
			userLikeArticleSet[event.UserID] = make(map[int64]struct{})
		}
		// 一个事件仅记录一个行为 一个用户对一个文章点赞并收藏为两个事件
		// 不会丢失收藏事件
		userLikeArticleSet[event.UserID][event.ArticleID] = struct{}{}
		articleLikeSet[event.ArticleID] = struct{}{}
	}

	// 批量查询Redis （每个用户与每篇文章只查一次）
	// 查询每篇文章的点赞总数
	articleLikeCounts := make(map[int64]int64, len(articleLikeSet))
	for articleID := range articleLikeSet {
		count, err := lsw.commentCache.GetLikeCount(ctx, articleID)
		if err != nil {
			return fmt.Errorf("获取文章点赞总数失败：%w", err)
		}
		articleLikeCounts[articleID] = count
	}

	// 每个用户点赞的文章列表
	userLikedArticles := make(map[string][]int64, len(userLikeArticleSet))
	for userID := range userLikeArticleSet {
		articles, err := lsw.commentCache.GetUserLikedArticles(ctx, userID)
		if err != nil {
			return fmt.Errorf("获取用户点赞文章列表失败：%w", err)
		}
		userLikedArticles[userID] = articles
	}

	if err := lsw.commentRepository.UpsertLikeStatus(ctx, userLikedArticles, articleLikeCounts); err != nil {
		return err
	}

	return nil
}
