package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type CreateFeedbackLogic struct{ siteOperations }

func NewCreateFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFeedbackLogic {
	return &CreateFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *CreateFeedbackLogic) CreateFeedback(req *types.CreateFeedbackRequest) (*types.CreateFeedbackResponse, error) {
	return l.createFeedback(req), nil
}
