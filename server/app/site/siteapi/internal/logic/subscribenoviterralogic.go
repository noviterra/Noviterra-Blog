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

type subscribeNoviterraClient interface {
	SubscribeNoviterra(
		context.Context,
		*siterpc.SubscriptionRequest,
		...grpc.CallOption,
	) (*siterpc.SubscriptionResponse, error)
}

type SubscribeNoviterraLogic struct {
	logx.Logger
	ctx     context.Context
	client  subscribeNoviterraClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewSubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *SubscribeNoviterraLogic) SubscribeNoviterra(
	req *types.SubscribeNoviterraRequest,
) (*types.SubscriptionResponse, error) {
	out := &types.SubscriptionResponse{}
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("邮箱格式无效", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out, nil
	}
	rep, err := l.client.SubscribeNoviterra(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.SubscriptionRequest{Email: req.Email},
	)
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.SiteSubscriptionFail)
	out.Subscribed = rep.GetSubscribed()
	out.Changed = rep.GetChanged()
	out.PrivacyNotice = rep.GetPrivacyNotice()
	return out, nil
}
