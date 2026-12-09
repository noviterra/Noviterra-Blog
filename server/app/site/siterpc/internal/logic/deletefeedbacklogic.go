package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type DeleteFeedbackLogic struct{ siteOperations }

func NewDeleteFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFeedbackLogic {
	return &DeleteFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *DeleteFeedbackLogic) DeleteFeedback(in *siterpc.FeedbackIDRequest) (*siterpc.Response, error) {
	return l.moderate(in.GetID(), false), nil
}
