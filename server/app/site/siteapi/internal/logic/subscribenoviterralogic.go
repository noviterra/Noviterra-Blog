package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type SubscribeNoviterraLogic struct{ siteOperations }

func NewSubscribeNoviterraLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *SubscribeNoviterraLogic) SubscribeNoviterra(req *types.SubscribeNoviterraRequest) (*types.SubscriptionResponse, error) {
	return l.setSubscription(req, true), nil
}
