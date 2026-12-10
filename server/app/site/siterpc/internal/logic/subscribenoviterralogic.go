package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

const subscriptionPrivacyNotice = "仅保存账号已验证的邮箱和订阅时间，用于站点更新通知；不会公开邮箱，退订后删除订阅记录。"

type subscribeNoviterraIdentity interface {
	GetUserEmailByID(ctx context.Context, id string) (string, error)
}

type subscribeNoviterraRepository interface {
	SetSubscription(ctx context.Context, email string, subscribed bool) (bool, error)
}

type SubscribeNoviterraLogic struct {
	logx.Logger
	ctx      context.Context
	ctxdata  siteContextProvider
	identity subscribeNoviterraIdentity
	repo     subscribeNoviterraRepository
}

func NewSubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
		repo:     svcCtx.SiteRepository,
	}
}

func (l *SubscribeNoviterraLogic) SubscribeNoviterra(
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
		out.Resp = siteFailure("订阅操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out, nil
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		out.Resp = siteFailure("请使用账号已验证的邮箱", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out, nil
	}
	changed, err := l.repo.SetSubscription(l.ctx, email, true)
	if err != nil {
		l.Errorw("保存订阅状态失败", logx.Field("user-id", userID), logx.Field("error", err))
		out.Resp = siteFailure("订阅操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out, nil
	}
	out.Subscribed = true
	out.Changed = changed
	if changed {
		out.Resp = siteSuccess(l.Logger, "订阅成功")
	} else {
		out.Resp = siteSuccess(l.Logger, "已订阅，无需重复操作")
	}
	return out, nil
}
