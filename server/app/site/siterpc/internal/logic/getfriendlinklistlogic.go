package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getFriendLinkListRepository interface {
		GetApprovedFriendLinks(ctx context.Context) ([]model.FriendLink, error)
	}
	getFriendLinkListResponse interface {
		SuccessGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
			msg string, links []model.FriendLink) (*siterpc.GetFriendLinkListResponse, error)
		FailGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
			msg string, status int32, code int64) (*siterpc.GetFriendLinkListResponse, error)
	}
	GetFriendLinkListLogic struct {
		logx.Logger
		ctx            context.Context
		siteRepository getFriendLinkListRepository
		siteResponse   getFriendLinkListResponse
	}
)

func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		Logger:         logx.WithContext(ctx),
		ctx:            ctx,
		siteRepository: svcCtx.SiteRepository,
		siteResponse:   svcCtx.SiteResponse,
	}
}

// 获取已审核通过的友链列表
func (l *GetFriendLinkListLogic) GetFriendLinkList(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.GetFriendLinkListResponse, error) {
	out := new(siterpc.GetFriendLinkListResponse)
	links, err := l.siteRepository.GetApprovedFriendLinks(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：查询已审核友链失败",
			logx.Field("error", err),
		)
		return l.siteResponse.FailGetFriendLinkListResponse(out, "友链列表查询失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Infow("友链列表查询成功",
		logx.Field("link-count", len(links)),
	)
	return l.siteResponse.SuccessGetFriendLinkListResponse(out, "友链列表获取成功", links)
}
