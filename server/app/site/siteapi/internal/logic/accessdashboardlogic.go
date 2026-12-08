// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/site/siterpc/siteservice"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	AccessDashboardCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	AccessDashboardServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	AccessDashboardSiteModel interface {
		AccessDashboard(ctx context.Context, in *siteservice.AccessDashboardRequest,
			opt ...grpc.CallOption) (*siteservice.Response, error)
	}
	AccessDashboardLogic struct {
		logx.Logger
		ctx                     context.Context
		svcCtx                  *svc.ServiceContext
		ctxdata                 AccessDashboardCtxdata
		serviceTokenInterceptor AccessDashboardServiceTokenInterceptor
		siteModel               AccessDashboardSiteModel
	}
)

// 访问后台界面
func NewAccessDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AccessDashboardLogic {
	return &AccessDashboardLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		svcCtx:                  svcCtx,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		siteModel:               svcCtx.SiteModel,
	}
}

func (l *AccessDashboardLogic) AccessDashboard() (resp *types.Response, err error) {
	resp = new(types.Response)

	// 上下文中获用户ID
	applicantID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if applicantID == "" {
		l.Errorw("访问后台：上下文中用户ID未空，身份校验失败")
		return failResponse(resp, "请先登录账号！", errcode.InvalidParam, errcode.Failed)
	}

	// 服务凭证与用户信息注入到metadata消息中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", applicantID,
	)

	rep, err := l.siteModel.AccessDashboard(ctx, &siteservice.AccessDashboardRequest{})
	if err != nil {
		l.Errorw("访问后台：RPC 调用失败",
			logx.Field("rpc", "AccessDashboard"),
			logx.Field("applicant-id", applicantID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("访问后台：RPC 返回业务失败",
			logx.Field("rpc", "AccessDashboard"),
			logx.Field("applicant-id", applicantID),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, int(rep.Status), int(rep.Code))
	}

	l.Info("进入后台成功",
		logx.Field("applicant-id", applicantID),
	)

	return successResponse(resp, "成功进入后台！")
}
