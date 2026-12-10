package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type getFriendLinkAdminListRepository interface {
	ListFriendLinksAdmin(ctx context.Context) ([]model.FriendLink, error)
}

type GetFriendLinkAdminListLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity siteRoleProvider
	repo     getFriendLinkAdminListRepository
}

func NewGetFriendLinkAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkAdminListLogic {
	return &GetFriendLinkAdminListLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

// 后台读取全部未取消友链
func (l *GetFriendLinkAdminListLogic) GetFriendLinkAdminList(in *siterpc.GetFriendLinkListRequest) (*siterpc.FriendLinkAdminListResponse, error) {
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
	rows, err := l.repo.ListFriendLinksAdmin(l.ctx)
	if err != nil {
		l.Errorw("后台读取友链列表失败", logx.Field("error", err))
		out.Resp = siteFailure(
			"友链列表加载失败",
			errcode.InternalError,
			errcode.GetSiteFriendLinkListFail,
		)
		return out, nil
	}
	out.FriendLinks = make([]*siterpc.FriendLinkAdmin, 0, len(rows))
	for _, row := range rows {
		out.FriendLinks = append(out.FriendLinks, friendLinkAdminDTO(row))
	}
	out.Resp = siteSuccess(l.Logger, "友链列表加载成功")
	return out, nil
}
