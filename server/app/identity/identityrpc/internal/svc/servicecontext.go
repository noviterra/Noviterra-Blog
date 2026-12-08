package svc

import (
	"Noviterra/server/app/identity/identityrpc/internal/config"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/security/bcryptinfo"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	cache2 "Noviterra/server/pkg/storage/cache"
	repo2 "Noviterra/server/pkg/storage/repo"
)

type ServiceContext struct {
	Config                  config.Config
	IdentityRepository      *repo2.IdentityRepository
	NoticeCache             *cache2.NoticeCache
	Authentication          *jwtauth.Authentication
	Crypt                   *bcryptinfo.Crypt
	Ctxdata                 *ctxdata.CtxData
	IdentityValidate        *validate.IdentityValidate
	IdentityResponse        *response.IdentityResponse
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool(c)
	store := initStore(c)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		Crypt:                   tool.crypt,
		Authentication:          tool.authentication,
		IdentityResponse:        tool.identityResponse,
		Ctxdata:                 tool.ctxdata,
		IdentityValidate:        tool.identityValidate,
		NoticeCache:             store.noticeCache,
		IdentityRepository:      store.identityRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	crypt            *bcryptinfo.Crypt
	authentication   *jwtauth.Authentication // utils中的jwt操作集合 解析、生成Token操作
	identityResponse *response.IdentityResponse
	ctxdata          *ctxdata.CtxData
	identityValidate *validate.IdentityValidate
}

func initTool(c config.Config) toolCollection {
	// jwt配置
	authenticationConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}

	// jwt
	authentication := jwtauth.NewAuthentication(authenticationConfig)
	// 加密工具 bcrypt
	crypt := bcryptinfo.NewCrypt()
	// 认证模块响应封装
	identityResponse := response.NewIdentityResponse()
	// 上下文存储
	cd := ctxdata.NewCtxData()
	// 校验器
	identityValidate := validate.NewIdentityValidate()

	return toolCollection{
		crypt:            crypt,
		authentication:   authentication,
		identityResponse: identityResponse,
		ctxdata:          cd,
		identityValidate: identityValidate,
	}
}

type storeCollection struct {
	identityRepository *repo2.IdentityRepository
	noticeCache        *cache2.NoticeCache
}

func initStore(c config.Config) storeCollection {
	// 缓存配置
	cacheConfig := cache2.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}

	// 数据库配置
	repositoryConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}

	// 认证模块缓存
	noticeCache := cache2.NewNoticeCache(cacheConfig)
	// 认证模块数据库
	identityRespository := repo2.NewIdentityRespository(repositoryConfig, "identity")

	return storeCollection{
		identityRepository: identityRespository,
		noticeCache:        noticeCache,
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
