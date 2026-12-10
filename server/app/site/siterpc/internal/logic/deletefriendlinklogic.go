package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type deleteFriendLinkRepository interface {
	DeleteFriendLink(ctx context.Context, id int64, operator string) (bool, error)
}

type DeleteFriendLinkLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity siteRoleProvider
	repo     deleteFriendLinkRepository
}

func NewDeleteFriendLinkLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *DeleteFriendLinkLogic {
	return &DeleteFriendLinkLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *DeleteFriendLinkLogic) DeleteFriendLink(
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
	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	changed, err := l.repo.DeleteFriendLink(l.ctx, in.GetID(), operator)
	if err != nil {
		l.Errorw("友链删除操作失败",
			logx.Field("friend-link-id", in.GetID()),
			logx.Field("moderator-id", operator),
			logx.Field("error", err),
		)
		return siteFailure(
			"友链审核操作失败",
			errcode.InternalError,
			errcode.SiteFriendLinkModerationFail,
		), nil
	}
	if !changed {
		return siteFailure("未找到可操作的友链", errcode.NotFound, errcode.SiteFriendLinkNotFound), nil
	}
	return siteSuccess(l.Logger, "友链已删除"), nil
}
