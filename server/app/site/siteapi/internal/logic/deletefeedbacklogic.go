package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type DeleteFeedbackLogic struct{ siteOperations }

func NewDeleteFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFeedbackLogic {
	return &DeleteFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *DeleteFeedbackLogic) DeleteFeedback(req *types.FeedbackIDRequest) (*types.Response, error) {
	return l.moderate(req, false), nil
}
