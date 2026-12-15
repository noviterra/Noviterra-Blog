package svc

import (
	"Noviterra/server/app/file/filerpc/internal/config"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
)

type ServiceContext struct {
	Config                  config.Config
	FileValidate            *validate.FileValidate
	ArticleValidate         *validate.ArticleValidate
	IdentityValidate        *validate.IdentityValidate
	Ctxdata                 *ctxdata.CtxData
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	FileResponse            *response.FileResponse
	TypesConversion         *common.TypesConversion
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		FileValidate:            tool.fileValidate,
		ArticleValidate:         tool.articleValidate,
		IdentityValidate:        tool.identityValidate,
		Ctxdata:                 tool.ctxdata,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		FileResponse:            tool.fileResponse,
		TypesConversion:         tool.typesConversion,
	}
}

type toolCollection struct {
	fileValidate     *validate.FileValidate
	articleValidate  *validate.ArticleValidate
	identityValidate *validate.IdentityValidate
	ctxdata          *ctxdata.CtxData
	fileResponse     *response.FileResponse
	typesConversion  *common.TypesConversion
}

func initTool() toolCollection {
	identityValidate := validate.NewIdentityValidate()
	articleValidate := validate.NewArticleValidate(identityValidate)
	fileValidate := validate.NewFileValidate()
	cd := ctxdata.NewCtxData()
	fileResponse := response.NewFileResponse()
	typesConversion := common.NewTypesConversion()

	return toolCollection{
		fileValidate:     fileValidate,
		articleValidate:  articleValidate,
		identityValidate: identityValidate,
		ctxdata:          cd,
		fileResponse:     fileResponse,
		typesConversion:  typesConversion,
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
