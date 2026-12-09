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
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type GetFriendLinkListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取已审核友链
func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFriendLinkListLogic) GetFriendLinkList() (resp *types.GetFriendLinkResponse, err error) {
	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
	)
	rep, err := l.svcCtx.SiteModel.GetFriendLinkList(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp().GetStatus() == 0 {
		l.Errorw("读取友链列表：RPC 调用失败或响应不完整",
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return &types.GetFriendLinkResponse{
			Resp: types.Response{
				Status:  errcode.InternalError,
				Code:    errcode.GetSiteFriendLinkListFail,
				Message: "友链列表查询失败",
			},
		}, nil
	}
	out := &types.GetFriendLinkResponse{FriendLinks: make([]types.FriendLink, 0)}
	if rep.Resp.Code != errcode.Success {
		out.Resp = types.Response{
			Status:  int(rep.Resp.Status),
			Code:    int(rep.Resp.Code),
			Message: rep.Resp.Message,
		}
		return out, nil
	}
	for _, link := range rep.FriendLinks {
		out.FriendLinks = append(out.FriendLinks, types.FriendLink{
			Link:            link.Link,
			LinkName:        link.LinkName,
			LinkLogo:        link.LinkLogo,
			SelfInformation: link.SelfInformation,
			Status:          int(link.Status),
		})
	}
	out.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "友链列表获取成功",
	}
	return out, nil
}
