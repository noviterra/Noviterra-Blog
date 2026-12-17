package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getArticleListInteractionCommentResponse interface {
		SuccessGetArticleListInteraction(resp *commentrpc.GetArticleListInteractionResponse,
			logined bool, datas []commentrpc.ArticleInteraction) (*commentrpc.GetArticleListInteractionResponse, error)
		FailGetArticleListInteraction(resp *commentrpc.GetArticleListInteractionResponse,
			msg string, status int32, code int64) (*commentrpc.GetArticleListInteractionResponse, error)
		FailGetArticleListInteractionWithErr(resp *commentrpc.GetArticleListInteractionResponse,
			err error) (*commentrpc.GetArticleListInteractionResponse, error)
	}
	getArticleListInteractionArticleValidate interface {
		ValidateSnowID(id int64) (int64, error)
	}
	getArticleListInteractionCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getArticleListInteractionCommentCache interface {
		GetLikeCount(ctx context.Context, articleID int64) (int64, error)
		GetCollectCount(ctx context.Context, articleID int64) (int64, error)
		IsLiked(ctx context.Context, articleID int64, userID string) (bool, error)
		IsCollect(ctx context.Context, articleID int64, userID string) (bool, error)
	}
	getArticleListInteractionCommentRepository interface {
		GetArticleViewCounts(ctx context.Context, articleID int64) (int64, error)
	}
	GetArticleListInteractionLogic struct {
		ctx context.Context
		logx.Logger
		commentResponse   getArticleListInteractionCommentResponse
		articleValidate   getArticleListInteractionArticleValidate
		commentCache      getArticleListInteractionCommentCache
		ctxdata           getArticleListInteractionCtxdata
		commentRepository getArticleListInteractionCommentRepository
	}
)

func NewGetArticleListInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListInteractionLogic {
	return &GetArticleListInteractionLogic{
		ctx:               ctx,
		Logger:            logx.WithContext(ctx),
		commentResponse:   svcCtx.CommentResponse,
		articleValidate:   svcCtx.ArticleValidate,
		commentCache:      svcCtx.CommentCache,
		ctxdata:           svcCtx.CtxData,
		commentRepository: svcCtx.CommentRepository,
	}
}

// 得到文章列表中全部文章的浏览量、点赞收藏状态与数量
func (l *GetArticleListInteractionLogic) GetArticleListInteraction(in *commentrpc.GetArticleListInteractionRequest) (*commentrpc.GetArticleListInteractionResponse, error) {
	resp := new(commentrpc.GetArticleListInteractionResponse)
	var logined bool

	// 参数校验
	var articleIDs = make([]int64, 0, len(in.ArticleIDs))
	for index, articleID := range in.ArticleIDs {
		aid, err := l.articleValidate.ValidateSnowID(articleID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：文章ID校验失败",
				logx.Field("index", index),
				logx.Field("article-id", articleID),
				logx.Field("error", err),
			)
			continue
		}
		articleIDs = append(articleIDs, aid)
	}

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		logined = false
	} else {
		logined = true
	}

	if !logined {
		l.Infow("获取文章列表互动信息：用户未登录，返回空结果",
			logx.Field("article-count", len(articleIDs)),
		)
		return l.commentResponse.SuccessGetArticleListInteraction(resp,
			logined, nil)
	}

	result := make([]commentrpc.ArticleInteraction, 0, len(articleIDs))
	var err error
	failedCount := 0
	for _, articleID := range articleIDs {
		var r commentrpc.ArticleInteraction
		r.ArticleID = articleID
		// 每个出现err之后仅记录日志 不直接返回err
		r.Liked, err = l.commentCache.IsLiked(l.ctx, r.ArticleID, userID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：读取文章点赞状态失败",
				logx.Field("article-id", r.ArticleID),
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.LikeCount, err = l.commentCache.GetLikeCount(l.ctx, r.ArticleID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：读取文章点赞数失败",
				logx.Field("article-id", r.ArticleID),
				logx.Field("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.Collected, err = l.commentCache.IsCollect(l.ctx, r.ArticleID, userID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：读取文章收藏状态失败",
				logx.Field("article-id", r.ArticleID),
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.CollectCount, err = l.commentCache.GetCollectCount(l.ctx, r.ArticleID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：读取文章收藏数失败",
				logx.Field("article-id", r.ArticleID),
				logx.Field("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}

		r.ViewCount, err = l.commentRepository.GetArticleViewCounts(l.ctx, r.ArticleID)
		if err != nil {
			l.Errorw("获取文章列表互动信息：读取文章浏览量失败",
				logx.Field("article-id", r.ArticleID),
				logx.Field("error", err),
			)
			r.Err = true
			failedCount++
			continue
		}
	}

	l.Infow("获取文章列表互动信息成功",
		logx.Field("requested-count", len(in.ArticleIDs)),
		logx.Field("valid-count", len(articleIDs)),
		logx.Field("result-count", len(result)),
		logx.Field("failed-count", failedCount),
		logx.Field("logined", logined),
	)
	return l.commentResponse.SuccessGetArticleListInteraction(resp, logined, result)
}
