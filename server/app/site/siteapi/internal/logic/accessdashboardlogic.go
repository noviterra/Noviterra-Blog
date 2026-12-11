// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/siteservice"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	accessDashboardCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	accessDashboardServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	accessDashboardSiteModel interface {
		AccessDashboard(ctx context.Context, in *siteservice.AccessDashboardRequest,
			opts ...grpc.CallOption) (*siteservice.Response, error)
	}
	AccessDashboardLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 accessDashboardCtxData
		serviceTokenInterceptor accessDashboardServiceTokenInterceptor
		siteModel               accessDashboardSiteModel
	}
)

// 访问后台界面
func NewAccessDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AccessDashboardLogic {
	return &AccessDashboardLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		siteModel:               svcCtx.SiteModel,
	}
}

func (l *AccessDashboardLogic) AccessDashboard() (resp *types.Response, err error) {
	resp = new(types.Response)
	// 上下文中获取用户ID
	applicantID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if applicantID == "" {
		l.Errorw("访问后台：上下文中用户ID为空，身份校验失败")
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
	if rep.GetStatus() == 0 {
		l.Errorw("访问后台：RPC 响应不完整",
			logx.Field("rpc", "AccessDashboard"),
			logx.Field("applicant-id", applicantID),
		)
		return failResponse(resp, "站点服务暂不可用", errcode.InternalError, errcode.Failed)
	}
	if rep.GetCode() != errcode.Success {
		l.Errorw("访问后台：RPC 返回业务失败",
			logx.Field("rpc", "AccessDashboard"),
			logx.Field("applicant-id", applicantID),
			logx.Field("code", rep.GetCode()),
			logx.Field("status", rep.GetStatus()),
		)
		return failResponse(resp, rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
	}

	l.Infow("进入后台成功",
		logx.Field("applicant-id", applicantID),
	)
	return successResponse(resp, "成功进入后台！")
}
