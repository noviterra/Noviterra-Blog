package svc

import (
	"Noviterra/server/app/file/filerpc/internal/config"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/repo"
)

type ServiceContext struct {
	Config                  config.Config
	FileValidate            *validate.FileValidate
	IdentityValidate        *validate.IdentityValidate
	Ctxdata                 *ctxdata.CtxData
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	FileResponse            *response.FileResponse
	FileOperator            *common.FileOperator
	IdentityRepository      *repo.IdentityRepository
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		FileValidate:            tool.fileValidate,
		IdentityValidate:        tool.identityValidate,
		Ctxdata:                 tool.ctxdata,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		FileResponse:            tool.fileResponse,
		FileOperator:            tool.fileOperator,
		IdentityRepository:      repo.NewIdentityRespository(c.Repo, "identity"),
	}
}

type toolCollection struct {
	fileValidate     *validate.FileValidate
	identityValidate *validate.IdentityValidate
	ctxdata          *ctxdata.CtxData
	fileResponse     *response.FileResponse
	fileOperator     *common.FileOperator
}

func initTool() toolCollection {
	identityValidate := validate.NewIdentityValidate()
	fileValidate := validate.NewFileValidate()
	cd := ctxdata.NewCtxData()
	fileResponse := response.NewFileResponse()

	return toolCollection{
		fileValidate:     fileValidate,
		identityValidate: identityValidate,
		ctxdata:          cd,
		fileResponse:     fileResponse,
		fileOperator:     common.NewFileOpeartor("."),
	}
}

type aspectCollecetion struct {
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollecetion {
	serviceTokenConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenConfig)

	return aspectCollecetion{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
