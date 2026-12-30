package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

type LikeArticleLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLikeArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LikeArticleLogic {
	return &LikeArticleLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 对文章的点赞操作
func (l *LikeArticleLogic) LikeArticle(in *commentrpc.LikeArticleRequest) (*commentrpc.Response, error) {

	resp := new(commentrpc.Response)
	// 身份校验
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.CommentResponse.FailResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.CommentUserInfoInvalid)
	}

	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	commentValidate := validate.NewCommentValidate(identityValidate, validate.NewArticleValidate(identityValidate))
	likeInfo, err := commentValidate.ValidateLikeComment(validate.InputLikeComment{
		ArticleID: in.ArticleID,
		UserID:    in.OperatorID,
		Action:    in.Action,
	}, "like")
	if err != nil {
		l.Error("校验点赞文章参数失败",
			zap.Any("article-id", in.ArticleID),
			zap.Any("user-info", userID),
			zap.Any("operator-id", in.OperatorID),
			zap.Any("action", in.Action),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponseWithErr(resp, err)
	}

	switch likeInfo.Action {
	case "like":
		return l.LikeHandler(resp, likeInfo.ArticleID, likeInfo.UserID)
	case "unlike":
		return l.UnLikeHandler(resp, likeInfo.ArticleID, likeInfo.UserID)
	default:
		l.Error("无效的点赞操作",
			zap.Any("article-id", likeInfo.ArticleID),
			zap.Any("user-info", likeInfo.UserID),
			zap.Any("action", likeInfo.Action),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "无效的操作！",
			errcode.InvalidParam, errcode.CommentActionInvalid)
	}
}

func (l *LikeArticleLogic) LikeHandler(resp *commentrpc.Response, articleID int64, userID string) (*commentrpc.Response, error) {
	result, _, err := l.svcCtx.CommentCache.Like(l.ctx, articleID, userID)
	if err != nil {
		l.Error("缓存操作失败：点赞文章失败",
			zap.Any("user-info", userID),
			zap.Any("article-id", articleID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "系统繁忙，请稍后重试！",
			errcode.InternalError, errcode.LikeArticleFail)
	}
	if !result {
		l.Error("用户重复点赞文章",
			zap.Any("user-info", userID),
			zap.Any("article-id", articleID),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "你已经点过赞了！",
			errcode.InvalidParam, errcode.ArticleAlreadyLiked)
	}

	// 异步推入同步队列 不阻塞用户响应
	go l.pushSync(articleID, userID, "like")

	l.Info("用户点赞文章成功",
		zap.Any("user-info", userID),
		zap.Any("article-id", articleID),
	)
	return l.svcCtx.CommentResponse.SuccessResponse(resp, "点赞成功！")
}

func (l *LikeArticleLogic) UnLikeHandler(resp *commentrpc.Response, articleID int64, userID string) (*commentrpc.Response, error) {
	result, _, err := l.svcCtx.CommentCache.Unlike(l.ctx, articleID, userID)
	if err != nil {
		l.Error("缓存操作失败：取消点赞文章失败",
			zap.Any("user-info", userID),
			zap.Any("article-id", articleID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "系统繁忙，请稍后重试！",
			errcode.InternalError, errcode.UnlikeArticleFail)
	}
	if !result {
		l.Error("用户还未点赞文章",
			zap.Any("user-info", userID),
			zap.Any("article-id", articleID),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "你还未点赞！",
			errcode.InvalidParam, errcode.ArticleNotLiked)
	}

	// 异步推入同步队列 不阻塞用户响应
	go l.pushSync(articleID, userID, "unlike")

	l.Info("用户取消点赞文章成功",
		zap.Any("user-info", userID),
		zap.Any("article-id", articleID),
	)
	return l.svcCtx.CommentResponse.SuccessResponse(resp, "取消点赞成功！")
}

func (l *LikeArticleLogic) pushSync(articleID int64, userID, action string) {
	defer logging.Recover(context.Background(), "comment.like-event", "enqueue")
	err := l.svcCtx.CommentCache.PushSyncEvent(context.Background(), model.SyncEvent{
		ArticleID: articleID,
		UserID:    userID,
		Action:    action,
	})
	if err != nil {
		l.Error("缓存操作失败：写入点赞同步事件失败",
			zap.Any("user-info", userID),
			zap.Any("article-id", articleID),
			zap.Any("action", action),
			zap.Any("error", err),
		)
		return
	}
	l.Debug("点赞同步事件入队成功",
		zap.Any("user-info", userID),
		zap.Any("article-id", articleID),
		zap.Any("action", action),
	)
}
