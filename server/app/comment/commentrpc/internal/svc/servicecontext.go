package svc

import (
	"Noviterra/server/app/comment/commentrpc/internal/config"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/api/response"
	validate2 "Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/infra/snowflake"
	common2 "Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	cache2 "Noviterra/server/pkg/storage/cache"
	repo2 "Noviterra/server/pkg/storage/repo"
	"Noviterra/server/pkg/woker"
	"context"
	"fmt"
)

type ServiceContext struct {
	Config                  config.Config
	CommentCache            *cache2.CommentCache
	CommentRepository       *repo2.CommentRepository
	UserRepository          *repo2.UserRepository
	CommentResponse         *response.CommentResponse
	CtxData                 *ctxdata.CtxData
	CommentValidate         *validate2.CommentValidate
	ArticleValidate         *validate2.ArticleValidate
	Snowfake                *snowflake.SnowFlake
	DataDeduplication       *common2.DataDeduplication
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
	CommentWoker            *woker.LikeSyncWoker
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c, tool)
	aspect := initAspect(c, tool)
	woke := initWoke(store)
	woke.commentWoker.Start(context.Background())

	return &ServiceContext{
		Config:                  c,
		CommentCache:            store.commentCache,
		CommentRepository:       store.commentRepository,
		UserRepository:          store.userRepository,
		CtxData:                 tool.ctxdata,
		CommentResponse:         tool.commentResponse,
		CommentValidate:         tool.commentValidate,
		ArticleValidate:         tool.articleValidate,
		Snowfake:                tool.snowfake,
		DataDeduplication:       tool.dataDeduplication,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		CommentWoker:            woke.commentWoker,
	}
}

type storeCollection struct {
	commentCache      *cache2.CommentCache
	commentRepository *repo2.CommentRepository
	userRepository    *repo2.UserRepository
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	cacheConfig := cache2.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}
	repositoryConfig := repo2.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}

	commentCache := cache2.NewCommentCache(cacheConfig, tool.typeConversion)
	if err := commentCache.LoadScripts(context.Background()); err != nil {
		panic(fmt.Errorf("评论缓存Lua脚本加载失败：%w", err))
	}
	commentRepository := repo2.NewCommentRepository(repositoryConfig, "comment", tool.commonUtils)
	userRepository := repo2.NewUserRepository(repositoryConfig, "user")

	return storeCollection{
		commentCache:      commentCache,
		commentRepository: commentRepository,
		userRepository:    userRepository,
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

type toolCollection struct {
	commentResponse   *response.CommentResponse
	ctxdata           *ctxdata.CtxData
	commentValidate   *validate2.CommentValidate
	commonUtils       *common2.CommonUtils
	articleValidate   *validate2.ArticleValidate
	snowfake          *snowflake.SnowFlake
	typeConversion    *common2.TypesConversion
	dataDeduplication *common2.DataDeduplication
}

func initTool() toolCollection {
	commentResponse := response.NewCommentResponse()
	cd := ctxdata.NewCtxData()
	commonUtils := common2.NewCommonUtils()
	identityValidate := validate2.NewIdentityValidate()
	articleValidate := validate2.NewArticleValidate(identityValidate)
	commentValidate := validate2.NewCommentValidate(articleValidate, articleValidate)
	typeConversion := common2.NewTypesConversion()
	dataDeduplication := common2.NewDataDeduplication()
	sf, err := snowflake.NewSnowFlake(1)
	if err != nil {
		panic(fmt.Errorf("雪花ID生成器初始化失败！%w", err))
	}

	return toolCollection{
		commentResponse:   commentResponse,
		ctxdata:           cd,
		commentValidate:   commentValidate,
		commonUtils:       commonUtils,
		snowfake:          sf,
		typeConversion:    typeConversion,
		dataDeduplication: dataDeduplication,
		articleValidate:   articleValidate,
	}
}

type wokeCollection struct {
	commentWoker *woker.LikeSyncWoker
}

func initWoke(store storeCollection) wokeCollection {
	commentWoker := woker.NewLikeSyncWoker(store.commentCache, store.commentRepository)

	return wokeCollection{
		commentWoker: commentWoker,
	}
}
