package logic

import (
	"context"
	"strings"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type UnsubscribeNoviterraLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUnsubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 退订站点更新通知 退订删除订阅记录 不返回邮箱
func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(
	in *siterpc.SubscriptionRequest,
) (*siterpc.SubscriptionResponse, error) {
	out := new(siterpc.SubscriptionResponse)
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Error("退订站点：上下文获取用户ID失败")
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	// 只允许操作账号已验证的邮箱
	email, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Error("数据库操作失败：读取绑定邮箱失败",
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		l.Error("退订站点：传入邮箱与账号绑定邮箱不一致",
			zap.Any("user-id", userID),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "请使用账号已验证的邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	changed, err := l.svcCtx.SiteRepository.SetSubscription(l.ctx, email, false)
	if err != nil {
		l.Error("数据库操作失败：删除订阅状态失败",
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if !changed {
		l.Info("站点退订无需重复操作",
			zap.Any("user-id", userID),
		)
		notify(l.ctx, l.svcCtx, email, "Unsubscribe", "")
		return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "当前未订阅，无需退订",
			false, false, subscriptionPrivacyNotice)
	}

	l.Info("站点退订成功", zap.Any("user-id", userID))
	notify(l.ctx, l.svcCtx, email, "Unsubscribe", "")
	return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "退订成功",
		false, true, subscriptionPrivacyNotice)
}
