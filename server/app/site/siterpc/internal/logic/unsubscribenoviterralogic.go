package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type unsubscribeNoviterraIdentity interface {
	GetUserEmailByID(ctx context.Context, id string) (string, error)
}

type unsubscribeNoviterraRepository interface {
	SetSubscription(ctx context.Context, email string, subscribed bool) (bool, error)
}

type UnsubscribeNoviterraLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity unsubscribeNoviterraIdentity
	repo     unsubscribeNoviterraRepository
}

func NewUnsubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(
	in *siterpc.SubscriptionRequest,
) (*siterpc.SubscriptionResponse, error) {
	out := &siterpc.SubscriptionResponse{PrivacyNotice: subscriptionPrivacyNotice}
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		out.Resp = siteFailure("请先登录账号", errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
		return out, nil
	}
	email, err := l.identity.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("读取绑定邮箱失败", logx.Field("user-id", userID))
		out.Resp = siteFailure("退订操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out, nil
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		out.Resp = siteFailure("请使用账号已验证的邮箱", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out, nil
	}
	changed, err := l.repo.SetSubscription(l.ctx, email, false)
	if err != nil {
		l.Errorw("删除订阅状态失败", logx.Field("user-id", userID), logx.Field("error", err))
		out.Resp = siteFailure("退订操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out, nil
	}
	out.Subscribed = false
	out.Changed = changed
	if changed {
		out.Resp = siteSuccess(l.Logger, "退订成功")
	} else {
		out.Resp = siteSuccess(l.Logger, "当前未订阅，无需退订")
	}
	return out, nil
}
