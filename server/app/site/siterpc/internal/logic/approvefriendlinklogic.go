package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type approveFriendLinkRepository interface {
	ApproveFriendLink(ctx context.Context, id int64) (bool, error)
}

type ApproveFriendLinkLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity siteRoleProvider
	repo     approveFriendLinkRepository
}

func NewApproveFriendLinkLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *ApproveFriendLinkLogic {
	return &ApproveFriendLinkLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *ApproveFriendLinkLogic) ApproveFriendLink(
	in *siterpc.FriendLinkIDRequest,
) (*siterpc.Response, error) {
	if denied := requireSiteModerator(
		l.Logger,
		l.ctx,
		l.ctxdata,
		l.identity,
		errcode.SiteFriendLinkModerationFail,
	); denied != nil {
		return denied, nil
	}
	if in.GetID() <= 0 {
		return siteFailure("友链 ID 无效", errcode.InvalidParam, errcode.SiteFriendLinkInvalid), nil
	}
	changed, err := l.repo.ApproveFriendLink(l.ctx, in.GetID())
	if err != nil {
		l.Errorw("友链审核操作失败", logx.Field("friend-link-id", in.GetID()), logx.Field("error", err))
		return siteFailure(
			"友链审核操作失败",
			errcode.InternalError,
			errcode.SiteFriendLinkModerationFail,
		), nil
	}
	if !changed {
		return siteFailure("未找到可操作的友链", errcode.NotFound, errcode.SiteFriendLinkNotFound), nil
	}
	return siteSuccess(l.Logger, "友链已通过审核"), nil
}
