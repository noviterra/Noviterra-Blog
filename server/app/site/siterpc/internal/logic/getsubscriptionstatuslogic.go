package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSubscriptionStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSubscriptionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSubscriptionStatusLogic {
	return &GetSubscriptionStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSubscriptionStatusLogic) GetSubscriptionStatus(in *siterpc.GetSubscriptionStatusRequest) (*siterpc.GetSubscriptionStatusResponse, error) {
	resp := new(siterpc.GetSubscriptionStatusResponse)
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("查询站点订阅状态：上下文获取用户ID失败")
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	email, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("查询站点订阅状态：读取绑定邮箱失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "读取账号邮箱失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		l.Errorw("查询站点订阅状态：账号未绑定邮箱",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "账号未绑定邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	subscribed, err := l.svcCtx.SiteRepository.IsSubscribed(l.ctx, email)
	if err != nil {
		l.Errorw("查询站点订阅状态：读取订阅记录失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailSubscriptionStatusResponse(resp, "订阅状态查询失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}

	l.Infow("查询站点订阅状态成功",
		logx.Field("user-id", userID),
		logx.Field("subscribed", subscribed),
	)
	return l.svcCtx.SiteResponse.SuccessSubscriptionStatusResponse(resp, "订阅状态加载完成！",
		email, subscribed, subscriptionPrivacyNotice)
}
