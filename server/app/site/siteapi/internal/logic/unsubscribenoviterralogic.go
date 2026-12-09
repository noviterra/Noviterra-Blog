package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
)

type UnsubscribeNoviterraLogic struct{ siteOperations }

func NewUnsubscribeNoviterraLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(req *types.SubscribeNoviterraRequest) (*types.SubscriptionResponse, error) {
	return l.setSubscription(req, false), nil
}
