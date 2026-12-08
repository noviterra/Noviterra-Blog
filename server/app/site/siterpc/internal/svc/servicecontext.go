package svc

import (
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/site/siterpc/internal/config"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/ctxdata"
	repo2 "Noviterra/server/pkg/storage/repo"
)

type ServiceContext struct {
	Config                  config.Config
	CtxData                 *ctxdata.CtxData
	SiteValidate            *validate.SiteValidate
	SiteResponse            *response.SiteResponse
	SiteRepository          *repo2.SiteRepository
	IdentityRepository      *repo2.IdentityRepository
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		CtxData:                 tool.ctxdata,
		SiteValidate:            tool.siteValidate,
		SiteResponse:            tool.siteResponse,
		SiteRepository:          store.siteRepository,
		IdentityRepository:      store.identityRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	ctxdata      *ctxdata.CtxData
	siteValidate *validate.SiteValidate
	siteResponse *response.SiteResponse
}

func initTool() toolCollection {
	cd := ctxdata.NewCtxData()
	siteValidate := validate.NewSiteValidate()
	siteResponse := response.NewSiteResponse()

	return toolCollection{
		ctxdata:      cd,
		siteValidate: siteValidate,
		siteResponse: siteResponse,
	}
}

type storeCollection struct {
	siteRepository     *repo2.SiteRepository
	identityRepository *repo2.IdentityRepository
}

func initStore(c config.Config) storeCollection {
	repositoryConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}

	siteRepository := repo2.NewSiteRepository(repositoryConfig, "site")
	identityRepository := repo2.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollection{
		siteRepository:     siteRepository,
		identityRepository: identityRepository,
	}
}

type aspectCollection struct {
	serviceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
