package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type ApproveFeedbackLogic struct{ siteOperations }

func NewApproveFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFeedbackLogic {
	return &ApproveFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *ApproveFeedbackLogic) ApproveFeedback(in *siterpc.FeedbackIDRequest) (*siterpc.Response, error) {
	return l.moderate(in.GetID(), true), nil
}
