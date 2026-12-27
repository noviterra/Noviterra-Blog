// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/user/userapi/internal/config"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/app/user/userrpc/userservice"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type UserModel interface {
	BlackUser(ctx context.Context, in *userrpc.BlackUserRequest,
		opts ...grpc.CallOption) (*userrpc.Response, error)
	ChangeSelfPasswordByEmail(ctx context.Context, in *userrpc.ChangePasswordByEmailRequest,
		opts ...grpc.CallOption) (*userrpc.Response, error)
	ChangeSelfPasswordByID(ctx context.Context, in *userrpc.ChangePasswordRequest,
		opts ...grpc.CallOption) (*userrpc.Response, error)
	GetMoreUsersInfo(ctx context.Context, in *userrpc.GetMoreUsersInfoRequest,
		opts ...grpc.CallOption) (*userrpc.GetMoreUsersInfoResponse, error)
	GetPublicUserInfo(ctx context.Context, in *userrpc.GetUserInfoRequest,
		opts ...grpc.CallOption) (*userrpc.UserInfoResponse, error)
	GetSelfInfo(ctx context.Context, in *userrpc.GetUserInfoRequest,
		opts ...grpc.CallOption) (*userrpc.UserInfoResponse, error)
	UnBlackUser(ctx context.Context, in *userrpc.UnBlackUserRequest,
		opts ...grpc.CallOption) (*userrpc.Response, error)
	UpdateSelfInfo(ctx context.Context, in *userrpc.UpdateUserInfoRequest,
		opts ...grpc.CallOption) (*userrpc.Response, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	Config                  config.Config
	UserModel               UserModel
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
		UserModel:               rpc.userModel,
		CtxData:                 tool.ctxdata,
		AuthMiddleware:          aspect.authMiddleware,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	userModel UserModel
}

func initRPC(c config.Config) rpcCollection {
	userService := userservice.NewUserService(zrpc.MustNewClient(c.UserRpc))

	return rpcCollection{
		userModel: userService,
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
	authMiddleware          *middleware.AuthMiddleware
	serviceTokenInterceptor ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection, store storeCollection) aspectCollection {
	jwtConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}
	jwtAuth := jwtauth.NewAuthentication(jwtConfig)
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}

	authMiddleware := middleware.NewAuthMiddleware(jwtAuth, store.identityRepository, tool.ctxdata)
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)

	return aspectCollection{
		authMiddleware:          authMiddleware,
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
