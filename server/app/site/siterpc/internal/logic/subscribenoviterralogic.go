package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type SubscribeNoviterraLogic struct{ siteOperations }

func NewSubscribeNoviterraLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *SubscribeNoviterraLogic) SubscribeNoviterra(in *siterpc.SubscriptionRequest) (*siterpc.SubscriptionResponse, error) {
	return l.setSubscription(in, true), nil
}
