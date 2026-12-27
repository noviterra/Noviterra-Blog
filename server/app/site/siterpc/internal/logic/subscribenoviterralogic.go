package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

// subscriptionPrivacyNotice 订阅隐私说明 与退订保持一致文案
const subscriptionPrivacyNotice = "仅保存账号已验证的邮箱和订阅时间，用于站点更新通知；不会公开邮箱，退订后删除订阅记录。"

type SubscribeNoviterraLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *SubscribeNoviterraLogic {
	return &SubscribeNoviterraLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 订阅站点更新通知
func (l *SubscribeNoviterraLogic) SubscribeNoviterra(
	in *siterpc.SubscriptionRequest,
) (*siterpc.SubscriptionResponse, error) {
	out := new(siterpc.SubscriptionResponse)
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("订阅站点：上下文获取用户ID失败")
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	// 只允许操作账号已验证的邮箱
	email, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("数据库操作失败：读取绑定邮箱失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "订阅操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		l.Errorw("订阅站点：传入邮箱与账号绑定邮箱不一致",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "请使用账号已验证的邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	changed, err := l.svcCtx.SiteRepository.SetSubscription(l.ctx, email, true)
	if err != nil {
		l.Errorw("数据库操作失败：保存订阅状态失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "订阅操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if !changed {
		l.Infow("站点订阅无需重复操作",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "已订阅，无需重复操作",
			true, false, subscriptionPrivacyNotice)
	}

	l.Infow("站点订阅成功", logx.Field("user-id", userID))
	return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "订阅成功",
		true, true, subscriptionPrivacyNotice)
}
