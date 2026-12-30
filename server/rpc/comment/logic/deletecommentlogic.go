package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

type DeleteCommentLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCommentLogic {
	return &DeleteCommentLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 后台删除评论及其回复树
func (l *DeleteCommentLogic) DeleteComment(in *commentrpc.DeleteCommentRequest) (*commentrpc.Response, error) {
	if denied := requireCommentModerator(
		l.Logger,
		l.ctx,
		l.svcCtx,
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
	address, rootID, changed, err := l.svcCtx.CommentRepository.DeleteComment(l.ctx, in.GetCommentID())
	if err != nil {
		l.Error("后台删除评论失败",
			zap.Any("comment-id", in.GetCommentID()),
			zap.Any("error", err),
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
	if err := l.svcCtx.CommentCache.DelTopComment(l.ctx, address); err != nil {
		l.Error("删除评论后清理顶层评论缓存失败",
			zap.Any("comment-id", in.GetCommentID()),
			zap.Any("address", address),
			zap.Any("error", err),
		)
	}
	if err := l.svcCtx.CommentCache.DelTreeComment(l.ctx, rootID); err != nil {
		l.Error("删除评论后清理评论树缓存失败",
			zap.Any("comment-id", in.GetCommentID()),
			zap.Any("root-id", rootID),
			zap.Any("error", err),
		)
	}
	l.Info("后台删除评论成功",
		zap.Any("comment-id", in.GetCommentID()),
		zap.Any("address", address),
		zap.Any("root-id", rootID),
	)
	return commentSuccess(l.Logger, "评论已删除"), nil
}
