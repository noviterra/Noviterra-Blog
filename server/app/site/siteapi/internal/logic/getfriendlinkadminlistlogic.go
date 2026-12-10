// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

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

type getFriendLinkAdminListClient interface {
	GetFriendLinkAdminList(
		context.Context,
		*siterpc.GetFriendLinkListRequest,
		...grpc.CallOption,
	) (*siterpc.FriendLinkAdminListResponse, error)
}

type GetFriendLinkAdminListLogic struct {
	logx.Logger
	ctx     context.Context
	client  getFriendLinkAdminListClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewGetFriendLinkAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkAdminListLogic {
	return &GetFriendLinkAdminListLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetFriendLinkAdminListLogic) GetFriendLinkAdminList() (resp *types.FriendLinkAdminListResponse, err error) {
	out := &types.FriendLinkAdminListResponse{
		FriendLinks: make([]types.FriendLinkAdmin, 0),
	}
	rep, err := l.client.GetFriendLinkAdminList(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.GetFriendLinkListRequest{},
	)
	if err != nil {
		l.Errorw("后台读取友链列表：RPC 调用失败",
			logx.Field("rpc", "GetFriendLinkAdminList"),
			logx.Field("error", err),
		)
	}
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.GetSiteFriendLinkListFail)
	if out.Resp.Code != errcode.Success {
		return out, nil
	}
	out.FriendLinks = make([]types.FriendLinkAdmin, 0, len(rep.GetFriendLinks()))
	for _, row := range rep.GetFriendLinks() {
		out.FriendLinks = append(out.FriendLinks, friendLinkAdminDTO(row))
	}
	return out, nil
}
