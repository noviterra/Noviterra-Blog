package svc

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/security/bcryptinfo"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/identity/config"
	"Noviterra/server/rpc/identity/types/identityrpc"
)

type IdentityRepository interface {
	GetUserRole(context.Context, string) (int, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CheckIDExists(ctx context.Context, id string) (bool, error)
	GetUserAccountStatus(ctx context.Context, id string) (int, error)
	GetUserEmailByID(ctx context.Context, id string) (string, error)
	GetUserIDByEmail(ctx context.Context, email string) (string, error)
	GetUserPasswordByID(ctx context.Context, id string) (string, error)
	InsertUserToken(ctx context.Context, userToken model.UserRefreshToken) error
	InsertUsersAccount(ctx context.Context, userAccount model.UserAccount, userInfo model.UserInfo) error
	RevokeAllUserTokens(ctx context.Context, id string) error
	RevokeUserToken(ctx context.Context, id string, token string) error
	RotateUserToken(ctx context.Context, oldToken string, userToken model.UserRefreshToken) (bool, error)
	UpdateUsersAccount(ctx context.Context, userAccount model.UserAccount) error
}

type NoticeCache interface {
	DeleteVerificationCode(ctx context.Context, email string, t string) error
	GetVerificationCode(ctx context.Context, email string, t string) (string, error)
}

type Authentication interface {
	GenerateDoubleToken(id string) (string, string, error)
	ParseAccessToken(tokenStr string) (*jwtauth.UserClaims, error)
	ParseRefreshToken(tokenStr string) (*jwtauth.UserClaims, error)
	ReturnRefreshTokenExpire() int64
}

type Crypt interface {
	CheckPasswords(password string, hashPwd string) (bool, error)
	HashPassword(password string) (string, error)
}

type Ctxdata interface {
	StoreUserIDInContext(context.Context, string) context.Context
	GetUserIDFromContext(ctx context.Context) string
}

type IdentityResponse interface {
	FailGenerateTokenResponse(resp *identityrpc.GenerateTokenResponse,
		msg string, status int32, code int64) (*identityrpc.GenerateTokenResponse, error)
	FailRefreshAccessTokenResponse(resp *identityrpc.RefreshAccessTokenResponse,
		msg string, status int32, code int64) (*identityrpc.RefreshAccessTokenResponse, error)
	FailResponse(resp *identityrpc.Response,
		msg string, status int32, code int64) (*identityrpc.Response, error)
	SuccessGenerateTokenResponse(resp *identityrpc.GenerateTokenResponse,
		accessToken string, refreshToken string) (*identityrpc.GenerateTokenResponse, error)
	SuccessRefreshAccessTokenResponse(resp *identityrpc.RefreshAccessTokenResponse,
		accessToken string, refreshToken string) (*identityrpc.RefreshAccessTokenResponse, error)
	SuccessResponse(resp *identityrpc.Response, msg string) (*identityrpc.Response, error)
}

type ServiceContext struct {
	Config                  config.Config
	IdentityRepository      IdentityRepository
	NoticeCache             NoticeCache
	Authentication          Authentication
	Crypt                   Crypt
	Ctxdata                 Ctxdata
	IdentityResponse        IdentityResponse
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
		NoticeCache:             store.noticeCache,
		IdentityRepository:      store.identityRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	crypt            Crypt
	authentication   Authentication // utils中的jwt操作集合 解析、生成Token操作
	identityResponse IdentityResponse
	ctxdata          *ctxdata.CtxData
}

func initTool(c config.Config) toolCollection {
	// jwt配置
	authenticationConfig := c.JWT

	// jwt
	authentication := jwtauth.NewAuthentication(authenticationConfig)
	// 加密工具 bcrypt
	crypt := bcryptinfo.NewCrypt()
	// 认证模块响应封装
	identityResponse := response.NewIdentityResponse()
	// 上下文存储
	cd := ctxdata.NewCtxData()

	return toolCollection{
		crypt:            crypt,
		authentication:   authentication,
		identityResponse: identityResponse,
		ctxdata:          cd,
	}
}

type storeCollection struct {
	identityRepository IdentityRepository
	noticeCache        NoticeCache
}

func initStore(c config.Config) storeCollection {
	// 缓存配置
	cacheConfig := c.Cache

	// 数据库配置
	repositoryConfig := c.Repo

	// 认证模块缓存
	noticeCache := cache.NewNoticeCache(cacheConfig)
	// 认证模块数据库
	identityRespository := repo.NewIdentityRespository(repositoryConfig, "identity")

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
