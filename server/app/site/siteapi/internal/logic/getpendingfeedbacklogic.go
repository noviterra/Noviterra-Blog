package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type GetPendingFeedbackLogic struct{ siteOperations }

func NewGetPendingFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPendingFeedbackLogic {
	return &GetPendingFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *GetPendingFeedbackLogic) GetPendingFeedback(req *types.ListFeedbackRequest) (*types.ListFeedbackResponse, error) {
	return l.listFeedback(req, true), nil
}
