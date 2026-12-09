package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type ListFeedbackLogic struct{ siteOperations }

func NewListFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFeedbackLogic {
	return &ListFeedbackLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *ListFeedbackLogic) ListFeedback(req *types.ListFeedbackRequest) (*types.ListFeedbackResponse, error) {
	return l.listFeedback(req, false), nil
}
