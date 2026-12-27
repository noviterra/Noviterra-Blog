package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnsubscribeNoviterraLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUnsubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{
		Logger: logx.WithContext(ctx),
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
		l.Errorw("退订站点：上下文获取用户ID失败")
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
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		l.Errorw("退订站点：传入邮箱与账号绑定邮箱不一致",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "请使用账号已验证的邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	changed, err := l.svcCtx.SiteRepository.SetSubscription(l.ctx, email, false)
	if err != nil {
		l.Errorw("数据库操作失败：删除订阅状态失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if !changed {
		l.Infow("站点退订无需重复操作",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "当前未订阅，无需退订",
			false, false, subscriptionPrivacyNotice)
	}

	l.Infow("站点退订成功", logx.Field("user-id", userID))
	return l.svcCtx.SiteResponse.SuccessSubscriptionResponse(out, "退订成功",
		false, true, subscriptionPrivacyNotice)
}
