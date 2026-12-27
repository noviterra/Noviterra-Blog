package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetArticleInteractionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArticleInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleInteractionLogic {
	return &GetArticleInteractionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetArticleInteractionLogic) GetArticleInteraction(in *commentrpc.GetArticleInteractionRequest) (*commentrpc.GetArticleInteractionResponse, error) {
	resp := new(commentrpc.GetArticleInteractionResponse)
	var data commentrpc.ArticleInteraction
	rawArticleID := int64(0)
	if in != nil {
		rawArticleID = in.ArticleID
	}

	if in == nil || rawArticleID <= 0 {
		l.Errorw("获取文章互动信息：参数校验失败",
			logx.Field("article-id", rawArticleID),
		)
		return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "文章或用户信息无效",
			errcode.InvalidParam, errcode.GetArticleInteractionFail)
	}

	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	articleID, err := articleValidate.ValidateSnowID(rawArticleID)
	if err != nil {
		l.Errorw("获取文章互动信息：文章ID校验失败",
			logx.Field("article-id", rawArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetArticleInteractionResponseWithErr(resp, err)
	}
	data.ArticleID = articleID

	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	logined := userID != ""

	likeCount, err := l.svcCtx.CommentCache.GetLikeCount(l.ctx, data.ArticleID)
	if err != nil {
		l.Errorw("获取文章互动信息：读取文章点赞数失败",
			logx.Field("article-id", data.ArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "文章相关互动数据加载失败！",
			errcode.InternalError, errcode.Failed)
	}

	collectCount, err := l.svcCtx.CommentCache.GetCollectCount(l.ctx, data.ArticleID)
	if err != nil {
		l.Errorw("获取文章互动信息：读取文章收藏数失败",
			logx.Field("article-id", data.ArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "文章相关互动数据加载失败！",
			errcode.InternalError, errcode.Failed)
	}

	viewCount, err := l.svcCtx.CommentRepository.GetArticleViewCounts(l.ctx, data.ArticleID)
	if err != nil {
		l.Errorw("获取文章互动信息：读取文章浏览量失败",
			logx.Field("article-id", data.ArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "文章相关互动数据加载失败！",
			errcode.InternalError, errcode.Failed)
	}

	data.LikeCount = likeCount
	data.CollectCount = collectCount
	data.ViewCount = viewCount

	// 登录之后才能看到的自己是否点赞、收藏
	if logined {
		liked, err := l.svcCtx.CommentCache.IsLiked(l.ctx, data.ArticleID, userID)
		if err != nil {
			l.Errorw("获取文章互动信息：读取文章点赞状态失败",
				logx.Field("article-id", data.ArticleID),
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "读取点赞状态失败！",
				errcode.InternalError, errcode.Failed)
		}

		collected, err := l.svcCtx.CommentCache.IsCollect(l.ctx, data.ArticleID, userID)
		if err != nil {
			l.Errorw("获取文章互动信息：读取文章收藏状态失败",
				logx.Field("article-id", data.ArticleID),
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			return l.svcCtx.CommentResponse.FailGetArticleInteractionResponse(resp, "读取收藏状态失败！",
				errcode.InternalError, errcode.Failed)
		}

		data.Liked = liked
		data.Collected = collected
	}

	l.Infow("获取文章互动信息成功",
		logx.Field("article-id", data.ArticleID),
		logx.Field("logined", logined),
		logx.Field("liked", data.Liked),
		logx.Field("collected", data.Collected),
		logx.Field("like-count", data.LikeCount),
		logx.Field("collect-count", data.CollectCount),
		logx.Field("view-count", data.ViewCount),
	)
	return l.svcCtx.CommentResponse.SuccessGetArticleInteractionResponse(resp, logined, &data)
}
