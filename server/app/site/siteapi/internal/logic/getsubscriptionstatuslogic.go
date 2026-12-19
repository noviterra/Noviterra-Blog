// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	getSubscriptionStatusSiteModel interface {
		GetSubscriptionStatus(ctx context.Context,
			in *siterpc.GetSubscriptionStatusRequest,
			opts ...grpc.CallOption) (*siterpc.GetSubscriptionStatusResponse, error)
	}
	getSubscriptionStatusCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getSubscriptionStatusServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	GetSubscriptionStatusLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               getSubscriptionStatusSiteModel
		ctxdata                 getSubscriptionStatusCtxData
		serviceTokenInterceptor getSubscriptionStatusServiceTokenInterceptor
	}
)

func NewGetSubscriptionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSubscriptionStatusLogic {
	return &GetSubscriptionStatusLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetSubscriptionStatusLogic) GetSubscriptionStatus() (resp *types.GetSubscriptionStatusResponse, err error) {
	resp = new(types.GetSubscriptionStatusResponse)
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("查询站点订阅状态：身份校验失败")
		return l.failSubscriptionStatusResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)
	rep, err := l.siteModel.GetSubscriptionStatus(ctx, &siterpc.GetSubscriptionStatusRequest{})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("查询站点订阅状态：RPC 调用失败或响应不完整",
			logx.Field("rpc", "GetSubscriptionStatus"),
			logx.Field("user-id", userID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failSubscriptionStatusResponse(resp, "站点服务暂不可用",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("查询站点订阅状态：RPC 返回业务失败",
			logx.Field("rpc", "GetSubscriptionStatus"),
			logx.Field("user-id", userID),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failSubscriptionStatusResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	resp.Email = rep.GetEmail()
	resp.Subscribed = rep.GetSubscribed()
	resp.PrivacyNotice = rep.GetPrivacyNotice()
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: rep.GetResp().GetMessage(),
	}
	l.Infow("查询站点订阅状态成功",
		logx.Field("user-id", userID),
		logx.Field("subscribed", resp.Subscribed),
	)
	return resp, nil
}

func (l *GetSubscriptionStatusLogic) failSubscriptionStatusResponse(
	resp *types.GetSubscriptionStatusResponse,
	msg string,
	status int,
	code int,
) (*types.GetSubscriptionStatusResponse, error) {
	if resp == nil {
		resp = new(types.GetSubscriptionStatusResponse)
	}
	resp.Email = ""
	resp.Subscribed = false
	resp.PrivacyNotice = ""
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp, nil
}
