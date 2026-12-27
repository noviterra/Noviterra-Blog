// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/notice/noticerpc/noticeservice"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/app/site/siteapi/internal/config"
	"Noviterra/server/app/site/siterpc/siteservice"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type SiteModel interface {
	AccessDashboard(ctx context.Context, in *siterpc.AccessDashboardRequest,
		opts ...grpc.CallOption) (*siterpc.Response, error)
	ApplyFriendLink(ctx context.Context, in *siterpc.FriendLinkRequest,
		opts ...grpc.CallOption) (*siterpc.Response, error)
	ApproveFriendLink(ctx context.Context, in *siterpc.FriendLinkIDRequest,
		opts ...grpc.CallOption) (*siterpc.ApproveFrindLinkResponse, error)
	DeleteFriendLink(ctx context.Context, in *siterpc.FriendLinkIDRequest,
		opts ...grpc.CallOption) (*siterpc.ApproveFrindLinkResponse, error)
	GetAboutData(ctx context.Context, in *siterpc.AboutRequest,
		opts ...grpc.CallOption) (*siterpc.AboutDataResponse, error)
	GetFriendLinkAdminList(ctx context.Context, in *siterpc.GetFriendLinkListRequest,
		opts ...grpc.CallOption) (*siterpc.FriendLinkAdminListResponse, error)
	GetFriendLinkList(ctx context.Context, in *siterpc.GetFriendLinkListRequest,
		opts ...grpc.CallOption) (*siterpc.GetFriendLinkListResponse, error)
	GetPendingFriendLinks(ctx context.Context, in *siterpc.GetFriendLinkListRequest,
		opts ...grpc.CallOption) (*siterpc.FriendLinkAdminListResponse, error)
	GetSubscriptionStatus(ctx context.Context, in *siterpc.GetSubscriptionStatusRequest,
		opts ...grpc.CallOption) (*siterpc.GetSubscriptionStatusResponse, error)
	SubscribeNoviterra(ctx context.Context, in *siterpc.SubscriptionRequest,
		opts ...grpc.CallOption) (*siterpc.SubscriptionResponse, error)
	UnsubscribeNoviterra(ctx context.Context, in *siterpc.SubscriptionRequest,
		opts ...grpc.CallOption) (*siterpc.SubscriptionResponse, error)
}

type NoticeModel interface {
	SendApplyResult(ctx context.Context, in *noticerpc.SendApplyResultRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
	SendSubscribeStatus(ctx context.Context, in *noticerpc.SendSubscribeRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	Config                  config.Config
	SiteModel               SiteModel
	NoticeModel             NoticeModel
	CtxData                 CtxData
	AuthMiddleware          *middleware.AuthMiddleware
	ServiceTokenInterceptor ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	rpc := initRPC(c)
	tool := initTool()
	store := initStore(c)
	aspect := initAspect(c, tool, store)

	return &ServiceContext{
		JwtAuth:                 aspect.authMiddleware.JwtAuthMiddleware(),
		Config:                  c,
		SiteModel:               rpc.siteModel,
		NoticeModel:             rpc.noticeModel,
		CtxData:                 tool.ctxdata,
		AuthMiddleware:          aspect.authMiddleware,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	siteModel   SiteModel
	noticeModel NoticeModel
}

func initRPC(c config.Config) rpcCollection {
	siteService := siteservice.NewSiteService(zrpc.MustNewClient(c.SiteRPC))
	noticeService := noticeservice.NewNoticeService(zrpc.MustNewClient(c.NoticeRPC))

	return rpcCollection{
		siteModel:   siteService,
		noticeModel: noticeService,
	}
}

type toolCollection struct {
	ctxdata *ctxdata.CtxData
}

func initTool() toolCollection {
	cd := ctxdata.NewCtxData()

	return toolCollection{
		ctxdata: cd,
	}
}

type storeCollection struct {
	identityRepository *repo.IdentityRepository
}

func initStore(c config.Config) storeCollection {
	repositoryConfig := repo.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}

	identityRepository := repo.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollection{
		identityRepository: identityRepository,
	}
}

type aspectCollection struct {
	serviceTokenInterceptor ServiceTokenInterceptor
	authMiddleware          *middleware.AuthMiddleware
}

func initAspect(c config.Config, tool toolCollection, store storeCollection) aspectCollection {
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}
	jwtConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}
	jwtAuth := jwtauth.NewAuthentication(jwtConfig)

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)
	authMiddleware := middleware.NewAuthMiddleware(jwtAuth, store.identityRepository, tool.ctxdata)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
		authMiddleware:          authMiddleware,
	}
}
