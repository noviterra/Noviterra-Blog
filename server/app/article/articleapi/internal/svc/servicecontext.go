// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"Noviterra/server/app/article/articleapi/internal/config"
	"Noviterra/server/app/article/articlerpc/articleservice"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	validate2 "Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	repo2 "Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	OptionalJwtAuth         rest.Middleware
	Config                  config.Config
	ArticleModel            articleservice.ArticleService
	CommonUtils             *common.CommonUtils
	CtxData                 *ctxdata.CtxData
	AuthMiddleware          *middleware.AuthMiddleware
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	ArticleValidate         *validate2.ArticleValidate
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	rpc := initRPC(c)
	store := initStore(c)
	aspect := initAspect(c, tool, store)

	return &ServiceContext{
		JwtAuth:                 aspect.AuthMiddleware.JwtAuthMiddleware(),
		OptionalJwtAuth:         aspect.AuthMiddleware.OptionalJwtAuthMiddleware(),
		Config:                  c,
		ArticleModel:            rpc.ArticleModel,
		ServiceTokenInterceptor: aspect.ServiceTokenInterceptor,
		CommonUtils:             tool.CommonUtils,
		CtxData:                 tool.ctxdata,
		AuthMiddleware:          aspect.AuthMiddleware,
		ArticleValidate:         tool.articleValidate,
	}
}

// rpc服务类
type rpcCollection struct {
	ArticleModel articleservice.ArticleService
}

func initRPC(c config.Config) rpcCollection {
	// article rpc服务
	articleService := articleservice.NewArticleService(zrpc.MustNewClient(c.ArticleRPC))

	return rpcCollection{
		ArticleModel: articleService,
	}
}

// 工具类
type toolCollection struct {
	ctxdata         *ctxdata.CtxData
	CommonUtils     *common.CommonUtils
	articleValidate *validate2.ArticleValidate
}

func initTool() toolCollection {
	// 上下文存储操作
	cd := ctxdata.NewCtxData()

	// 基础工具包
	commonUtils := common.NewCommonUtils()

	// 文章校验器
	identityValidate := validate2.NewIdentityValidate()
	articleValidate := validate2.NewArticleValidate(identityValidate)

	return toolCollection{
		ctxdata:         cd,
		CommonUtils:     commonUtils,
		articleValidate: articleValidate,
	}
}

// 存储类
type storeCollection struct {
	identityRepository *repo2.IdentityRepository
}

func initStore(c config.Config) storeCollection {
	// 存储配置
	repositoryConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	// 构建存储实例
	identityRepo := repo2.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollection{
		identityRepository: identityRepo,
	}
}

// 请求拦截类
type aspectCollection struct {
	AuthMiddleware          *middleware.AuthMiddleware
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection, store storeCollection) aspectCollection {
	interceptorConfig := interceptor.ServiceTokenConfig{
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

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, interceptorConfig)
	authMiddleware := middleware.NewAuthMiddleware(jwtAuth, store.identityRepository, tool.ctxdata)

	return aspectCollection{
		AuthMiddleware:          authMiddleware,
		ServiceTokenInterceptor: serviceTokenInterceptor,
	}
}
