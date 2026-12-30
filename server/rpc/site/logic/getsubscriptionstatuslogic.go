package logic

import (
	"context"
	"strings"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type GetSubscriptionStatusLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSubscriptionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSubscriptionStatusLogic {
	return &GetSubscriptionStatusLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSubscriptionStatusLogic) GetSubscriptionStatus(in *siterpc.GetSubscriptionStatusRequest) (*siterpc.GetSubscriptionStatusResponse, error) {
	resp := new(siterpc.GetSubscriptionStatusResponse)
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Error("查询站点订阅状态：上下文获取用户ID失败")
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	email, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Error("查询站点订阅状态：读取绑定邮箱失败",
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "读取账号邮箱失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		l.Error("查询站点订阅状态：账号未绑定邮箱",
			zap.Any("user-id", userID),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "账号未绑定邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	subscribed, err := l.svcCtx.SiteRepository.IsSubscribed(l.ctx, email)
	if err != nil {
		l.Error("查询站点订阅状态：读取订阅记录失败",
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "订阅状态查询失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}

	l.Info("查询站点订阅状态成功",
		zap.Any("user-id", userID),
		zap.Any("subscribed", subscribed),
	)
	return l.svcCtx.SiteResponse.SuccessSubscriptionStatusResponse(resp, "订阅状态加载完成！",
		email, subscribed, subscriptionPrivacyNotice)
}
