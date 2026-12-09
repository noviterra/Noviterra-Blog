// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"Noviterra/server/app/agent/agentapi/internal/config"
	"Noviterra/server/app/agent/agentrpc/agentservice"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config                  config.Config
	AgentModel              agentservice.AgentService
	CtxData                 *ctxdata.CtxData
	IdentityRepository      *repo.IdentityRepository
	AuthMiddleware          *middleware.AuthMiddleware
	OptionalAuthMiddleware  *middleware.HasAuthTokenMiddleware
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c)
	aspect := initAspect(c, tool, store)

	return &ServiceContext{
		Config:                  c,
		AgentModel:              agentservice.NewAgentService(zrpc.MustNewClient(c.AgentRPC)),
		CtxData:                 tool.ctxdata,
		IdentityRepository:      store.identityRepository,
		AuthMiddleware:          aspect.authMiddleware,
		OptionalAuthMiddleware:  aspect.optionalAuthMiddleware,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	ctxdata *ctxdata.CtxData
}

func initTool() toolCollection {
	return toolCollection{ctxdata: ctxdata.NewCtxData()}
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
	return storeCollection{
		identityRepository: repo.NewIdentityRespository(repositoryConfig, "identity"),
	}
}

type aspectCollection struct {
	authMiddleware          *middleware.AuthMiddleware
	optionalAuthMiddleware  *middleware.HasAuthTokenMiddleware
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection, store storeCollection) aspectCollection {
	jwtConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}
	jwtAuth := jwtauth.NewAuthentication(jwtConfig)

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata,
		interceptor.ServiceTokenConfig{
			SecretToken: c.Interceptor.ServiceToken,
			SkipToken:   c.Interceptor.SkipToken,
		})

	return aspectCollection{
		authMiddleware:          middleware.NewAuthMiddleware(jwtAuth, store.identityRepository, tool.ctxdata),
		optionalAuthMiddleware:  middleware.NewHasAuthTokenMiddlewate(tool.ctxdata, jwtAuth, store.identityRepository),
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
