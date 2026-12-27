package svc

import (
	"context"
	"fmt"

	"Noviterra/server/app/comment/commentrpc/internal/config"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/infra/snowflake"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/repo"
	"Noviterra/server/pkg/worker"
)

type CommentCache interface {
	Collect(ctx context.Context, articleID int64, userID string) (bool, int64, error)
	DelTopComment(ctx context.Context, address int64) error
	DelTreeComment(ctx context.Context, rootID int64) error
	GetCollectCount(ctx context.Context, articleID int64) (int64, error)
	GetLikeCount(ctx context.Context, articleID int64) (int64, error)
	GetTopComment(ctx context.Context, address int64) ([]model.TopCommentNode, bool, error)
	GetTreeComment(ctx context.Context, rootID int64) ([]model.CommentNode, bool, error)
	IsCollect(ctx context.Context, articleID int64, userID string) (bool, error)
	IsLiked(ctx context.Context, articleID int64, userID string) (bool, error)
	Like(ctx context.Context, articleID int64, userID string) (bool, int64, error)
	PushSyncEvent(ctx context.Context, event model.SyncEvent) error
	SetTopComment(ctx context.Context, address int64, comments []model.TopCommentNode) error
	SetTreeComment(ctx context.Context, rootID int64, comments []model.CommentNode) error
	Uncollect(ctx context.Context, articleID int64, userID string) (bool, int64, error)
	Unlike(ctx context.Context, articleID int64, userID string) (bool, int64, error)
}

type CommentRepository interface {
	DeleteComment(ctx context.Context, commentID int64) (address int64, rootID int64, changed bool, err error)
	FirstLoadTopComment(ctx context.Context, address int64) ([]model.TopCommentNode, error)
	GetArticleViewCounts(ctx context.Context, articleID int64) (int64, error)
	InsertComment(ctx context.Context, comment *model.ArticleComment) (int64, error)
	ListCommentsAdmin(ctx context.Context, page int, pageSize int) ([]model.ArticleComment, int64, error)
	OpenComment(ctx context.Context, commentID int64) ([]model.CommentNode, error)
}

type UserRepository interface {
	GetUserInfoInComment(ctx context.Context, userIDs []string) (map[string]model.CommentSpeaker, error)
	GetUserRole(ctx context.Context, id string) (int, error)
}

type CommentResponse interface {
	FailCommentResponse(resp *commentrpc.CommentResponse,
		msg string, status int32, code int64) (*commentrpc.CommentResponse, error)
	FailCommentResponseWithErr(resp *commentrpc.CommentResponse, err error) (*commentrpc.CommentResponse, error)
	FailGetArticleInteractionResponse(resp *commentrpc.GetArticleInteractionResponse,
		msg string, status int32, code int64) (*commentrpc.GetArticleInteractionResponse, error)
	FailGetArticleInteractionResponseWithErr(resp *commentrpc.GetArticleInteractionResponse,
		err error) (*commentrpc.GetArticleInteractionResponse, error)
	FailGetTopCommentResponse(resp *commentrpc.GetTopCommentResponse,
		msg string, status int32, code int64) (*commentrpc.GetTopCommentResponse, error)
	FailGetTopCommentResponseWithErr(resp *commentrpc.GetTopCommentResponse,
		err error) (*commentrpc.GetTopCommentResponse, error)
	FailGetTreeResponse(resp *commentrpc.GetTreeCommentResponse,
		msg string, status int32, code int64) (*commentrpc.GetTreeCommentResponse, error)
	FailGetTreeResponseWithErr(resp *commentrpc.GetTreeCommentResponse,
		err error) (*commentrpc.GetTreeCommentResponse, error)
	FailResponse(resp *commentrpc.Response, msg string, status int32, code int64) (*commentrpc.Response, error)
	FailResponseWithErr(resp *commentrpc.Response, err error) (*commentrpc.Response, error)
	SuccessCommentResponse(resp *commentrpc.CommentResponse,
		commentID int64) (*commentrpc.CommentResponse, error)
	SuccessGetArticleInteractionResponse(resp *commentrpc.GetArticleInteractionResponse,
		logined bool, data *commentrpc.ArticleInteraction) (*commentrpc.GetArticleInteractionResponse, error)
	SuccessGetArticleListInteraction(resp *commentrpc.GetArticleListInteractionResponse,
		logined bool, datas []*commentrpc.ArticleInteraction) (*commentrpc.GetArticleListInteractionResponse, error)
	SuccessGetTopCommentResponse(resp *commentrpc.GetTopCommentResponse,
		topComments []model.TopCommentNode, speakers map[string]model.CommentSpeaker, loginStatus bool) (*commentrpc.GetTopCommentResponse, error)
	SuccessGetTopCommentResponseDataNil(resp *commentrpc.GetTopCommentResponse) (*commentrpc.GetTopCommentResponse, error)
	SuccessGetTreeResponse(resp *commentrpc.GetTreeCommentResponse,
		comments []model.CommentNode, speakers map[string]model.CommentSpeaker, loginStatus bool) (*commentrpc.GetTreeCommentResponse, error)
	SuccessResponse(resp *commentrpc.Response, msg string) (*commentrpc.Response, error)
	SuccessTreeResponseNoData(resp *commentrpc.GetTreeCommentResponse) (*commentrpc.GetTreeCommentResponse, error)
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserLoginStatus(ctx context.Context) bool
}

type Snowflake interface {
	GenerateSnowFlakeID() int64
}

type ServiceContext struct {
	Config                  config.Config
	CommentCache            CommentCache
	CommentRepository       CommentRepository
	UserRepository          UserRepository
	CommentResponse         CommentResponse
	CtxData                 CtxData
	Snowflake               Snowflake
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
		Snowflake:               tool.snowflake,
		ServiceTokenInterceptor: aspect.serviceTokenInterceptor,
		LikeSyncWorker:          workers.likeSyncWorker,
		CollectSyncWorker:       workers.collectSyncWorker,
		ViewSyncWorker:          workers.viewSyncWorker,
	}
}

type storeCollection struct {
	commentCache      *cache.CommentCache
	commentRepository *repo.CommentRepository
	userRepository    UserRepository
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	cacheConfig := cache.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	}
	repositoryConfig := repo.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}

	commentCache := cache.NewCommentCache(cacheConfig, tool.typeConversion)
	if err := commentCache.LoadScripts(context.Background()); err != nil {
		panic(fmt.Errorf("评论缓存Lua脚本加载失败：%w", err))
	}
	commentRepository := repo.NewCommentRepository(repositoryConfig, "comment", tool.commonUtils)
	userRepository := repo.NewUserRepository(repositoryConfig, "user")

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
	commentResponse CommentResponse
	ctxdata         *ctxdata.CtxData
	commonUtils     *common.CommonUtils
	snowflake       Snowflake
	typeConversion  *common.TypesConversion
}

func initTool() toolCollection {
	commentResponse := response.NewCommentResponse()
	cd := ctxdata.NewCtxData()
	commonUtils := common.NewCommonUtils()
	typeConversion := common.NewTypesConversion()
	sf, err := snowflake.NewSnowFlake(1)
	if err != nil {
		panic(fmt.Errorf("雪花ID生成器初始化失败！%w", err))
	}

	return toolCollection{
		commentResponse: commentResponse,
		ctxdata:         cd,
		commonUtils:     commonUtils,
		snowflake:       sf,
		typeConversion:  typeConversion,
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
