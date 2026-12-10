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

type approveFeedbackClient interface {
	ApproveFeedback(
		context.Context,
		*siterpc.FeedbackIDRequest,
		...grpc.CallOption,
	) (*siterpc.Response, error)
}

type ApproveFeedbackLogic struct {
	logx.Logger
	ctx     context.Context
	client  approveFeedbackClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewApproveFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFeedbackLogic {
	return &ApproveFeedbackLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ApproveFeedbackLogic) ApproveFeedback(
	req *types.FeedbackIDRequest,
) (*types.Response, error) {
	out := &types.Response{}
	if Validate.Struct(req) != nil {
		*out = siteFailure("评价 ID 无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out, nil
	}
	rep, err := l.client.ApproveFeedback(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.FeedbackIDRequest{ID: req.ID},
	)
	*out = mapSiteResponse(l.Logger, rep, err, errcode.SiteFeedbackModerationFail)
	return out, nil
}
