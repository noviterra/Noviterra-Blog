package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type approveFeedbackRepository interface {
	ApproveFeedback(ctx context.Context, id int64) (bool, error)
}

type ApproveFeedbackLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity siteRoleProvider
	repo     approveFeedbackRepository
}

func NewApproveFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFeedbackLogic {
	return &ApproveFeedbackLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *ApproveFeedbackLogic) ApproveFeedback(
	in *siterpc.FeedbackIDRequest,
) (*siterpc.Response, error) {
	if denied := requireSiteModerator(
		l.Logger,
		l.ctx,
		l.ctxdata,
		l.identity,
		errcode.SiteFeedbackModerationFail,
	); denied != nil {
		return denied, nil
	}
	if in.GetID() <= 0 {
		return siteFailure("评价 ID 无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid), nil
	}
	changed, err := l.repo.ApproveFeedback(l.ctx, in.GetID())
	if err != nil {
		l.Errorw("评价审核操作失败", logx.Field("feedback-id", in.GetID()), logx.Field("error", err))
		return siteFailure(
			"评价操作失败",
			errcode.InternalError,
			errcode.SiteFeedbackModerationFail,
		), nil
	}
	if !changed {
		return siteFailure("未找到可操作的评价", errcode.NotFound, errcode.SiteFeedbackNotFound), nil
	}
	return siteSuccess(l.Logger, "评价已通过审核"), nil
}
