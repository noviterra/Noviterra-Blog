package svc

import (
	"context"
	"fmt"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/bloomfilter"
	"Noviterra/server/infrastructure/snowflake"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/agent/types/agentrpc"
	"Noviterra/server/rpc/article/config"
	"Noviterra/server/rpc/article/types/articlerpc"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"google.golang.org/grpc"
)

type SnowFlake interface {
	GenerateSnowFlakeID() int64
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}

type ArticleBloomFilter interface {
	AddArticle(data int64)
	IsExistArticle(data int64) bool
}

type ArticleResponse interface {
	FailGetArchiveResponse(resp *articlerpc.GetArchiveResponse,
		msg string, status int32, code int64) (*articlerpc.GetArchiveResponse, error)
	FailGetArticleDetailResponse(resp *articlerpc.GetArticleDetailResponse,
		msg string, status int32, code int64) (*articlerpc.GetArticleDetailResponse, error)
	FailGetArticleDetailResponseWithErr(resp *articlerpc.GetArticleDetailResponse,
		err error) (*articlerpc.GetArticleDetailResponse, error)
	FailGetArticleListResponse(resp *articlerpc.GetArticleListResponse,
		msg string, status int32, code int64) (*articlerpc.GetArticleListResponse, error)
	FailGetArticleListResponseWithErr(resp *articlerpc.GetArticleListResponse,
		err error) (*articlerpc.GetArticleListResponse, error)
	FailPublishArticleResponse(resp *articlerpc.PublishArticleResponse,
		msg string, status int32, code int64) (*articlerpc.PublishArticleResponse, error)
	FailResponse(resp *articlerpc.Response, msg string, status int32, code int64) (*articlerpc.Response, error)
	FailResponseWithErr(resp *articlerpc.Response, err error) (*articlerpc.Response, error)
	FailSearchArticleResponse(resp *articlerpc.SearchArticleResponse,
		msg string, status int32, code int64) (*articlerpc.SearchArticleResponse, error)
	FailSearchArticleResponseWithErr(resp *articlerpc.SearchArticleResponse,
		err error) (*articlerpc.SearchArticleResponse, error)
	SuccessGetArchiveResponse(resp *articlerpc.GetArchiveResponse,
		msg string, archives []model.ArticleArchive) (*articlerpc.GetArchiveResponse, error)
	SuccessGetArticleDetailResponse(resp *articlerpc.GetArticleDetailResponse,
		msg string, article *model.Article) (*articlerpc.GetArticleDetailResponse, error)
	SuccessGetArticleListResponse(resp *articlerpc.GetArticleListResponse,
		msg string, articles []model.ArticleList, totalCount int64) (*articlerpc.GetArticleListResponse, error)
	SuccessPublishArticleResponse(resp *articlerpc.PublishArticleResponse,
		msg string, articleID int64) (*articlerpc.PublishArticleResponse, error)
	SuccessResponse(resp *articlerpc.Response, msg string) (*articlerpc.Response, error)
	SuccessSearchArticleResponse(resp *articlerpc.SearchArticleResponse,
		msg string, articles []*articlerpc.ArticleList, totalCount int64) (*articlerpc.SearchArticleResponse, error)
}

type ArticleRepository interface {
	DeleteArticle(ctx context.Context, articleID int64, deleterID string) (bool, error)
	GetArchiveList(ctx context.Context) ([]model.ArticleArchive, error)
	GetArticleDetail(ctx context.Context, articleID int64) (*model.Article, error)
	GetArticleList(ctx context.Context, page int, pageSize int, category string,
		tag string, sortBy string) ([]model.ArticleList, int64, error)
	GetArticleListByArticleID(ctx context.Context, articleIDs []int64,
		page int, pageSize int) ([]model.ArticleList, int64, error)
	GetPublisherIDByArticleID(ctx context.Context, articleID int64) (string, error)
	GetUserPublishArticleList(ctx context.Context, page int,
		pageSize int, userID string) ([]model.ArticleList, int64, error)
	PublishArticle(ctx context.Context, article *model.ArticleInfo, stat *model.ArticleStat) error
	SearchArticle(ctx context.Context, like string, page int, pageSize int,
		category string, tag string, sortBy string) ([]model.ArticleList, int64, error)
	UpdateArticleInfo(ctx context.Context, articleID int64, article *model.UpdateArticle) (bool, error)
}

type ArticleCache interface {
	AddArticleToRank(ctx context.Context, articleID int64) error
	HGetArticle(ctx context.Context, articleID int64) (*model.Article, error)
}

type IdentityRepository interface {
	CheckIDExists(ctx context.Context, id string) (bool, error)
	GetUserRole(ctx context.Context, id string) (int, error)
}

type CommentCache interface {
	View(context.Context, int64) error
	GetUserLikeCollectArticleList(ctx context.Context, userID string, field string) ([]int64, error)
}

