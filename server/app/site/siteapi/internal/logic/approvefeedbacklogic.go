package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type ApproveFeedbackLogic struct{ siteOperations }

func NewApproveFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFeedbackLogic {
	return &ApproveFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *ApproveFeedbackLogic) ApproveFeedback(req *types.FeedbackIDRequest) (*types.Response, error) {
	return l.moderate(req, true), nil
}
