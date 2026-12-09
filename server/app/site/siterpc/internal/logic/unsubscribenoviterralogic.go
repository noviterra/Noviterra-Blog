package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
)

type UnsubscribeNoviterraLogic struct{ siteOperations }

func NewUnsubscribeNoviterraLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{newSiteOperations(ctx, svcCtx)}
}

func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(in *siterpc.SubscriptionRequest) (*siterpc.SubscriptionResponse, error) {
	return l.setSubscription(in, false), nil
}
