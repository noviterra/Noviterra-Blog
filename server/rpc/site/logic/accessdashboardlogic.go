package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type AccessDashboardLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAccessDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AccessDashboardLogic {
	return &AccessDashboardLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 访问后台界面
func (l *AccessDashboardLogic) AccessDashboard(in *siterpc.AccessDashboardRequest) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 用户身份校验
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("site/accessDashboard：上下文获取用户ID为空！")
		return l.svcCtx.SiteResponse.FailResponse(resp, "用户信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}

	applicantRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Error("site/accessDashboard：数据库操作获取用户身份失败",
			zap.Any("applicant-id", id),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailResponse(resp, "用户信息校验失败！", errcode.InternalError, errcode.Failed)
	}

	if applicantRole < 1 { // 1 2 通过
		return l.svcCtx.SiteResponse.FailResponse(resp, "权限不足，无法访问后台！", errcode.Forbidden, errcode.Failed)
	}

	return l.svcCtx.SiteResponse.SuccessResponse(resp, "进入后台成功！")
}
