package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type commentContextProvider interface {
	GetUserIDFromContext(ctx context.Context) string
}

type commentRoleProvider interface {
	GetUserRole(ctx context.Context, id string) (int, error)
}

func commentSuccess(logger logx.Logger, message string) *commentrpc.Response {
	logger.Debugw(message)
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
	logger logx.Logger,
	ctx context.Context,
	ctxdata commentContextProvider,
	identity commentRoleProvider,
	code int64,
) *commentrpc.Response {
	id := ctxdata.GetUserIDFromContext(ctx)
	if id == "" {
		return commentFailure("请先登录账号", errcode.Unauthorized, code)
	}
	role, err := identity.GetUserRole(ctx, id)
	if err != nil {
		logger.Errorw("查询评论管理员身份失败",
			logx.Field("user-id", id),
			logx.Field("error", err),
		)
		return commentFailure("身份校验失败", errcode.InternalError, code)
	}
	if role != model.RoleAdmin && role != model.RoleSuperAdmin {
		logger.Infow("拒绝访问评论管理功能",
			logx.Field("user-id", id),
			logx.Field("role", role),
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
