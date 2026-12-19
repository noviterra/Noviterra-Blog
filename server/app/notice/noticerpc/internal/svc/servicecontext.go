package svc

import (
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/notice/noticerpc/internal/config"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/infra/email"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	cache2 "Noviterra/server/pkg/storage/cache"
	repo2 "Noviterra/server/pkg/storage/repo"
)

type ServiceContext struct {
	Config                  config.Config
	NoticeResponse          *response.NoticeResponse
	EmailSender             *email.EmailSender
	CommonUtils             *common.CommonUtils
	CtxData                 *ctxdata.CtxData
	NoticeValidate          *validate.NoticeValidate
	IdentityRepository      *repo2.IdentityRepository
	NoticeCache             *cache2.NoticeCache
	NoticeRepository        *repo2.NoticeRepository
	SiteRepository          *repo2.SiteRepository
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool(c)
	store := initStore(c)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		NoticeResponse:          tool.noticeResponse,
		EmailSender:             tool.emailSender,
		CommonUtils:             tool.commonUtils,
		CtxData:                 tool.ctxdata,
		NoticeValidate:          tool.noticeValidate,
		IdentityRepository:      store.identityRepository,
		NoticeCache:             store.noticeCache,
		NoticeRepository:        store.noticeRepository,
		SiteRepository:          store.siteRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	noticeResponse *response.NoticeResponse
	emailSender    *email.EmailSender
	commonUtils    *common.CommonUtils
	ctxdata        *ctxdata.CtxData
	noticeValidate *validate.NoticeValidate
}

func initTool(c config.Config) toolCollection {
	emailSenderConfig := email.EmailConfig{
		Host:     c.Smtp.Host,
		Port:     c.Smtp.Port,
		User:     c.Smtp.User,
		Password: c.Smtp.Password,
		From:     c.Smtp.From,
	}

	noticeResponse := response.NewNoticeResponse()
	emailSender := email.NewEmailSender(emailSenderConfig)
	commonUtils := common.NewCommonUtils()
	cd := ctxdata.NewCtxData()
	noticeValidate := validate.NewNoticeValidate()

	return toolCollection{
		noticeResponse: noticeResponse,
		emailSender:    emailSender,
		commonUtils:    commonUtils,
		ctxdata:        cd,
		noticeValidate: noticeValidate,
	}
}

type storeCollection struct {
	identityRepository *repo2.IdentityRepository
	noticeCache        *cache2.NoticeCache
	noticeRepository   *repo2.NoticeRepository
	siteRepository     *repo2.SiteRepository
}

func initStore(c config.Config) storeCollection {
	repositoryConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	cacheConfig := cache2.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}

	identityRepository := repo2.NewIdentityRespository(repositoryConfig, "identity")
	noticeCache := cache2.NewNoticeCache(cacheConfig)
	noticeRepository := repo2.NewNoticeRepository(repositoryConfig, "notice")
	siteRepository := repo2.NewSiteRepository(repositoryConfig, "site")

	return storeCollection{
		identityRepository: identityRepository,
		noticeCache:        noticeCache,
		noticeRepository:   noticeRepository,
		siteRepository:     siteRepository,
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
