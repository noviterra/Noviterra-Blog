package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type articleInteractionCommentCache interface {
	IsLiked(ctx context.Context, articleID int64, userID string) (bool, error)
	IsCollect(ctx context.Context, articleID int64, userID string) (bool, error)
	GetLikeCount(ctx context.Context, articleID int64) (int64, error)
	GetCollectCount(ctx context.Context, articleID int64) (int64, error)
}

type GetArticleInteractionLogic struct {
	ctx          context.Context
	ctxdata      interface{ GetUserIDFromContext(context.Context) string }
	commentCache articleInteractionCommentCache
	logx.Logger
}

func NewGetArticleInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleInteractionLogic {
	return &GetArticleInteractionLogic{
		ctx:          ctx,
		ctxdata:      svcCtx.CtxData,
		commentCache: svcCtx.CommentCache,
		Logger:       logx.WithContext(ctx),
	}
}

func (l *GetArticleInteractionLogic) GetArticleInteraction(
	in *commentrpc.GetArticleInteractionRequest,
) (*commentrpc.GetArticleInteractionResponse, error) {
	resp := &commentrpc.GetArticleInteractionResponse{Resp: &commentrpc.Response{}}
	if in == nil || in.ArticleID <= 0 {
		resp.Resp.Status = errcode.InvalidParam
		resp.Resp.Code = errcode.GetArticleInteractionFail
		resp.Resp.Message = "文章或用户信息无效"
		return resp, nil
	}

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	resp.LoggedIn = userID != ""
	if resp.LoggedIn {
		liked, err := l.commentCache.IsLiked(l.ctx, in.ArticleID, userID)
		if err != nil {
			return l.fail(resp, in.ArticleID, "读取点赞状态失败", err)
		}
		collected, err := l.commentCache.IsCollect(l.ctx, in.ArticleID, userID)
		if err != nil {
			return l.fail(resp, in.ArticleID, "读取收藏状态失败", err)
		}
		resp.Liked, resp.Collected = liked, collected
	}
	likeCount, err := l.commentCache.GetLikeCount(l.ctx, in.ArticleID)
	if err != nil {
		return l.fail(resp, in.ArticleID, "读取点赞数失败", err)
	}
	collectCount, err := l.commentCache.GetCollectCount(l.ctx, in.ArticleID)
	if err != nil {
		return l.fail(resp, in.ArticleID, "读取收藏数失败", err)
	}

	resp.LikeCount, resp.CollectCount = likeCount, collectCount
	resp.Resp.Status = errcode.RequestSuccess
	resp.Resp.Code = errcode.Success
	resp.Resp.Message = "文章互动状态获取成功"
	return resp, nil
}

func (l *GetArticleInteractionLogic) fail(
	resp *commentrpc.GetArticleInteractionResponse,
	articleID int64,
	message string,
	err error,
) (*commentrpc.GetArticleInteractionResponse, error) {
	l.Errorw(message, logx.Field("article-id", articleID), logx.Field("error", err))
	resp.Resp.Status = errcode.InternalError
	resp.Resp.Code = errcode.GetArticleInteractionFail
	resp.Resp.Message = message
	return resp, nil
}
