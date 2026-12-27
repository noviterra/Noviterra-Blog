// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"
	"io"

	"Noviterra/server/app/file/fileapi/internal/config"
	"Noviterra/server/app/file/filerpc/fileservice"
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type FileModel interface {
	UploadImage(ctx context.Context, in *filerpc.UploadImageRequest,
		opts ...grpc.CallOption) (*filerpc.UploadImageResponse, error)
	DeleteImageFile(ctx context.Context, in *filerpc.DeleteImageFileRequest,
		opts ...grpc.CallOption) (*filerpc.Response, error)
}

type Ctxdata interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
}

type FileOperator interface {
	SaveImageFile(field, address, fileName string, file io.Reader) error
}

type ServiceContext struct {
	Config                  config.Config
	JwtAuth                 rest.Middleware
	FileModel               FileModel
	Ctxdata                 Ctxdata
	ServiceTokenInterceptor ServiceTokenInterceptor
	FileOperator            FileOperator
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
	}
}

type rpcCollection struct {
	fileModel FileModel
}

func initRPC(c config.Config) rpcCollection {
	fileModel := fileservice.NewFileService(zrpc.MustNewClient(c.FileRPC))

	return rpcCollection{
		fileModel: fileModel,
	}
}

type toolCollect struct {
	ctxdata      *ctxdata.CtxData
	fileOperator FileOperator
}

func initTool() toolCollect {
	cd := ctxdata.NewCtxData()
	fileOperator := common.NewFileOpeartor(".")

	return toolCollect{
		ctxdata:      cd,
		fileOperator: fileOperator,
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
	serviceTokenInterceptor ServiceTokenInterceptor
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
