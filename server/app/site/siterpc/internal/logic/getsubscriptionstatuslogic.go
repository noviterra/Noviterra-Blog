package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getSubscriptionStatusCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getSubscriptionStatusIdentityRepository interface {
		GetUserEmailByID(ctx context.Context, id string) (string, error)
	}
	getSubscriptionStatusSiteRepository interface {
		IsSubscribed(ctx context.Context, email string) (bool, error)
	}
	getSubscriptionStatusResponse interface {
		SuccessSubscriptionStatusResponse(resp *siterpc.GetSubscriptionStatusResponse,
			msg string, email string, subscribed bool,
			privacyNotice string) (*siterpc.GetSubscriptionStatusResponse, error)
		FailSubscriptionStatusResponse(resp *siterpc.GetSubscriptionStatusResponse,
			msg string, status int32, code int64) (*siterpc.GetSubscriptionStatusResponse, error)
	}
	GetSubscriptionStatusLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata            getSubscriptionStatusCtxData
		identityRepository getSubscriptionStatusIdentityRepository
		siteRepository     getSubscriptionStatusSiteRepository
		siteResponse       getSubscriptionStatusResponse
	}
)

func NewGetSubscriptionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSubscriptionStatusLogic {
	return &GetSubscriptionStatusLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		ctxdata:            svcCtx.CtxData,
		identityRepository: svcCtx.IdentityRepository,
		siteRepository:     svcCtx.SiteRepository,
		siteResponse:       svcCtx.SiteResponse,
	}
}

func (l *GetSubscriptionStatusLogic) GetSubscriptionStatus(in *siterpc.GetSubscriptionStatusRequest) (*siterpc.GetSubscriptionStatusResponse, error) {
	resp := new(siterpc.GetSubscriptionStatusResponse)
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("查询站点订阅状态：上下文获取用户ID失败")
		return l.siteResponse.FailSubscriptionStatusResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
	}

	email, err := l.identityRepository.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("查询站点订阅状态：读取绑定邮箱失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.siteResponse.FailSubscriptionStatusResponse(resp, "读取账号邮箱失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		l.Errorw("查询站点订阅状态：账号未绑定邮箱",
			logx.Field("user-id", userID),
		)
		return l.siteResponse.FailSubscriptionStatusResponse(resp, "账号未绑定邮箱",
			errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
	}

	subscribed, err := l.siteRepository.IsSubscribed(l.ctx, email)
	if err != nil {
		l.Errorw("查询站点订阅状态：读取订阅记录失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.siteResponse.FailSubscriptionStatusResponse(resp, "订阅状态查询失败",
			errcode.InternalError, errcode.SiteSubscriptionFail)
	}

	l.Infow("查询站点订阅状态成功",
		logx.Field("user-id", userID),
		logx.Field("subscribed", subscribed),
	)
	return l.siteResponse.SuccessSubscriptionStatusResponse(resp, "订阅状态加载完成！",
		email, subscribed, subscriptionPrivacyNotice)
}
