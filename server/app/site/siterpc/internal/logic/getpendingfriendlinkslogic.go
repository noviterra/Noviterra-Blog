package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type getPendingFriendLinksRepository interface {
	ListPendingFriendLinks(ctx context.Context) ([]model.FriendLink, error)
}

type GetPendingFriendLinksLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity siteRoleProvider
	repo     getPendingFriendLinksRepository
}

func NewGetPendingFriendLinksLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPendingFriendLinksLogic {
	return &GetPendingFriendLinksLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *GetPendingFriendLinksLogic) GetPendingFriendLinks(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.FriendLinkAdminListResponse, error) {
	out := &siterpc.FriendLinkAdminListResponse{
		FriendLinks: make([]*siterpc.FriendLinkAdmin, 0),
	}
	if denied := requireSiteModerator(
		l.Logger,
		l.ctx,
		l.ctxdata,
		l.identity,
		errcode.SiteFriendLinkModerationFail,
	); denied != nil {
		out.Resp = denied
		return out, nil
	}
	rows, err := l.repo.ListPendingFriendLinks(l.ctx)
	if err != nil {
		l.Errorw("读取待审核友链失败", logx.Field("error", err))
		out.Resp = siteFailure(
			"待审核友链加载失败",
			errcode.InternalError,
			errcode.GetSiteFriendLinkListFail,
		)
		return out, nil
	}
	for _, row := range rows {
		out.FriendLinks = append(out.FriendLinks, friendLinkAdminDTO(row))
	}
	out.Resp = siteSuccess(l.Logger, "待审核友链加载成功")
	return out, nil
}
