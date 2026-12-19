package logic

import (
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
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
	subscribeNoviterraSiteModel interface {
		SubscribeNoviterra(ctx context.Context, in *siterpc.SubscriptionRequest,
			opts ...grpc.CallOption) (*siterpc.SubscriptionResponse, error)
	}
	subscribeNoviterraCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	subscribeNoviterraServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	subscribeNoticeModel interface {
		SendSubscribeStatus(ctx context.Context, in *noticerpc.SendSubscribeRequest,
			opts ...grpc.CallOption) (*noticerpc.Response, error)
	}
	SubscribeNoviterraLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               subscribeNoviterraSiteModel
		ctxdata                 subscribeNoviterraCtxData
		serviceTokenInterceptor subscribeNoviterraServiceTokenInterceptor
		noticeModel             subscribeNoticeModel
	}
)

// 订阅站点通知
func NewSubscribeNoviterraLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		noticeModel:             svcCtx.NoticeModel,
	}
}

func (l *SubscribeNoviterraLogic) SubscribeNoviterra(req *types.SubscribeNoviterraRequest) (resp *types.SubscriptionResponse, err error) {
	resp = new(types.SubscriptionResponse)
	if validateErr := Validate.Struct(req); validateErr != nil {
		l.Debugw("订阅站点通知：参数校验失败",
			logx.Field("error", validateErr),
		)
		return l.failSubscriptionResponse(resp, "邮箱格式无效",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", l.ctxdata.GetUserIDFromContext(l.ctx),
	)

	rep, err := l.siteModel.SubscribeNoviterra(ctx, &siterpc.SubscriptionRequest{Email: req.Email})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("订阅站点通知：RPC 调用失败或响应不完整",
			logx.Field("rpc", "SubscribeNoviterra"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failSubscriptionResponse(resp, "站点服务暂不可用",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("订阅站点通知：RPC 返回业务失败",
			logx.Field("rpc", "SubscribeNoviterra"),
			logx.Field("code", rep.GetResp().GetCode()),
			logx.Field("status", rep.GetResp().GetStatus()),
		)
		return l.failSubscriptionResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.sendSubscribeStatus(ctx, req.Email, "Subscribe")

	l.Infow("订阅站点通知成功",
		logx.Field("changed", rep.GetChanged()),
	)
	return l.successSubscriptionResponse(resp, rep)
}

func (l *SubscribeNoviterraLogic) sendSubscribeStatus(
	ctx context.Context,
	email string,
	process string,
) {
	rep, err := l.noticeModel.SendSubscribeStatus(ctx, &noticerpc.SendSubscribeRequest{
		Email:   email,
		Process: process,
	})
	if err != nil {
		l.Errorw("订阅站点通知：发送订阅状态邮件 RPC 调用失败",
			logx.Field("rpc", "SendSubscribeStatus"),
			logx.Field("process", process),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return
	}
	if rep == nil || rep.GetCode() != errcode.Success {
		l.Errorw("订阅站点通知：发送订阅状态邮件业务失败",
			logx.Field("rpc", "SendSubscribeStatus"),
			logx.Field("process", process),
			logx.Field("status", rep.GetStatus()),
			logx.Field("code", rep.GetCode()),
		)
		return
	}
	l.Infow("订阅站点通知：订阅状态邮件发送成功",
		logx.Field("process", process),
	)
}

// failSubscriptionResponse 封装SubscriptionResponse失败响应
func (l *SubscribeNoviterraLogic) failSubscriptionResponse(resp *types.SubscriptionResponse,
	msg string, status, code int) (*types.SubscriptionResponse, error) {
	if resp == nil {
		resp = new(types.SubscriptionResponse)
	}

	resp.Subscribed = false
	resp.Changed = false
	resp.PrivacyNotice = ""
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

// successSubscriptionResponse 封装SubscriptionResponse成功响应 数据映射在此完成
func (l *SubscribeNoviterraLogic) successSubscriptionResponse(resp *types.SubscriptionResponse,
	rep *siterpc.SubscriptionResponse) (*types.SubscriptionResponse, error) {
	if resp == nil {
		resp = new(types.SubscriptionResponse)
	}

	resp.Subscribed = rep.GetSubscribed()
	resp.Changed = rep.GetChanged()
	resp.PrivacyNotice = rep.GetPrivacyNotice()
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: rep.GetResp().GetMessage(),
	}

	return resp, nil
}
