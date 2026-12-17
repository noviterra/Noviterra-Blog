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
	"Noviterra/server/pkg/worker"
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
	LikeSyncWorker          *worker.LikeSyncWorker
	CollectSyncWorker       *worker.CollectSyncWorker
	ViewSyncWorker          *worker.ViewSyncWorker
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c, tool)
	aspect := initAspect(c, tool)
	workers := initWokers(store)

	workers.likeSyncWorker.Start(context.Background())
	workers.collectSyncWorker.Start(context.Background())
	workers.viewSyncWorker.Start(context.Background())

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
		LikeSyncWorker:          workers.likeSyncWorker,
		CollectSyncWorker:       workers.collectSyncWorker,
		ViewSyncWorker:          workers.viewSyncWorker,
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

type workerCollection struct {
	likeSyncWorker    *worker.LikeSyncWorker
	collectSyncWorker *worker.CollectSyncWorker
	viewSyncWorker    *worker.ViewSyncWorker
}

func initWokers(store storeCollection) workerCollection {
	return workerCollection{
		likeSyncWorker: worker.NewLikeSyncWorker(
			store.commentCache,
			store.commentRepository,
		),
		collectSyncWorker: worker.NewCollectSyncWorker(
			store.commentCache,
			store.commentRepository,
		),
		viewSyncWorker: worker.NewViewSyncWorker(
			store.commentCache,
			store.commentRepository,
		),
	}
}
