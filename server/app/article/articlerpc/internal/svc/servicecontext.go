package svc

import (
	"Noviterra/server/app/agent/agentrpc/agentservice"
	"Noviterra/server/app/article/articlerpc/internal/config"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/api/response"
	validate2 "Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/infra/bloomfilter"
	"Noviterra/server/pkg/infra/snowflake"
	common2 "Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	cache2 "Noviterra/server/pkg/storage/cache"
	repo2 "Noviterra/server/pkg/storage/repo"
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config                  config.Config
	CommonUtils             *common2.CommonUtils
	SnowFlake               *snowflake.SnowFlake
	CtxData                 *ctxdata.CtxData
	ArticleBloomFilter      *bloomfilter.ArticleBloomFilter
	ArticleValidate         *validate2.ArticleValidate
	IdentityValidate        *validate2.IdentityValidate
	CommentValidate         *validate2.CommentValidate
	ArticleResponse         *response.ArticleResponse
	ArticleRepository       *repo2.ArticleRepository
	ArticleCache            *cache2.ArticleCache
	UserRepository          *repo2.UserRepository
	IdentityRepository      *repo2.IdentityRepository
	CommentCache            *cache2.CommentCache
	AgentModel              agentservice.AgentService
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	rpc := initRPC(c)
	store := initStore(c, tool)
	aspect := initAspect(c, tool)

	return &ServiceContext{
		Config:                  c,
		SnowFlake:               tool.snowFlake,
		CtxData:                 tool.ctxData,
		CommonUtils:             tool.commonUtils,
		ArticleResponse:         tool.articleResponse,
		ArticleBloomFilter:      tool.articleBloomFilter,
		ArticleValidate:         tool.articleValidate,
		IdentityValidate:        tool.identityValidate,
		CommentValidate:         tool.commentValidate,
		UserRepository:          store.userRepository,
		ArticleRepository:       store.articleRepository,
		ArticleCache:            store.articleCache,
		IdentityRepository:      store.identityRepository,
		CommentCache:            store.commentCache,
		AgentModel:              rpc.agentModel,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
	}
}

type rpcCollection struct {
	agentModel agentservice.AgentService
}

func initRPC(c config.Config) rpcCollection {
	return rpcCollection{
		agentModel: agentservice.NewAgentService(zrpc.MustNewClient(c.AgentRPC)),
	}
}

type toolCollection struct {
	commonUtils        *common2.CommonUtils
	snowFlake          *snowflake.SnowFlake
	ctxData            *ctxdata.CtxData
	articleBloomFilter *bloomfilter.ArticleBloomFilter
	articleResponse    *response.ArticleResponse
	articleValidate    *validate2.ArticleValidate
	identityValidate   *validate2.IdentityValidate
	typeConversion     *common2.TypesConversion
	commentValidate    *validate2.CommentValidate
}

func initTool() toolCollection {
	identityValidate := validate2.NewIdentityValidate()
	articleValidate := validate2.NewArticleValidate(identityValidate)
	commentValidate := validate2.NewCommentValidate(identityValidate, articleValidate)
	// 雪花ID生成器
	sf, err := snowflake.NewSnowFlake(1)
	if err != nil {
		panic(fmt.Errorf("雪花ID生成器初始化失败！%w", err))
	}

	// 工具插件
	cu := common2.NewCommonUtils()

	// 上下文存储器 用于rpc层的身份校验
	cd := ctxdata.NewCtxData()

	typeConversion := common2.NewTypesConversion()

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
		articleValidate:    articleValidate,
		identityValidate:   identityValidate,
		commentValidate:    commentValidate,
	}
}

type storeCollection struct {
	articleRepository  *repo2.ArticleRepository
	articleCache       *cache2.ArticleCache
	userRepository     *repo2.UserRepository
	identityRepository *repo2.IdentityRepository
	commentCache       *cache2.CommentCache
}

func initStore(c config.Config, tool toolCollection) storeCollection {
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

	userRepo := repo2.NewUserRepository(repositoryConfig, "user")
	identityRepo := repo2.NewIdentityRespository(repositoryConfig, "identity")
	articleRepo := repo2.NewArticleRepository(repositoryConfig, "article")
	articleIDs, err := articleRepo.GetAllArticleIDs(context.Background())
	if err != nil {
		panic(fmt.Errorf("文章布隆过滤器预热失败：%w", err))
	}
	for _, articleID := range articleIDs {
		tool.articleBloomFilter.AddArticle(articleID)
	}

	articleCache := cache2.NewArticleCache(cacheConfig, tool.typeConversion)
	commentCache := cache2.NewCommentCache(cacheConfig, tool.typeConversion)

	return storeCollection{
		articleRepository:  articleRepo,
		articleCache:       articleCache,
		userRepository:     userRepo,
		identityRepository: identityRepo,
		commentCache:       commentCache,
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

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxData, serviceTokenInterceptorConfig)

	return aspectCollection{
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}