type AgentModel interface {
	SyncKnowledge(ctx context.Context, in *agentrpc.SyncKnowledgeRequest,
		opts ...grpc.CallOption) (*agentrpc.SyncKnowledgeResponse, error)
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	ServiceTokenInterceptor(secretToken string, skipToken string) grpc.UnaryServerInterceptor
}

type ServiceContext struct {
	NoticeModel             noticerpc.NoticeServiceClient
	Config                  config.Config
	CommonUtils             *common.CommonUtils
	SnowFlake               SnowFlake
	CtxData                 CtxData
	ArticleBloomFilter      ArticleBloomFilter
	ArticleResponse         ArticleResponse
	ArticleRepository       ArticleRepository
	ArticleCache            ArticleCache
	UserRepository          *repo.UserRepository
	IdentityRepository      IdentityRepository
	CommentCache            CommentCache
	AgentModel              AgentModel
	ServiceTokenInterceptor ServiceTokenInterceptor
}

func NewServiceContext(c config.Config, clients *rpcclient.Connections) *ServiceContext {
	tool := initTool()

	store := initStore(c, tool)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		NoticeModel:             noticerpc.NewNoticeServiceClient(clients.Dial(settings.Target("NOTICE", 9002), 5*time.Second)),
		Config:                  c,
		SnowFlake:               tool.snowFlake,
		CtxData:                 tool.ctxData,
		CommonUtils:             tool.commonUtils,
		ArticleResponse:         tool.articleResponse,
		ArticleBloomFilter:      tool.articleBloomFilter,
		UserRepository:          store.userRepository,
		ArticleRepository:       store.articleRepository,
		ArticleCache:            store.articleCache,
		IdentityRepository:      store.identityRepository,
		CommentCache:            store.commentCache,
		AgentModel:              agentrpc.NewAgentServiceClient(clients.Dial(settings.Target("AGENT", 9007), 10*time.Minute)),
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type toolCollection struct {
	commonUtils        *common.CommonUtils
	snowFlake          SnowFlake
	ctxData            *ctxdata.CtxData
	articleBloomFilter ArticleBloomFilter
	articleResponse    ArticleResponse
	typeConversion     *common.TypesConversion
}

func initTool() toolCollection {
	// 雪花ID生成器
	sf, err := snowflake.NewSnowFlake(1)
	if err != nil {
		panic(fmt.Errorf("雪花ID生成器初始化失败！%w", err))
	}

	// 工具插件
	cu := common.NewCommonUtils()

	// 上下文存储器 用于rpc层的身份校验
	cd := ctxdata.NewCtxData()

	typeConversion := common.NewTypesConversion()

	// 文章布隆过滤器
	articleBloomFilter, err := bloomfilter.NewArticleBloomFilter(bloomfilter.ArticleBloomFilterParam{N: 10000, P: 0.001}, typeConversion)
	if err != nil {
		panic(fmt.Errorf("布隆过滤器初始化失败！%w", err))
	}

	articleResponse := response.NewArticleResponse()

	return toolCollection{
		commonUtils:        cu,
		snowFlake:          sf,
		ctxData:            cd,
		articleBloomFilter: articleBloomFilter,
		articleResponse:    articleResponse,
	}
}

type storeCollection struct {
	articleRepository  ArticleRepository
	articleCache       ArticleCache
	userRepository     *repo.UserRepository
	identityRepository IdentityRepository
	commentCache       CommentCache
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	repositoryConfig := c.Repo

	cacheConfig := c.Cache

	userRepo := repo.NewUserRepository(repositoryConfig, "user")
	identityRepo := repo.NewIdentityRespository(repositoryConfig, "identity")
	articleRepo := repo.NewArticleRepository(repositoryConfig, "article")
	articleIDs, err := articleRepo.GetAllArticleIDs(context.Background())
	if err != nil {
		panic(fmt.Errorf("文章布隆过滤器预热失败：%w", err))
	}
	for _, articleID := range articleIDs {
		tool.articleBloomFilter.AddArticle(articleID)
	}

	articleCache := cache.NewArticleCache(cacheConfig, tool.typeConversion)
	commentCache := cache.NewCommentCache(cacheConfig, tool.typeConversion)

	return storeCollection{
		articleRepository:  articleRepo,
		articleCache:       articleCache,
		userRepository:     userRepo,
		identityRepository: identityRepo,
		commentCache:       commentCache,
	}
}

type aspectCollection struct {
	serviceTokenInterceptor ServiceTokenInterceptor
}

func initAspect(c config.Config, tool toolCollection) aspectCollection {
	serviceTokenInterceptorConfig := interceptor.ServiceTokenConfig{
		SecretToken: c.Interceptor.ServiceToken,
		SkipToken:   c.Interceptor.SkipToken,
	}

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxData, serviceTokenInterceptorConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
