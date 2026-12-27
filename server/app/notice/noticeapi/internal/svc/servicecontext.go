// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/notice/noticeapi/internal/config"
	"Noviterra/server/app/notice/noticerpc/noticeservice"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type NoticeModel interface {
	DeleteNotice(ctx context.Context, in *noticerpc.DeleteNoticeRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
	GetAllNotice(ctx context.Context, in *noticerpc.GetAllNoticeRequest,
		opts ...grpc.CallOption) (*noticerpc.GetAllNoticeResponse, error)
	GetNotice(ctx context.Context, in *noticerpc.GetNoticeRequest,
		opts ...grpc.CallOption) (*noticerpc.GetNoticeResponse, error)
	PublishNotice(ctx context.Context, in *noticerpc.PublishNoticeRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
	SendVerificationCode(ctx context.Context, in *noticerpc.SendVerificationCodeRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	Config                  config.Config
	NoticeModel             NoticeModel
	ServiceTokenInterceptor ServiceTokenInterceptor
	AuthMiddleware          *middleware.AuthMiddleware
	CtxData                 CtxData
}

func NewServiceContext(c config.Config) *ServiceContext {
	rpc := initRPC(c)
	tool := initTool(c)
	store := initStore(c)
	aspect := initAspect(c, tool, store)

	return &ServiceContext{
		Config:                  c,
		JwtAuth:                 aspect.authMiddleware.JwtAuthMiddleware(),
		NoticeModel:             rpc.noticeModel,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		AuthMiddleware:          aspect.authMiddleware,
		CtxData:                 tool.ctxdata,
	}
}

type rpcCollection struct {
	noticeModel NoticeModel
}

func initRPC(c config.Config) rpcCollection {
	noticeService := noticeservice.NewNoticeService(zrpc.MustNewClient(c.NoticeRPC))

	return rpcCollection{
		noticeModel: noticeService,
	}
}

type toolCollection struct {
	ctxdata *ctxdata.CtxData
}

func initTool(c config.Config) toolCollection {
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
	authMiddleware          *middleware.AuthMiddleware
	serviceTokenInterceptor ServiceTokenInterceptor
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
		authMiddleware:          authMiddleware,
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
