package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type CreateFeedbackLogic struct{ siteOperations }

func NewCreateFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFeedbackLogic {
	return &CreateFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *CreateFeedbackLogic) CreateFeedback(in *siterpc.CreateFeedbackRequest) (*siterpc.CreateFeedbackResponse, error) {
	return l.createFeedback(in), nil
}
