// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/agent/agentapi/internal/config"
	"Noviterra/server/app/agent/agentrpc/agentservice"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type AgentModel interface {
	Chat(ctx context.Context, in *agentrpc.ChatRequest, opts ...grpc.CallOption) (*agentrpc.ChatResponse, error)
	ChatStream(ctx context.Context, in *agentrpc.ChatRequest,
		opts ...grpc.CallOption) (agentrpc.AgentService_ChatStreamClient, error)
	DeleteBlogData(ctx context.Context, in *agentrpc.DeleteBlogDataRequest,
		opts ...grpc.CallOption) (*agentrpc.DeleteBlogDataResponse, error)
	Deploy(ctx context.Context, in *agentrpc.DeployAgentRequest,
		opts ...grpc.CallOption) (*agentrpc.Response, error)
	GetAgentStatus(ctx context.Context, in *agentrpc.AgentStatusRequest,
		opts ...grpc.CallOption) (*agentrpc.AgentStatusResponse, error)
	GetSessionDetail(ctx context.Context, in *agentrpc.GetSessionDetailRequest,
		opts ...grpc.CallOption) (*agentrpc.GetSessionDetailResponse, error)
	InputBlogData(ctx context.Context, in *agentrpc.InputBlogDataRequest,
		opts ...grpc.CallOption) (*agentrpc.InputBlogDataResponse, error)
	ListBlogData(ctx context.Context, in *agentrpc.ListBlogDataRequest,
		opts ...grpc.CallOption) (*agentrpc.ListBlogDataResponse, error)
	ListUserSessions(ctx context.Context, in *agentrpc.ListUserSessionsRequest,
		opts ...grpc.CallOption) (*agentrpc.ListUserSessionsResponse, error)
	SetAgentEnabled(ctx context.Context, in *agentrpc.SetAgentEnabledRequest,
		opts ...grpc.CallOption) (*agentrpc.AgentStatusResponse, error)
	SyncKnowledge(ctx context.Context, in *agentrpc.SyncKnowledgeRequest,
		opts ...grpc.CallOption) (*agentrpc.SyncKnowledgeResponse, error)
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
	Config                  config.Config
	AgentModel              AgentModel
	CtxData                 CtxData
	IdentityRepository      *repo.IdentityRepository
	AuthMiddleware          *middleware.AuthMiddleware
	OptionalAuthMiddleware  *middleware.HasAuthTokenMiddleware
	ServiceTokenInterceptor ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c)
	aspect := initAspect(c, tool, store)
	rpc := initRPC(c)

	return &ServiceContext{
		Config:                  c,
		AgentModel:              rpc.agentModel,
		CtxData:                 tool.ctxdata,
		IdentityRepository:      store.identityRepository,
		AuthMiddleware:          aspect.authMiddleware,
		OptionalAuthMiddleware:  aspect.optionalAuthMiddleware,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	agentModel AgentModel
}

func initRPC(c config.Config) rpcCollection {
	return rpcCollection{
		agentModel: agentservice.NewAgentService(zrpc.MustNewClient(c.AgentRPC)),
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
