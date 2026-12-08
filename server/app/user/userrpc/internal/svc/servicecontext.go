package svc

import (
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/user/userrpc/internal/config"
	"Noviterra/server/pkg/api/response"
	validate2 "Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/infra/email"
	"Noviterra/server/pkg/security/bcryptinfo"
	"Noviterra/server/pkg/security/jwtauth"
	common2 "Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	cache2 "Noviterra/server/pkg/storage/cache"
	repo2 "Noviterra/server/pkg/storage/repo"
)

type ServiceContext struct {
	Config                  config.Config
	EmailSender             *email.EmailSender
	CommonUtils             *common2.CommonUtils
	Crypt                   *bcryptinfo.Crypt
	UserResponse            *response.UserResponse
	IdentityValidate        *validate2.IdentityValidate
	UserCache               *cache2.UserCache
	UserRepository          *repo2.UserRepository
	IdentityRepository      *repo2.IdentityRepository
	UserValidate            *validate2.UserValidate
	ArticleValidate         *validate2.ArticleValidate
	Ctxdata                 *ctxdata.CtxData
	NoticeCache             *cache2.NoticeCache
	Authentication          *jwtauth.Authentication
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool(c)
	aspect := initAspect(c, tool)
	store := initStore(c, tool)

	return &ServiceContext{
		Config: c,

		EmailSender:             tool.emailSender,
		CommonUtils:             tool.commonUtils,
		Crypt:                   tool.crypt,
		UserResponse:            tool.UserResponse,
		IdentityValidate:        tool.identityValidate,
		UserValidate:            tool.userValidate,
		Ctxdata:                 tool.ctxdata,
		ArticleValidate:         tool.articleValidate,
		UserCache:               store.userCache,
		UserRepository:          store.userRepository,
		IdentityRepository:      store.identityRepository,
		NoticeCache:             store.noticeCache,
		Authentication:          aspect.Authentication,
		ServiceTokenInterceptor: aspect.ServiceTokenInterceptor,
	}
}

// 工具类
type toolCollection struct {
	emailSender      *email.EmailSender
	commonUtils      *common2.CommonUtils
	crypt            *bcryptinfo.Crypt
	UserResponse     *response.UserResponse
	identityValidate *validate2.IdentityValidate
	userValidate     *validate2.UserValidate
	ctxdata          *ctxdata.CtxData
	articleValidate  *validate2.ArticleValidate
	typeConversion   *common2.TypesConversion
}

func initTool(c config.Config) toolCollection {
	typeConversion := common2.NewTypesConversion()
	// 邮件发送器
	emailConfig := email.EmailConfig{
		Host:     c.Smtp.Host,
		Port:     c.Smtp.Port,
		Password: c.Smtp.Password,
		User:     c.Smtp.User,
		From:     c.Smtp.From,
	}
	emailSender := email.NewEmailSender(emailConfig)
	// 普通工具包 如随机数生产等
	commonUtils := common2.NewCommonUtils()
	// 加密工具
	crypt := bcryptinfo.NewCrypt()
	// 用户统一响应
	userResponse := response.NewUserResponse()
	// 校验器
	identityValidate := validate2.NewIdentityValidate()
	userValidate := validate2.NewUserValidate(identityValidate)
	articleValidate := validate2.NewArticleValidate(identityValidate)

	cd := ctxdata.NewCtxData()

	return toolCollection{
		emailSender:      emailSender,
		commonUtils:      commonUtils,
		crypt:            crypt,
		UserResponse:     userResponse,
		identityValidate: identityValidate,
		userValidate:     userValidate,
		ctxdata:          cd,
		articleValidate:  articleValidate,
		typeConversion:   typeConversion,
	}
}

// 存储类
type storeCollection struct {
	userCache          *cache2.UserCache
	userRepository     *repo2.UserRepository
	identityRepository *repo2.IdentityRepository
	noticeCache        *cache2.NoticeCache
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	// 数据库配置
	repoConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	// 缓存配置
	cacheConfig := cache2.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}

	// 用户数据库 认证数据库
	userRepo := repo2.NewUserRepository(repoConfig, "user")
	identityRepo := repo2.NewIdentityRespository(repoConfig, "identity")

	// 用户缓存 认证缓存
	userCache := cache2.NewUserCache(cacheConfig, tool.commonUtils, tool.typeConversion)
	noticeCache := cache2.NewNoticeCache(cacheConfig)

	return storeCollection{
		userCache:          userCache,
		userRepository:     userRepo,
		identityRepository: identityRepo,
		noticeCache:        noticeCache,
	}
}

// 切面类 请求拦截
type aspectCollection struct {
	Authentication          *jwtauth.Authentication
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	// JWT配置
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
	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, serviceTokenInterceptorConfig)

	return aspectCollection{
		Authentication:          authentication,
		ServiceTokenInterceptor: serviceTokenInterceptor,
	}
}
