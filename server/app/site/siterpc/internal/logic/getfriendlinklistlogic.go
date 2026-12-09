package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendLinkListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取已审核通过的友链列表
func (l *GetFriendLinkListLogic) GetFriendLinkList(
	in *siterpc.GetFriendLinkListRequest,
) (*siterpc.GetFriendLinkListResponse, error) {
	links, err := l.svcCtx.SiteRepository.GetApprovedFriendLinks(l.ctx)
	if err != nil {
		l.Errorw("查询已审核友链失败", logx.Field("error", err))
		return &siterpc.GetFriendLinkListResponse{
			Resp: &siterpc.Response{
				Status:  errcode.InternalError,
				Code:    errcode.GetSiteFriendLinkListFail,
				Message: "友链列表查询失败",
			},
		}, nil
	}
	out := &siterpc.GetFriendLinkListResponse{FriendLinks: make([]*siterpc.FriendLink, 0, len(links))}
	for _, link := range links {
		out.FriendLinks = append(out.FriendLinks, &siterpc.FriendLink{
			Link:            link.Link,
			LinkName:        link.LinkName,
			SelfInformation: link.Information,
			LinkLogo:        link.LinkLogo,
			Status:          int32(link.Status),
		})
	}
	out.Resp = &siterpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "友链列表获取成功",
	}
	return out, nil
}
