package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type deleteCommentRepository interface {
	DeleteComment(
		ctx context.Context,
		commentID int64,
	) (address, rootID int64, changed bool, err error)
}

type deleteCommentCache interface {
	DelTopComment(ctx context.Context, address int64) error
	DelTreeComment(ctx context.Context, rootID int64) error
}

type DeleteCommentLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  commentContextProvider
	identity commentRoleProvider
	repo     deleteCommentRepository
	cache    deleteCommentCache
}

func NewDeleteCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCommentLogic {
	return &DeleteCommentLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.UserRepository,
		repo:     svcCtx.CommentRepository,
		cache:    svcCtx.CommentCache,
	}
}

// 后台删除评论及其回复树
func (l *DeleteCommentLogic) DeleteComment(in *commentrpc.DeleteCommentRequest) (*commentrpc.Response, error) {
	if denied := requireCommentModerator(
		l.Logger,
		l.ctx,
		l.ctxdata,
		l.identity,
		errcode.DeleteCommentFail,
	); denied != nil {
		return denied, nil
	}
	if in.GetCommentID() <= 0 {
		return commentFailure(
			"评论 ID 无效",
			errcode.InvalidParam,
			errcode.DeleteCommentFail,
		), nil
	}
	address, rootID, changed, err := l.repo.DeleteComment(l.ctx, in.GetCommentID())
	if err != nil {
		l.Errorw("后台删除评论失败",
			logx.Field("comment-id", in.GetCommentID()),
			logx.Field("error", err),
		)
		return commentFailure(
			"评论删除失败",
			errcode.InternalError,
			errcode.DeleteCommentFail,
		), nil
	}
	if !changed {
		return commentFailure(
			"评论不存在或已删除",
			errcode.NotFound,
			errcode.CommentNotFound,
		), nil
	}
	if err := l.cache.DelTopComment(l.ctx, address); err != nil {
		l.Errorw("删除评论后清理顶层评论缓存失败",
			logx.Field("comment-id", in.GetCommentID()),
			logx.Field("address", address),
			logx.Field("error", err),
		)
	}
	if err := l.cache.DelTreeComment(l.ctx, rootID); err != nil {
		l.Errorw("删除评论后清理评论树缓存失败",
			logx.Field("comment-id", in.GetCommentID()),
			logx.Field("root-id", rootID),
			logx.Field("error", err),
		)
	}
	l.Infow("后台删除评论成功",
		logx.Field("comment-id", in.GetCommentID()),
		logx.Field("address", address),
		logx.Field("root-id", rootID),
	)
	return commentSuccess(l.Logger, "评论已删除"), nil
}
