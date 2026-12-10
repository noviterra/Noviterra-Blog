package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type siteContextProvider interface {
	GetUserIDFromContext(ctx context.Context) string
}

type siteRoleProvider interface {
	GetUserRole(ctx context.Context, id string) (int, error)
}

func siteSuccess(logger logx.Logger, message string) *siterpc.Response {
	logger.Debugw(message)
	return &siterpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: message,
	}
}

func siteFailure(message string, status int32, code int64) *siterpc.Response {
	return &siterpc.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func requireSiteModerator(
	logger logx.Logger,
	ctx context.Context,
	ctxdata siteContextProvider,
	identity siteRoleProvider,
	code int64,
) *siterpc.Response {
	id := ctxdata.GetUserIDFromContext(ctx)
	if id == "" {
		return siteFailure("请先登录账号", errcode.Unauthorized, code)
	}
	role, err := identity.GetUserRole(ctx, id)
	if err != nil {
		logger.Errorw("查询审核人身份失败", logx.Field("error", err))
		return siteFailure("身份校验失败", errcode.InternalError, code)
	}
	if role != model.RoleAdmin && role != model.RoleSuperAdmin {
		logger.Infow("拒绝访问审核功能",
			logx.Field("user-id", id),
			logx.Field("role", role),
		)
		return siteFailure("仅管理员可执行审核操作", errcode.Forbidden, code)
	}
	return nil
}

func feedbackDTO(row model.SiteFeedback) *siterpc.Feedback {
	return &siterpc.Feedback{
		ID:        row.ID,
		ParentID:  row.ParentID,
		RootID:    row.RootID,
		Comment:   row.Comment,
		Status:    int32(row.Status),
		CreatedAt: row.CreatedAt.Unix(),
	}
}

func friendLinkAdminDTO(row model.FriendLink) *siterpc.FriendLinkAdmin {
	return &siterpc.FriendLinkAdmin{
		ID:              row.ID,
		Link:            row.Link,
		LinkName:        row.LinkName,
		LinkLogo:        row.LinkLogo,
		SelfInformation: row.Information,
		Applicant:       row.Applicant,
		Email:           row.Email,
		Status:          int32(row.Status),
		CreatedAt:       row.CreatedAt.Unix(),
	}
}
