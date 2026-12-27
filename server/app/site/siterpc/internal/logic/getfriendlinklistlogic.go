package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendLinkListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		Logger: logx.WithContext(ctx),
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
		l.Errorw("数据库操作失败：查询已审核友链失败",
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailGetFriendLinkListResponse(out, "友链列表查询失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Infow("友链列表查询成功",
		logx.Field("link-count", len(links)),
	)
	return l.svcCtx.SiteResponse.SuccessGetFriendLinkListResponse(out, "友链列表获取成功", links)
}
