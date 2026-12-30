package svc

import (
	"context"
	"io"

	"Noviterra/server/infrastructure/storage/files"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/file/config"
	"Noviterra/server/rpc/file/types/filerpc"
)

type Ctxdata interface {
	GetUserIDFromContext(ctx context.Context) string
}

type FileResponse interface {
	FailUploadImageResponse(resp *filerpc.UploadImageResponse,
		msg string, status int32, code int64) (*filerpc.UploadImageResponse, error)
	FailUploadImageResponseWithErr(resp *filerpc.UploadImageResponse,
		err error) (*filerpc.UploadImageResponse, error)
	SuccessUploadImageResponse(resp *filerpc.UploadImageResponse,
		fileName, address, field string) (*filerpc.UploadImageResponse, error)
	FailResponse(msg string, status int32, code int64) (*filerpc.Response, error)
	SuccessResponse(msg string) (*filerpc.Response, error)
}

type FileOperator interface {
	SaveImageFile(field, address, fileName string, file io.Reader) error
	DeleteImageFile(address, fileName string) error
}

type IdentityRepository interface {
	GetUserRole(ctx context.Context, id string) (int, error)
}

type ServiceContext struct {
	Config                  config.Config
	Ctxdata                 Ctxdata
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	FileResponse            FileResponse
	FileOperator            FileOperator
	IdentityRepository      IdentityRepository
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	aspect := initAspect(c, tool)
	store := initStore(c)

	return &ServiceContext{
		Config:                  c,
		Ctxdata:                 tool.ctxdata,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		FileResponse:            tool.fileResponse,
		FileOperator:            tool.fileOperator,
		IdentityRepository:      store.identityRepository,
	}
}

type toolCollection struct {
	ctxdata      *ctxdata.CtxData
	fileResponse FileResponse
	fileOperator FileOperator
}

func initTool() toolCollection {
	return toolCollection{
		ctxdata:      ctxdata.NewCtxData(),
		fileResponse: response.NewFileResponse(),
		fileOperator: files.NewFileOperator("."),
	}
}

type storeCollection struct {
	identityRepository IdentityRepository
}

func initStore(c config.Config) storeCollection {
	return storeCollection{
		identityRepository: repo.NewIdentityRespository(c.Repo, "identity"),
	}
}

type aspectCollection struct {
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	serviceTokenConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
