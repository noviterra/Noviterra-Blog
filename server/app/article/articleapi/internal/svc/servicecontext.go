// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"

	"Noviterra/server/app/article/articleapi/internal/config"
	"Noviterra/server/app/article/articlerpc/articleservice"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/notice/noticerpc/noticeservice"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

type ArticleModel interface {
	DeleteArticle(ctx context.Context, in *articlerpc.DeleteArticleRequest,
		opts ...grpc.CallOption) (*articlerpc.Response, error)
	GetArchive(ctx context.Context, in *articlerpc.GetArchiveRequest,
		opts ...grpc.CallOption) (*articlerpc.GetArchiveResponse, error)
	GetArticleDetail(ctx context.Context, in *articlerpc.GetArticleDetailRequest,
		opts ...grpc.CallOption) (*articlerpc.GetArticleDetailResponse, error)
	GetArticleList(ctx context.Context, in *articlerpc.GetArticleListRequest,
		opts ...grpc.CallOption) (*articlerpc.GetArticleListResponse, error)
	GetUserArticleList(ctx context.Context, in *articlerpc.GetUserArticleListRequest,
		opts ...grpc.CallOption) (*articlerpc.GetArticleListResponse, error)
	GetUserLikeArticleList(ctx context.Context, in *articlerpc.GetUserLikeCollectArticleListRequest,
		opts ...grpc.CallOption) (*articlerpc.GetArticleListResponse, error)
	PublishArticle(ctx context.Context, in *articlerpc.PublishArticleRequest,
		opts ...grpc.CallOption) (*articlerpc.PublishArticleResponse, error)
	SearchArticle(ctx context.Context, in *articlerpc.SearchArticleRequest,
		opts ...grpc.CallOption) (*articlerpc.SearchArticleResponse, error)
	UpdateArticle(ctx context.Context, in *articlerpc.UpdateArticleRequest,
		opts ...grpc.CallOption) (*articlerpc.Response, error)
}

type NoticeModel interface {
	SendArticleInfoToSubscriber(ctx context.Context, in *noticerpc.SendArticleInfoToSubscribeRequest,
		opts ...grpc.CallOption) (*noticerpc.Response, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type ServiceContext struct {
	JwtAuth                 rest.Middleware
	OptionalJwtAuth         rest.Middleware
	BrowseArticle           rest.Middleware
	Config                  config.Config
	ArticleModel            ArticleModel
	NoticeModel             NoticeModel
	CtxData                 CtxData
	AuthMiddleware          *middleware.AuthMiddleware
	ServiceTokenInterceptor ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	rpc := initRPC(c)
	store := initStore(c, tool)
	aspect := initAspect(c, tool, store)

	return &ServiceContext{
		JwtAuth:                 aspect.authMiddleware.JwtAuthMiddleware(),
		OptionalJwtAuth:         aspect.authMiddleware.OptionalJwtAuthMiddleware(),
		BrowseArticle:           aspect.browseMiddleware.BrowseMiddleware(),
		Config:                  c,
		ArticleModel:            rpc.ArticleModel,
		NoticeModel:             rpc.NoticeModel,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		CtxData:                 tool.ctxdata,
		AuthMiddleware:          aspect.authMiddleware,
	}
}

// rpc服务类
type rpcCollection struct {
	ArticleModel ArticleModel
	NoticeModel  NoticeModel
}

func initRPC(c config.Config) rpcCollection {
	// article rpc服务
	articleService := articleservice.NewArticleService(zrpc.MustNewClient(c.ArticleRPC))
	noticeService := noticeservice.NewNoticeService(zrpc.MustNewClient(c.NoticeRPC))

	return rpcCollection{
		ArticleModel: articleService,
		NoticeModel:  noticeService,
	}
}

// 工具类
type toolCollection struct {
	ctxdata         *ctxdata.CtxData
	articleValidate *validate.ArticleValidate
	typesConversion *common.TypesConversion
}

func initTool() toolCollection {
	// 上下文存储操作
	cd := ctxdata.NewCtxData()

	// 文章校验器
	identityValidate := validate.NewIdentityValidate()
	articleValidate := validate.NewArticleValidate(identityValidate)
	typesConversion := common.NewTypesConversion()

	return toolCollection{
		ctxdata:         cd,
		articleValidate: articleValidate,
		typesConversion: typesConversion,
	}
}

// 存储类
type storeCollection struct {
	identityRepository *repo.IdentityRepository
	commentCache       *cache.CommentCache
	articleRepository  *repo.ArticleRepository
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	// 存储配置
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
	// 构建存储实例
	identityRepo := repo.NewIdentityRespository(repositoryConfig, "identity")
	commentCache := cache.NewCommentCache(cacheConfig, tool.typesConversion)
	articleRepository := repo.NewArticleRepository(repositoryConfig, "article")

	return storeCollection{
		identityRepository: identityRepo,
		commentCache:       commentCache,
		articleRepository:  articleRepository,
	}
}

// 请求拦截类
type aspectCollection struct {
	authMiddleware          *middleware.AuthMiddleware
	serviceTokenInterceptor ServiceTokenInterceptor
	browseMiddleware        *middleware.BrowseMiddleware
}

func initAspect(c config.Config, tool toolCollection, store storeCollection) aspectCollection {
	interceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}
	jwtConfig := jwtauth.AuthenticationConfig{
		AccessSecret:  c.JWT.AccessSecret,
		AccessExpire:  c.JWT.AccessExpire,
		RefreshSecret: c.JWT.RefreshSecret,
		RefreshExpire: c.JWT.RefreshExpire,
	}
	jwtAuth := jwtauth.NewAuthentication(jwtConfig)

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata, interceptorConfig)
	authMiddleware := middleware.NewAuthMiddleware(jwtAuth, store.identityRepository, tool.ctxdata)
	browseMiddleware := middleware.NewBrowseMiddleware(store.commentCache, store.articleRepository, tool.articleValidate)

	return aspectCollection{
		authMiddleware:          authMiddleware,
		serviceTokenInterceptor: serviceTokenInterceptor,
		browseMiddleware:        browseMiddleware,
	}
}
