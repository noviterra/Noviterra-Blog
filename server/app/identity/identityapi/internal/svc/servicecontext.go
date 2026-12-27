// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/identity/identityapi/internal/config"
	"Noviterra/server/app/identity/identityrpc/identityservice"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/shared/ctxdata"

	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type IdentityModel interface {
	ForgetPassword(ctx context.Context, in *identityrpc.ForgetPasswordRequest,
		opts ...grpc.CallOption) (*identityrpc.Response, error)
	GenerateToken(ctx context.Context, in *identityrpc.GenerateTokenRequest,
		opts ...grpc.CallOption) (*identityrpc.GenerateTokenResponse, error)
	LoginByEmail(ctx context.Context, in *identityrpc.LoginByEmailRequest,
		opts ...grpc.CallOption) (*identityrpc.LoginByEmailResponse, error)
	LoginByID(ctx context.Context, in *identityrpc.LoginByIDRequest,
		opts ...grpc.CallOption) (*identityrpc.Response, error)
	Logout(ctx context.Context, in *identityrpc.LogoutRequest,
		opts ...grpc.CallOption) (*identityrpc.Response, error)
	LogoutAll(ctx context.Context, in *identityrpc.LogoutAllRequest,
		opts ...grpc.CallOption) (*identityrpc.Response, error)
	RefreshAccessToken(ctx context.Context, in *identityrpc.RefreshAccessTokenARequest,
		opts ...grpc.CallOption) (*identityrpc.RefreshAccessTokenResponse, error)
	Register(ctx context.Context, in *identityrpc.RegisterRequest,
		opts ...grpc.CallOption) (*identityrpc.Response, error)
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type ServiceContext struct {
	Config                  config.Config
	IdentityModel           IdentityModel
	ServiceTokenInterceptor ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	rpc := initRPC(c)
	tool := initTool()
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		IdentityModel:           rpc.identityModel,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	identityModel IdentityModel
}

func initRPC(c config.Config) rpcCollection {
	identityService := identityservice.NewIdentityService(zrpc.MustNewClient(c.IdentityRPC))

	return rpcCollection{
		identityModel: identityService,
	}
}

type toolCollection struct {
	ctxdata *ctxdata.CtxData
}

func initTool() toolCollection {
	// 上下文存储操作
	cd := ctxdata.NewCtxData()

	return toolCollection{
		ctxdata: cd,
	}
}

type aspectCollection struct {
	serviceTokenInterceptor ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	// 非法服务拦截器配置
	serviceTokenConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}

	// 拦截器实例
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
