package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	unsubscribeNoviterraCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	unsubscribeNoviterraIdentityRepository interface {
		GetUserEmailByID(ctx context.Context, id string) (string, error)
	}
	unsubscribeNoviterraRepository interface {
		SetSubscription(ctx context.Context, email string, subscribed bool) (bool, error)
	}
	unsubscribeNoviterraResponse interface {
		SuccessSubscriptionResponse(resp *siterpc.SubscriptionResponse,
			msg string, subscribed, changed bool,
			privacyNotice string) (*siterpc.SubscriptionResponse, error)
		FailSubscriptionResponse(resp *siterpc.SubscriptionResponse,
			msg string, status int32, code int64) (*siterpc.SubscriptionResponse, error)
	}
	UnsubscribeNoviterraLogic struct {
		logx.Logger
		ctx                context.Context
		ctxdata            unsubscribeNoviterraCtxData
		identityRepository unsubscribeNoviterraIdentityRepository
		siteRepository     unsubscribeNoviterraRepository
		siteResponse       unsubscribeNoviterraResponse
	}
)

func NewUnsubscribeNoviterraLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UnsubscribeNoviterraLogic {
	return &UnsubscribeNoviterraLogic{
		Logger:             logx.WithContext(ctx),
		ctx:                ctx,
		ctxdata:            svcCtx.CtxData,
		identityRepository: svcCtx.IdentityRepository,
		siteRepository:     svcCtx.SiteRepository,
		siteResponse:       svcCtx.SiteResponse,
	}
}

// 退订站点更新通知 退订删除订阅记录 不返回邮箱
func (l *UnsubscribeNoviterraLogic) UnsubscribeNoviterra(
	in *siterpc.SubscriptionRequest,
) (*siterpc.SubscriptionResponse, error) {
	out := new(siterpc.SubscriptionResponse)
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("退订站点：上下文获取用户ID失败")
		return l.siteResponse.FailSubscriptionResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	// 只允许操作账号已验证的邮箱
	email, err := l.identityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("数据库操作失败：读取绑定邮箱失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.siteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		l.Errorw("退订站点：传入邮箱与账号绑定邮箱不一致",
			logx.Field("user-id", userID),
		)
		return l.siteResponse.FailSubscriptionResponse(out, "请使用账号已验证的邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	changed, err := l.siteRepository.SetSubscription(l.ctx, email, false)
	if err != nil {
		l.Errorw("数据库操作失败：删除订阅状态失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.siteResponse.FailSubscriptionResponse(out, "退订操作失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	if !changed {
		l.Infow("站点退订无需重复操作",
			logx.Field("user-id", userID),
		)
		return l.siteResponse.SuccessSubscriptionResponse(out, "当前未订阅，无需退订",
			false, false, subscriptionPrivacyNotice)
	}

	l.Infow("站点退订成功", logx.Field("user-id", userID))
	return l.siteResponse.SuccessSubscriptionResponse(out, "退订成功",
		false, true, subscriptionPrivacyNotice)
}
