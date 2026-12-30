package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type GetFriendLinkListLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 获取已审核通过的友链列表
func (l *GetFriendLinkListLogic) GetFriendLinkList(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.GetFriendLinkListResponse, error) {
	out := new(siterpc.GetFriendLinkListResponse)
	links, err := l.svcCtx.SiteRepository.GetApprovedFriendLinks(l.ctx)
	if err != nil {
		l.Error("数据库操作失败：查询已审核友链失败",
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailGetFriendLinkListResponse(out, "友链列表查询失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Info("友链列表查询成功",
		zap.Any("link-count", len(links)),
	)
	return l.svcCtx.SiteResponse.SuccessGetFriendLinkListResponse(out, "友链列表获取成功", links)
}
