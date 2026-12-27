package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"

	"github.com/zeromicro/go-zero/core/logx"
)

type CollectArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCollectArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CollectArticleLogic {
	return &CollectArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 对文章的收藏操作
func (l *CollectArticleLogic) CollectArticle(in *commentrpc.CollectArticleRequest) (*commentrpc.Response, error) {
	// todo: add your logic here and delete this line
	resp := new(commentrpc.Response)
	// 身份校验
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.CommentResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.CommentUserInfoInvalid)
	}

	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	commentValidate := validate.NewCommentValidate(identityValidate, validate.NewArticleValidate(identityValidate))
	collectArticlereq, err := commentValidate.ValidateLikeComment(validate.InputLikeComment{
		ArticleID: in.ArticleID,
		UserID:    id,
		Action:    in.Action,
	}, "collect")
	if err != nil {
		l.Errorw("校验收藏文章参数失败",
			logx.Field("article-id", in.ArticleID),
			logx.Field("user-info", id),
			logx.Field("action", in.Action),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponseWithErr(resp, err)
	}
	switch collectArticlereq.Action {
	case "collect":
		return l.collectHandler(resp, collectArticlereq.ArticleID, collectArticlereq.UserID)
	case "uncollect":
		return l.unCollectHandler(resp, collectArticlereq.ArticleID, collectArticlereq.UserID)
	default:
		l.Errorw("无效的收藏操作",
			logx.Field("article-id", collectArticlereq.ArticleID),
			logx.Field("user-info", collectArticlereq.UserID),
			logx.Field("action", collectArticlereq.Action),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "无效的操作！",
			errcode.InternalError, errcode.CommentActionInvalid)
	}
}

func (l *CollectArticleLogic) collectHandler(resp *commentrpc.Response, articleID int64, userID string) (*commentrpc.Response, error) {
	result, _, err := l.svcCtx.CommentCache.Collect(l.ctx, articleID, userID)
	if err != nil {
		l.Errorw("缓存操作失败：收藏文章失败",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "系统繁忙，收藏失败！",
			errcode.InternalError, errcode.CollectArticleFail)
	}
	if !result {
		l.Errorw("用户重复收藏文章",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "你已经收藏过了！",
			errcode.InvalidParam, errcode.ArticleAlreadyCollected)
	}

	// 将操作推入消息队列
	go func() {
		defer logging.Recover(context.Background(), "comment.collect-event", "enqueue")
		if err := l.svcCtx.CommentCache.PushSyncEvent(context.Background(), model.SyncEvent{
			ArticleID: articleID,
			UserID:    userID,
			Action:    "collect",
		}); err != nil {
			l.Errorw("缓存操作失败：写入收藏同步事件失败",
				logx.Field("user-info", userID),
				logx.Field("article-id", articleID),
				logx.Field("error", err),
			)
			return
		}
		l.Debugw("收藏同步事件入队成功",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
			logx.Field("action", "collect"),
		)
	}()

	l.Infow("用户收藏文章成功",
		logx.Field("user-info", userID),
		logx.Field("article-id", articleID),
	)
	return l.svcCtx.CommentResponse.SuccessResponse(resp, "收藏成功！")
}

func (l *CollectArticleLogic) unCollectHandler(resp *commentrpc.Response, articleID int64, userID string) (*commentrpc.Response, error) {
	result, _, err := l.svcCtx.CommentCache.Uncollect(l.ctx, articleID, userID)
	if err != nil {
		l.Errorw("缓存操作失败：取消收藏文章失败",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "系统繁忙，取消收藏失败！",
			errcode.InternalError, errcode.UncollectArticleFail)
	}
	if !result {
		l.Errorw("用户还未收藏文章",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
		)
		return l.svcCtx.CommentResponse.FailResponse(resp, "你还未收藏！",
			errcode.InvalidParam, errcode.ArticleNotCollected)
	}

	// 将操作推入消息队列
	go func() {
		defer logging.Recover(context.Background(), "comment.collect-event", "enqueue")
		if err := l.svcCtx.CommentCache.PushSyncEvent(context.Background(), model.SyncEvent{
			ArticleID: articleID,
			UserID:    userID,
			Action:    "uncollect",
		}); err != nil {
			l.Errorw("缓存操作失败：写入取消收藏同步事件失败",
				logx.Field("user-info", userID),
				logx.Field("article-id", articleID),
				logx.Field("error", err),
			)
			return
		}
		l.Debugw("收藏同步事件入队成功",
			logx.Field("user-info", userID),
			logx.Field("article-id", articleID),
			logx.Field("action", "uncollect"),
		)
	}()

	l.Infow("用户取消收藏文章成功",
		logx.Field("user-info", userID),
		logx.Field("article-id", articleID),
	)
	return l.svcCtx.CommentResponse.SuccessResponse(resp, "取消收藏成功！")
}
