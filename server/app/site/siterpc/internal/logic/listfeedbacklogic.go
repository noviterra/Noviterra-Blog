package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type ListFeedbackLogic struct{ siteOperations }

func NewListFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFeedbackLogic {
	return &ListFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *ListFeedbackLogic) ListFeedback(in *siterpc.ListFeedbackRequest) (*siterpc.ListFeedbackResponse, error) {
	return l.listFeedback(in), nil
}
