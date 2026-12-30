package svc

import (
	"context"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/email"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/security/bcryptinfo"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/thirdparty/types/thirdparty"
	"Noviterra/server/rpc/user/config"
	"Noviterra/server/rpc/user/types/userrpc"
)

type Crypt interface {
	CheckPasswords(password string, hashPwd string) (bool, error)
	HashPassword(password string) (string, error)
}

type UserResponse interface {
	FailGetMoreUsersInfoResponse(resp *userrpc.GetMoreUsersInfoResponse,
		msg string, status int32, code int64) (*userrpc.GetMoreUsersInfoResponse, error)
	FailGetSelfInfoResponse(resp *userrpc.UserInfoResponse,
		msg string, status int32, code int64) (*userrpc.UserInfoResponse, error)
	FailResponse(resp *userrpc.Response, msg string, status int32, code int64) (*userrpc.Response, error)
	SuccessGetMoreUsersInfoResponse(resp *userrpc.GetMoreUsersInfoResponse,
		msg string, usersInfo []model.UserInfo, total int64) (*userrpc.GetMoreUsersInfoResponse, error)
	SuccessGetSelfInfoResponse(resp *userrpc.UserInfoResponse,
		msg string, data *model.UserInfo) (*userrpc.UserInfoResponse, error)
	SuccessResponse(resp *userrpc.Response, msg string) (*userrpc.Response, error)
}

type UserCache interface {
	DelUserInfo(ctx context.Context, id string) error
	HGetUserInfo(ctx context.Context, id string) (*model.UserInfo, error)
	HSetUserInfo(ctx context.Context, userInfo *model.UserInfo) error
}

type UserRepository interface {
	GetAllUsersInfo(size int, page int) ([]model.UserInfo, int64, error)
	GetUserInfoByID(id string) (*model.UserInfo, error)
	GetUserPassword(id string) (string, error)
	UpdateUsersInfo(userInfo model.UserInfo) error
}

type IdentityRepository interface {
	CheckIDExists(ctx context.Context, id string) (bool, error)
	GetUserEmailByID(ctx context.Context, id string) (string, error)
	GetUserRole(ctx context.Context, id string) (int, error)
	UpdateUsersAccount(ctx context.Context, userAccount model.UserAccount) error
	UpdateUsersStatus(ctx context.Context, account map[string]int) error
}

type Ctxdata interface {
	GetUserIDFromContext(ctx context.Context) string
}

type NoticeCache interface {
	GetVerificationCode(ctx context.Context, email string, t string) (string, error)
}

type LocationCache interface {
	GetUserLocation(context.Context, string) (cache.IPLocation, error)
}

type ServiceContext struct {
	ThirdpartyModel         thirdparty.ThirdpartyServiceClient
	LocationCache           LocationCache
	Config                  config.Config
	EmailSender             *email.EmailSender
	CommonUtils             *common.CommonUtils
	Crypt                   Crypt
	UserResponse            UserResponse
	UserCache               UserCache
	UserRepository          UserRepository
	IdentityRepository      IdentityRepository
	Ctxdata                 Ctxdata
	NoticeCache             NoticeCache
	Authentication          *jwtauth.Authentication
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config, clients *rpcclient.Connections) *ServiceContext {
	tool := initTool(c)
	aspect := initAspect(c, tool)
	store := initStore(c, tool)

	return &ServiceContext{
		ThirdpartyModel: thirdparty.NewThirdpartyServiceClient(clients.Dial(settings.Target("THIRDPARTY", 9009), 2800*time.Millisecond)),
		LocationCache:   cache.NewThirdpartCache(c.Cache),
		Config:          c,

		EmailSender:             tool.emailSender,
		CommonUtils:             tool.commonUtils,
		Crypt:                   tool.crypt,
		UserResponse:            tool.UserResponse,
		Ctxdata:                 tool.ctxdata,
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
	emailSender    *email.EmailSender
	commonUtils    *common.CommonUtils
	crypt          Crypt
	UserResponse   UserResponse
	ctxdata        *ctxdata.CtxData
	typeConversion *common.TypesConversion
}

func initTool(c config.Config) toolCollection {
	typeConversion := common.NewTypesConversion()
	// 邮件发送器
	emailConfig := c.Smtp
	emailSender := email.NewEmailSender(emailConfig)
	// 普通工具包 如随机数生产等
	commonUtils := common.NewCommonUtils()
	// 加密工具
	crypt := bcryptinfo.NewCrypt()
	// 用户统一响应
	userResponse := response.NewUserResponse()

	cd := ctxdata.NewCtxData()

	return toolCollection{
		emailSender:    emailSender,
		commonUtils:    commonUtils,
		crypt:          crypt,
		UserResponse:   userResponse,
		ctxdata:        cd,
		typeConversion: typeConversion,
	}
}

// 存储类
type storeCollection struct {
	userCache          UserCache
	userRepository     UserRepository
	identityRepository IdentityRepository
	noticeCache        NoticeCache
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	// 数据库配置
	repoConfig := c.Repo
	// 缓存配置
	cacheConfig := c.Cache

	// 用户数据库 认证数据库
	userRepo := repo.NewUserRepository(repoConfig, "user")
	identityRepo := repo.NewIdentityRespository(repoConfig, "identity")

	// 用户缓存 认证缓存
	userCache := cache.NewUserCache(cacheConfig, tool.commonUtils, tool.typeConversion)
	noticeCache := cache.NewNoticeCache(cacheConfig)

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
	authenticationConfig := c.JWT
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
