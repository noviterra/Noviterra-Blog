package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

type GetArticleListInteractionLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArticleListInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListInteractionLogic {
	return &GetArticleListInteractionLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到文章列表中全部文章的浏览量、点赞收藏状态与数量
func (l *GetArticleListInteractionLogic) GetArticleListInteraction(in *commentrpc.GetArticleListInteractionRequest) (*commentrpc.GetArticleListInteractionResponse, error) {
	resp := new(commentrpc.GetArticleListInteractionResponse)
	var logined bool

	// 参数校验
	var articleIDs = make([]int64, 0, len(in.ArticleIDs))
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	for index, articleID := range in.ArticleIDs {
		aid, err := articleValidate.ValidateSnowID(articleID)
		if err != nil {
			l.Error("获取文章列表互动信息：文章ID校验失败",
				zap.Any("index", index),
				zap.Any("article-id", articleID),
				zap.Any("error", err),
			)
			continue
		}
		articleIDs = append(articleIDs, aid)
	}

	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		logined = false
	} else {
		logined = true
	}

	result := make([]*commentrpc.ArticleInteraction, 0, len(articleIDs))
	var err error
	failedCount := 0
	for _, articleID := range articleIDs {
		var r commentrpc.ArticleInteraction
		r.ArticleID = articleID
		// 每个出现err之后仅记录日志 不直接返回err
		r.LikeCount, err = l.svcCtx.CommentCache.GetLikeCount(l.ctx, r.ArticleID)
		if err != nil {
			l.Error("获取文章列表互动信息：读取文章点赞数失败",
				zap.Any("article-id", r.ArticleID),
				zap.Any("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.CollectCount, err = l.svcCtx.CommentCache.GetCollectCount(l.ctx, r.ArticleID)
		if err != nil {
			l.Error("获取文章列表互动信息：读取文章收藏数失败",
				zap.Any("article-id", r.ArticleID),
				zap.Any("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.ViewCount, err = l.svcCtx.CommentRepository.GetArticleViewCounts(l.ctx, r.ArticleID)
		if err != nil {
			l.Error("获取文章列表互动信息：读取文章浏览量失败",
				zap.Any("article-id", r.ArticleID),
				zap.Any("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		// 登录状态才能点赞or收藏的状态 否则只能看到总数
		if logined {
			r.Liked, err = l.svcCtx.CommentCache.IsLiked(l.ctx, r.ArticleID, userID)
			if err != nil {
				l.Error("获取文章列表互动信息：读取文章点赞状态失败",
					zap.Any("article-id", r.ArticleID),
					zap.Any("user-id", userID),
					zap.Any("error", err),
				)
				r.Err = true
				failedCount++
				continue
			}

			r.Collected, err = l.svcCtx.CommentCache.IsCollect(l.ctx, r.ArticleID, userID)
			if err != nil {
				l.Error("获取文章列表互动信息：读取文章收藏状态失败",
					zap.Any("article-id", r.ArticleID),
					zap.Any("user-id", userID),
					zap.Any("error", err),
				)
				r.Err = true
				failedCount++
				continue
			}
		}

		result = append(result, &r)
	}

	l.Info("获取文章列表互动信息成功",
		zap.Any("requested-count", len(in.ArticleIDs)),
		zap.Any("valid-count", len(articleIDs)),
		zap.Any("result-count", len(result)),
		zap.Any("failed-count", failedCount),
		zap.Any("logined", logined),
	)
	return l.svcCtx.CommentResponse.SuccessGetArticleListInteraction(resp, logined, result)
}
