// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"Noviterra/server/app/article/articlerpc/articleservice"
	"Noviterra/server/app/file/fileapi/internal/config"
	"Noviterra/server/app/file/filerpc/fileservice"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/user/userrpc/userservice"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config                  config.Config
	JwtAuth                 rest.Middleware
	FileModel               fileservice.FileService
	Ctxdata                 *ctxdata.CtxData
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	FileOperator            *common.FileOperator
	FileValidate            *validate.FileValidate
	UserModel               userservice.UserService
	ArticleModel            articleservice.ArticleService
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c)
	rpc := initRPC(c)
	aspect := initAspect(c, store, tool)

	return &ServiceContext{
		Config:                  c,
		JwtAuth:                 aspect.authMiddleware.JwtAuthMiddleware(),
		FileModel:               rpc.fileModel,
		Ctxdata:                 tool.ctxdata,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		FileOperator:            tool.fileOperator,
		FileValidate:            tool.fileValidate,
		UserModel:               rpc.userModel,
		ArticleModel:            rpc.articleModel,
	}
}

type rpcCollection struct {
	fileModel    fileservice.FileService
	userModel    userservice.UserService
	articleModel articleservice.ArticleService
}

func initRPC(c config.Config) rpcCollection {
	fileModel := fileservice.NewFileService(zrpc.MustNewClient(c.FileRPC))
	userModel := userservice.NewUserService(zrpc.MustNewClient(c.UserRPC))
	articleModel := articleservice.NewArticleService(zrpc.MustNewClient(c.ArticleRPC))

	return rpcCollection{
		fileModel:    fileModel,
		userModel:    userModel,
		articleModel: articleModel,
	}
}

type toolCollect struct {
	ctxdata      *ctxdata.CtxData
	fileOperator *common.FileOperator
	fileValidate *validate.FileValidate
}

func initTool() toolCollect {
	cd := ctxdata.NewCtxData()
	fileOperator := common.NewFileOpeartor(".")
	fileValidate := validate.NewFileValidate()

	return toolCollect{
		ctxdata:      cd,
		fileOperator: fileOperator,
		fileValidate: fileValidate,
	}
}

type storeCollect struct {
	identityRepository *repo.IdentityRepository
}

func initStore(c config.Config) storeCollect {
	repositoryConfig := repo.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	identityRepository := repo.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollect{
		identityRepository: identityRepository,
	}
}

type aspectCollect struct {
	authMiddleware          *middleware.AuthMiddleware
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, store storeCollect, tool toolCollect) aspectCollect {
	authenticationConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}
	authentication := jwtauth.NewAuthentication(authenticationConfig)

	authMiddleware := middleware.NewAuthMiddleware(authentication, store.identityRepository, tool.ctxdata)
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)

	return aspectCollect{
		authMiddleware:          authMiddleware,
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
