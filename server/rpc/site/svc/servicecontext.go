package svc

import (
	"context"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/notice/types/noticerpc"
	"Noviterra/server/rpc/site/config"
	"Noviterra/server/rpc/site/types/siterpc"
)

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}

type SiteResponse interface {
	FailAboutDataResponse(resp *siterpc.AboutDataResponse,
		msg string, status int32, code int64) (*siterpc.AboutDataResponse, error)
	FailApproveFriendLinkResponse(resp *siterpc.ApproveFrindLinkResponse,
		msg string, status int32, code int64) (*siterpc.ApproveFrindLinkResponse, error)
	FailFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
		msg string, status int32, code int64) (*siterpc.FriendLinkAdminListResponse, error)
	FailGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
		msg string, status int32, code int64) (*siterpc.GetFriendLinkListResponse, error)
	FailResponse(resp *siterpc.Response, msg string, status int32, code int64) (*siterpc.Response, error)
	FailSubscriptionResponse(resp *siterpc.SubscriptionResponse,
		msg string, status int32, code int64) (*siterpc.SubscriptionResponse, error)
	FailSubscriptionStatusResponse(resp *siterpc.GetSubscriptionStatusResponse,
		msg string, status int32, code int64) (*siterpc.GetSubscriptionStatusResponse, error)
	SuccessAboutDataResponse(resp *siterpc.AboutDataResponse, field string) (*siterpc.AboutDataResponse, error)
	SuccessApproveFriendLinkResponse(resp *siterpc.ApproveFrindLinkResponse,
		email string, link string) (*siterpc.ApproveFrindLinkResponse, error)
	SuccessFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
		msg string, links []model.FriendLink) (*siterpc.FriendLinkAdminListResponse, error)
	SuccessGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
		msg string, links []model.FriendLink) (*siterpc.GetFriendLinkListResponse, error)
	SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
	SuccessSubscriptionResponse(resp *siterpc.SubscriptionResponse,
		msg string, subscribed bool, changed bool, privacyNotice string) (*siterpc.SubscriptionResponse, error)
	SuccessSubscriptionStatusResponse(resp *siterpc.GetSubscriptionStatusResponse,
		msg string, email string, subscribed bool, privacyNotice string) (*siterpc.GetSubscriptionStatusResponse, error)
}

type SiteRepository interface {
	ApplyFriendLink(ctx context.Context, linkInfo model.FriendLink) error
	ApproveFriendLink(ctx context.Context, id int64) (string, string, error)
	DeleteFriendLink(ctx context.Context, id int64, operator string) (string, string, error)
	GetApprovedFriendLinks(ctx context.Context) ([]model.FriendLink, error)
	IsSubscribed(ctx context.Context, email string) (bool, error)
	ListFriendLinksAdmin(ctx context.Context) ([]model.FriendLink, error)
	ListPendingFriendLinks(ctx context.Context) ([]model.FriendLink, error)
	SetSubscription(ctx context.Context, email string, subscribed bool) (changed bool, err error)
}

type IdentityRepository interface {
	GetUserEmailByID(ctx context.Context, id string) (string, error)
	GetUserRole(ctx context.Context, id string) (int, error)
}

type ServiceContext struct {
	NoticeModel             noticerpc.NoticeServiceClient
	Config                  config.Config
	CtxData                 CtxData
	SiteResponse            SiteResponse
	SiteRepository          SiteRepository
	IdentityRepository      IdentityRepository
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config, clients *rpcclient.Connections) *ServiceContext {
	tool := initTool()
	store := initStore(c)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		NoticeModel:             noticerpc.NewNoticeServiceClient(clients.Dial(settings.Target("NOTICE", 9002), 5*time.Second)),
		Config:                  c,
		CtxData:                 tool.ctxdata,
		SiteResponse:            tool.siteResponse,
		SiteRepository:          store.siteRepository,
		IdentityRepository:      store.identityRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	ctxdata      *ctxdata.CtxData
	siteResponse SiteResponse
}

func initTool() toolCollection {
	cd := ctxdata.NewCtxData()
	siteResponse := response.NewSiteResponse()

	return toolCollection{
		ctxdata:      cd,
		siteResponse: siteResponse,
	}
}

type storeCollection struct {
	siteRepository     SiteRepository
	identityRepository IdentityRepository
}

func initStore(c config.Config) storeCollection {
	repositoryConfig := c.Repo

	siteRepository := repo.NewSiteRepository(repositoryConfig, "site")
	identityRepository := repo.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollection{
		siteRepository:     siteRepository,
		identityRepository: identityRepository,
	}
}

type aspectCollection struct {
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
