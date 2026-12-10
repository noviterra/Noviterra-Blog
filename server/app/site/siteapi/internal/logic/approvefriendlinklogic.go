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

type approveFriendLinkClient interface {
	ApproveFriendLink(
		context.Context,
		*siterpc.FriendLinkIDRequest,
		...grpc.CallOption,
	) (*siterpc.Response, error)
}

type ApproveFriendLinkLogic struct {
	logx.Logger
	ctx     context.Context
	client  approveFriendLinkClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewApproveFriendLinkLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *ApproveFriendLinkLogic {
	return &ApproveFriendLinkLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ApproveFriendLinkLogic) ApproveFriendLink(
	req *types.FriendLinkIDRequest,
) (*types.Response, error) {
	out := &types.Response{}
	if Validate.Struct(req) != nil {
		*out = siteFailure("友链 ID 无效", errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
		return out, nil
	}
	rep, err := l.client.ApproveFriendLink(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.FriendLinkIDRequest{ID: req.ID},
	)
	*out = mapSiteResponse(l.Logger, rep, err, errcode.SiteFriendLinkModerationFail)
	return out, nil
}
