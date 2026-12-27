// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/comment/commentapi/internal/config"
	"Noviterra/server/app/comment/commentrpc/commentservice"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type CommentModel interface {
	CollectArticle(ctx context.Context, in *commentrpc.CollectArticleRequest,
		opts ...grpc.CallOption) (*commentrpc.Response, error)
	CreateComment(ctx context.Context, in *commentrpc.CommentRequest,
		opts ...grpc.CallOption) (*commentrpc.CommentResponse, error)
	DeleteComment(ctx context.Context, in *commentrpc.DeleteCommentRequest,
		opts ...grpc.CallOption) (*commentrpc.Response, error)
	GetArticleInteraction(ctx context.Context, in *commentrpc.GetArticleInteractionRequest,
		opts ...grpc.CallOption) (*commentrpc.GetArticleInteractionResponse, error)
	GetArticleListInteraction(ctx context.Context, in *commentrpc.GetArticleListInteractionRequest,
		opts ...grpc.CallOption) (*commentrpc.GetArticleListInteractionResponse, error)
	GetCommentAdminList(ctx context.Context, in *commentrpc.GetCommentAdminListRequest,
		opts ...grpc.CallOption) (*commentrpc.GetCommentAdminListResponse, error)
	GetTopComment(ctx context.Context, in *commentrpc.GetTopCommentRequest,
		opts ...grpc.CallOption) (*commentrpc.GetTopCommentResponse, error)
	GetTreeComment(ctx context.Context, in *commentrpc.GetTreeCommentRequest,
		opts ...grpc.CallOption) (*commentrpc.GetTreeCommentResponse, error)
	LikeArticle(ctx context.Context, in *commentrpc.LikeArticleRequest,
		opts ...grpc.CallOption) (*commentrpc.Response, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserLoginStatus(ctx context.Context) bool
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	OptionalJwtAuth         rest.Middleware
	Config                  config.Config
	CommentModel            CommentModel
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
		OptionalJwtAuth:         aspect.authMiddleware.OptionalJwtAuthMiddleware(),
		Config:                  c,
		CommentModel:            rpc.commentModel,
		CtxData:                 tool.ctxdata,
		AuthMiddleware:          aspect.authMiddleware,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	commentModel CommentModel
}

func initRPC(c config.Config) rpcCollection {
	commentService := commentservice.NewCommentService(zrpc.MustNewClient(c.CommentRPC))

	return rpcCollection{
		commentModel: commentService,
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
