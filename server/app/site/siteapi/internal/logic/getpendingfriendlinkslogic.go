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

type getPendingFriendLinksClient interface {
	GetPendingFriendLinks(
		context.Context,
		*siterpc.GetFriendLinkListRequest,
		...grpc.CallOption,
	) (*siterpc.FriendLinkAdminListResponse, error)
}

type GetPendingFriendLinksLogic struct {
	logx.Logger
	ctx     context.Context
	client  getPendingFriendLinksClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewGetPendingFriendLinksLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPendingFriendLinksLogic {
	return &GetPendingFriendLinksLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetPendingFriendLinksLogic) GetPendingFriendLinks() (
	*types.FriendLinkAdminListResponse,
	error,
) {
	out := &types.FriendLinkAdminListResponse{
		FriendLinks: make([]types.FriendLinkAdmin, 0),
	}
	rep, err := l.client.GetPendingFriendLinks(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.GetFriendLinkListRequest{},
	)
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.GetSiteFriendLinkListFail)
	if out.Resp.Code != errcode.Success {
		return out, nil
	}
	for _, row := range rep.GetFriendLinks() {
		out.FriendLinks = append(out.FriendLinks, friendLinkAdminDTO(row))
	}
	return out, nil
}
