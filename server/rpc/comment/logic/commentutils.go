package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

func commentSuccess(logger *zap.Logger, message string) *commentrpc.Response {
	logger.Debug(message)
	return &commentrpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: message,
	}
}

func commentFailure(message string, status int32, code int64) *commentrpc.Response {
	return &commentrpc.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func requireCommentModerator(
	logger *zap.Logger,
	ctx context.Context,
	svcCtx *svc.ServiceContext,
	code int64,
) *commentrpc.Response {
	id := svcCtx.CtxData.GetUserIDFromContext(ctx)
	if id == "" {
		return commentFailure("请先登录账号", errcode.Unauthorized, code)
	}
	role, err := svcCtx.UserRepository.GetUserRole(ctx, id)
	if err != nil {
		logger.Error("查询评论管理员身份失败",
			zap.Any("user-id", id),
			zap.Any("error", err),
		)
		return commentFailure("身份校验失败", errcode.InternalError, code)
	}
	if role < model.RoleAdmin {
		logger.Info("拒绝访问评论管理功能",
			zap.Any("user-id", id),
			zap.Any("role", role),
		)
		return commentFailure("仅管理员可管理评论", errcode.Forbidden, code)
	}
	return nil
}

func commentAdminDTO(row model.ArticleComment) *commentrpc.CommentAdminInfo {
	return &commentrpc.CommentAdminInfo{
		CommentID: row.CommentID,
		Address:   row.Address,
		ParentID:  row.ParentID,
		RootID:    row.RootID,
		SpeakerID: row.SpeakerID,
		Content:   row.Content,
		Status:    row.Status,
		CreatedAt: row.CreatedAt.Unix(),
	}
}
