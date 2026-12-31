package svc

import (
	"context"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/model"
	"Noviterra/server/app/notice/noticerpc/internal/config"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/infra/email"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
)

type NoticeResponse interface {
	FailGetAllNoticeResponse(resp *noticerpc.GetAllNoticeResponse,
		msg string, status int32, code int64) (*noticerpc.GetAllNoticeResponse, error)
	FailGetNoticeResponse(resp *noticerpc.GetNoticeResponse,
		msg string, status int32, code int64) (*noticerpc.GetNoticeResponse, error)
	FailResponse(resp *noticerpc.Response, msg string, status int32, code int64) (*noticerpc.Response, error)
	FailResponseWithErr(resp *noticerpc.Response, err error) (*noticerpc.Response, error)
	SuccessGetAllNoticeResponse(resp *noticerpc.GetAllNoticeResponse,
		msg string, dtos []model.NoticeAdminDTO, total int64) (*noticerpc.GetAllNoticeResponse, error)
	SuccessGetNoticeResponse(resp *noticerpc.GetNoticeResponse,
		dtos []model.NoticeLookDTO, total int64) (*noticerpc.GetNoticeResponse, error)
	SuccessResponse(resp *noticerpc.Response, msg string) (*noticerpc.Response, error)
}

type EmailSender interface {
	SendTextEmails(to []string, subject string, body string) error
	TextEmailEditor(verificationCode string, t string) (string, string)
	TextFriendLinkEmail(link string, t string) (string, string)
	TextPublishArticleTemplate(title string, information string) (string, string)
	TextSubscribeTemplate(t string) (string, string)
}

type CommonUtils interface {
	GenerateVerificationCode() (string, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}

type IdentityRepository interface {
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	GetUserEmailByID(ctx context.Context, id string) (string, error)
	GetUserRole(ctx context.Context, id string) (int, error)
}

type NoticeCache interface {
	LimitVerificationCode(ctx context.Context, email string) (bool, error)
	StoreVerificationCode(ctx context.Context, email string, t string, verificationCode string) error
}

type NoticeRepository interface {
	DeleteNoticeInfo(ctx context.Context, id int64, deleter string) (bool, error)
	GetAllNoticeInfo(ctx context.Context) ([]model.NoticeAdminDTO, int64, error)
	GetNoticeInfo(ctx context.Context, page, pageSize int) ([]model.NoticeLookDTO, int64, error)
	PublishNoticeInfo(ctx context.Context, notice model.Notices) error
}

type SiteRepository interface {
	ListSubscriptionEmails(ctx context.Context) ([]string, error)
}

type ServiceContext struct {
	Config                  config.Config
	NoticeResponse          NoticeResponse
	EmailSender             EmailSender
	CommonUtils             CommonUtils
	CtxData                 CtxData
	IdentityRepository      IdentityRepository
	NoticeCache             NoticeCache
	NoticeRepository        NoticeRepository
	SiteRepository          SiteRepository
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
		IdentityRepository:      store.identityRepository,
		NoticeCache:             store.noticeCache,
		NoticeRepository:        store.noticeRepository,
		SiteRepository:          store.siteRepository,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	noticeResponse NoticeResponse
	emailSender    EmailSender
	commonUtils    CommonUtils
	ctxdata        *ctxdata.CtxData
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

	return toolCollection{
		noticeResponse: noticeResponse,
		emailSender:    emailSender,
		commonUtils:    commonUtils,
		ctxdata:        cd,
	}
}

type storeCollection struct {
	identityRepository IdentityRepository
	noticeCache        NoticeCache
	noticeRepository   NoticeRepository
	siteRepository     SiteRepository
}

func initStore(c config.Config) storeCollection {
	repositoryConfig := repo.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	cacheConfig := cache.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}

	identityRepository := repo.NewIdentityRespository(repositoryConfig, "identity")
	noticeCache := cache.NewNoticeCache(cacheConfig)
	noticeRepository := repo.NewNoticeRepository(repositoryConfig, "notice")
	siteRepository := repo.NewSiteRepository(repositoryConfig, "site")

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
