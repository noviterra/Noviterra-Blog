package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	accessDashboardIndentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	accessDashboardCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	accessDashboardResponse interface {
		SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
		FailResponse(resp *siterpc.Response, msg string, status int32, code int64) (*siterpc.Response, error)
		FailResponseWithErr(resp *siterpc.Response, err error) (*siterpc.Response, error)
	}
	AccessDashboardLogic struct {
		logx.Logger
		ctx                context.Context
		svcCtx             *svc.ServiceContext
		ctxdata            accessDashboardCtxdata
		identityRepository accessDashboardIndentityRepository
		siteResponse       accessDashboardResponse
	}
)

func NewAccessDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AccessDashboardLogic {
	return &AccessDashboardLogic{
		ctx:                ctx,
		svcCtx:             svcCtx,
		Logger:             logx.WithContext(ctx),
		ctxdata:            svcCtx.CtxData,
		identityRepository: svcCtx.IdentityRepository,
		siteResponse:       svcCtx.SiteResponse,
	}
}

// 访问后台界面
func (l *AccessDashboardLogic) AccessDashboard(in *siterpc.AccessDashboardRequest) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 用户身份校验
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("site/accessDashboard：上下文获取用户ID为空！")
		return l.siteResponse.FailResponse(resp, "用户信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}

	applicantRole, err := l.identityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Error("site/accessDashboard：数据库操作获取用户身份失败",
			logx.Field("applicant-id", id),
			logx.Field("error", err),
		)
		return l.siteResponse.FailResponse(resp, "用户信息校验失败！", errcode.InternalError, errcode.Failed)
	}

	if applicantRole < 1 { // 1 2 通过
		return l.siteResponse.FailResponse(resp, "权限不足，无法访问后台！", errcode.Forbidden, errcode.Failed)
	}

	return l.siteResponse.SuccessResponse(resp, "进入后台成功！")
}
