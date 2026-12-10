package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

type unsubscribeNoviterraClient interface {
	UnsubscribeNoviterra(
		context.Context,
		*siterpc.SubscriptionRequest,
		...grpc.CallOption,
	) (*siterpc.SubscriptionResponse, error)
}

type UnsubscribeNoviterraLogic struct {
	logx.Logger
	ctx     context.Context
	client  unsubscribeNoviterraClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewUnsubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(
	req *types.SubscribeNoviterraRequest,
) (*types.SubscriptionResponse, error) {
	out := &types.SubscriptionResponse{}
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("邮箱格式无效", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out, nil
	}
	rep, err := l.client.UnsubscribeNoviterra(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.SubscriptionRequest{Email: req.Email},
	)
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.SiteSubscriptionFail)
	out.Subscribed = rep.GetSubscribed()
	out.Changed = rep.GetChanged()
	out.PrivacyNotice = rep.GetPrivacyNotice()
	return out, nil
}
