package svc

import (
	"context"
	"strings"
	"time"

	"Noviterra/server/app/agent/agentcore"
	"Noviterra/server/app/agent/agentrpc/internal/config"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/agent/ai"
	"Noviterra/server/pkg/agent/prompt"
	"Noviterra/server/pkg/agent/rag"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/infra/snowflake"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/pkg/storage/cache"
	"Noviterra/server/pkg/storage/chunkstore"
	"Noviterra/server/pkg/storage/repo"
	"Noviterra/server/pkg/worker"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

type AgentRepository interface {
	ListAgentSessions(ctx context.Context, userID string, limit int) ([]model.AgentSession, error)
	ListChunksBySourceType(ctx context.Context, sourceType string) ([]model.AgentKnowledgeChunk, error)
}

type IdentityRepository interface {
	GetUserRole(ctx context.Context, id string) (int, error)
}

type AgentEngine interface {
	Chat(ctx context.Context, userID string, sessionID int64, query string) (*model.ChatResult, error)
	Deploy(ctx context.Context, req model.DeployRequest) (*model.DeployResult, error)
	SetEnabled(ctx context.Context, enabled bool) (*model.AgentStatus, error)
	Status(ctx context.Context) (*model.AgentStatus, error)
	Stream(ctx context.Context, userID string, sessionID int64,
		query string, emit func(model.Event) error) error
	SyncKnowledge(ctx context.Context, full bool) (*rag.SyncReport, error)
}

type SessionStore interface {
	Get(ctx context.Context, userID string, sessionID int64) (*cache.AgentSessionState, error)
}

type AgentIndexer interface {
	DeleteBlogData(ctx context.Context, blogID int64) error
	InputBlogData(ctx context.Context, blogID int64, title string, content string) (*rag.BlogInputReport, error)
}

type Snowflake interface {
	GenerateSnowFlakeID() int64
}

type CtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	StoreUserIDInContext(ctx context.Context, userID string) context.Context
}

type ServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	ServiceTokenInterceptor(secretToken string, skipToken string) grpc.UnaryServerInterceptor
}

type AgentResponse interface {
	FailDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
		msg string, status int32, code int64) (*agentrpc.DeleteBlogDataResponse, error)
	FailGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
		msg string, status int32, code int64) (*agentrpc.GetSessionDetailResponse, error)
	FailGetSessionDetailResponseWithErr(resp *agentrpc.GetSessionDetailResponse,
		err error) (*agentrpc.GetSessionDetailResponse, error)
	FailInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
		msg string, status int32, code int64) (*agentrpc.InputBlogDataResponse, error)
	FailListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
		msg string, status int32, code int64) (*agentrpc.ListBlogDataResponse, error)
	FailListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
		msg string, status int32, code int64) (*agentrpc.ListUserSessionsResponse, error)
	FailListUserSessionsResponseWithErr(resp *agentrpc.ListUserSessionsResponse,
		err error) (*agentrpc.ListUserSessionsResponse, error)
	SuccessDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
		msg string, blogID int64) (*agentrpc.DeleteBlogDataResponse, error)
	SuccessGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
		msg string, sessionID int64, title string, messages []model.ChatMessage) (*agentrpc.GetSessionDetailResponse, error)
	SuccessInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
		msg string, blogID int64, chunkCount int64, embeddedCount int64) (*agentrpc.InputBlogDataResponse, error)
	SuccessListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
		msg string, chunks []model.AgentKnowledgeChunk) (*agentrpc.ListBlogDataResponse, error)
	SuccessListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
		msg string, sessions []*agentrpc.AgentSessionItem) (*agentrpc.ListUserSessionsResponse, error)
}

type ServiceContext struct {
	Config                  config.Config
	AgentRepository         AgentRepository
	IdentityRepository      IdentityRepository
	AgentEngine             AgentEngine
	SessionStore            SessionStore
	AgentCache              *cache.AgentCache
	AgentRetriever          *rag.Retriever
	AgentIndexer            AgentIndexer
	VectorStore             chunkstore.VectorStore
	Redis                   *redis.Client
	Snowflake               Snowflake
	CtxData                 CtxData
	ServiceTokenInterceptor ServiceTokenInterceptor
	AgentResponse           AgentResponse
	AgentSessionSyncWorker  *worker.AgentSessionSyncWorker
}

func NewServiceContext(c config.Config) *ServiceContext {
	tool := initTool()
	store := initStore(c, tool)
	engines := initEngine(c, tool, store)

	workers := initWorker(store)
	workers.sessionWorker.Start(context.Background())

	// 启动预热放后台
	go func() {
		startedAt := time.Now()
		logger := logging.Logger(
			context.Background(),
			"agent.bootstrap",
			"bootstrap",
		)
		defer logging.Recover(context.Background(), "agent.bootstrap", "bootstrap")
		logger.Info("站点助手知识库后台预热开始")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := engines.engine.Bootstrap(ctx); err != nil {
			logger.Error(
				"站点助手知识库预热失败",
				logx.Field("error", err),
				logging.Duration(startedAt),
			)
			return
		}
		logger.Info(
			"站点助手知识库后台预热完成",
			logging.Duration(startedAt),
		)
	}()

	return &ServiceContext{
		Config:                  c,
		AgentRepository:         store.agentRepository,
		IdentityRepository:      store.identityRepository,
		AgentEngine:             engines.engine,
		SessionStore:            engines.sessionStore,
		AgentCache:              store.agentCache,
		AgentRetriever:          engines.retriever,
		AgentIndexer:            engines.indexer,
		VectorStore:             store.vectorStore,
		Redis:                   store.redis,
		Snowflake:               tool.snowflake,
		CtxData:                 tool.ctxdata,
		ServiceTokenInterceptor: store.serviceTokenInterceptor,
		AgentResponse:           tool.agentResponse,
		AgentSessionSyncWorker:  workers.sessionWorker,
	}
}

type workerCollection struct {
	sessionWorker *worker.AgentSessionSyncWorker
}

func initWorker(store storeCollection) workerCollection {
	return workerCollection{
		sessionWorker: worker.NewAgentSessionSyncWorker(store.agentCache, store.agentRepository),
	}
}

// ==================================================工具===========================================================

type toolCollection struct {
	ctxdata       *ctxdata.CtxData
	snowflake     *snowflake.SnowFlake
	agentResponse AgentResponse
}

func initTool() toolCollection {
	cd := ctxdata.NewCtxData()

	sf, err := snowflake.NewSnowFlake(7)
	if err != nil {
		panic("站点助手雪花ID生成器初始化失败：" + err.Error())
	}

	agentResponse := response.NewAgentResponse()

	return toolCollection{
		ctxdata:       cd,
		snowflake:     sf,
		agentResponse: agentResponse,
	}
}

// ==================================================存储与拦截器========================================================

type storeCollection struct {
	agentRepository         *repo.AgentRepository
	identityRepository      IdentityRepository
	agentCache              *cache.AgentCache
	vectorStore             chunkstore.VectorStore
	redis                   *redis.Client
	serviceTokenInterceptor ServiceTokenInterceptor
}

func initStore(c config.Config, tool toolCollection) storeCollection {
	repositoryConfig := repo.RepoConfig{
		UserName: c.Repo.UserName,
		Password: c.Repo.Password,
		Host:     c.Repo.Host,
		Port:     c.Repo.Port,
		DBName:   c.Repo.DBName,
	}
	agentRepository := repo.NewAgentRepository(repositoryConfig, "agent")
	identityRepository := repo.NewIdentityRespository(repositoryConfig, "identity")

	redisClient := cache.NewRDB(cache.RedisConfig{
		Addr:     c.Cache.Addr,
		Password: c.Cache.Password,
		DB:       c.Cache.DB,
	})

	agentCache := cache.NewMemory(redisClient, cache.MemoryConfig{
		TTL:         time.Duration(c.Agent.SessionTTL) * time.Second,
		MaxMessages: c.Agent.SessionMaxMessages,
	})

	serviceTokenInterceptor := interceptor.NewServiceTokenInterceptor(tool.ctxdata,
		interceptor.ServiceTokenConfig{
			SecretToken: c.Interceptor.ServiceToken,
			SkipToken:   c.Interceptor.SkipToken,
		})

	return storeCollection{
		agentRepository:         agentRepository,
		identityRepository:      identityRepository,
		agentCache:              agentCache,
		vectorStore:             initVectorStore(c, tool),
		redis:                   redisClient,
		serviceTokenInterceptor: serviceTokenInterceptor,
	}
}

// initVectorStore 按配置选择向量存储驱动；Qdrant 连不上不阻塞启动
func initVectorStore(c config.Config, tool toolCollection) chunkstore.VectorStore {
	driver := strings.ToLower(strings.TrimSpace(c.Agent.VectorStore.Driver))

	if driver != "qdrant" {
		logx.Info("向量存储已启用", logx.Field("driver", "memory"))
		return chunkstore.NewMemoryVectorStore()
	}

	q := c.Agent.VectorStore.Qdrant
	store := chunkstore.NewQdrantStore(chunkstore.QdrantConfig{
		Host:          q.Host,
		Port:          q.Port,
		APIKey:        q.APIKey,
		Collection:    q.Collection,
		Timeout:       time.Duration(q.Timeout) * time.Second,
		Distance:      q.Distance,
		OnDiskPayload: q.OnDiskPayload,
		BatchSize:     q.BatchSize,
		UseTLS:        q.UseTLS,
	})

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := store.Ping(pingCtx); err != nil {
		logx.Error("Qdrant 连接失败，向量检索将降级为内存存储（检查 docker ps / 6333 端口）",
			logx.Field("host", q.Host), logx.Field("port", q.Port), logx.Field("error", err))
		return chunkstore.NewMemoryVectorStore()
	} else {
		logx.Info("向量存储已启用", logx.Field("driver", "qdrant"),
			logx.Field("collection", q.Collection))
	}

	return store
}

// ==================================================引擎===========================================================

type engineCollection struct {
	engine       *agentcore.Engine
	sessionStore SessionStore
	retriever    *rag.Retriever
	indexer      AgentIndexer
}

func initEngine(c config.Config, tool toolCollection, store storeCollection) engineCollection {
	sessionStore := agentcore.NewSessionStore(store.agentRepository, store.agentCache)
	var (
		fallbackEmbed *ai.Client
		fallbackModel string
	)
	if c.Agent.Embedding.Model != "" {
		fallbackModel = c.Agent.Embedding.Model
		fallbackEmbed = ai.NewClient(ai.ClientConfig{
			BaseURL:        c.Agent.Embedding.BaseURL,
			APIKey:         c.Agent.Embedding.APIKey,
			Model:          c.Agent.Embedding.Model,
			EmbeddingModel: c.Agent.Embedding.Model,
			Timeout:        time.Duration(c.Agent.RequestTimeout) * time.Second,
		})
	}

	pt := prompt.NewPrompt(prompt.PromptOptions{})

	engine := agentcore.NewEngine(store.agentRepository, sessionStore, tool.snowflake,
		agentcore.EngineConfig{
			SecretKey:       c.Agent.SecretKey,
			TopK:            c.Agent.TopK,
			Temperature:     c.Agent.Temperature,
			MaxTokens:       c.Agent.MaxTokens,
			HistoryLimit:    c.Agent.HistoryLimit,
			HistoryMaxRunes: c.Agent.HistoryMaxRunes,
			SourceMaxRunes:  c.Agent.SourceMaxRunes,
			ContextMaxRunes: c.Agent.ContextMaxRunes,
			RequestTimeout:  time.Duration(c.Agent.RequestTimeout) * time.Second,
			RetrieveTimeout: time.Duration(c.Agent.RetrieveTimeout) * time.Second,
			DeployTimeout:   time.Duration(c.Agent.DeployTimeout) * time.Second,
			ConfigCacheTTL:  time.Duration(c.Agent.ConfigCacheTTL) * time.Second,
		}, fallbackEmbed, fallbackModel, pt)

	embedder := &engineEmbedder{engine: engine}
	chunker := rag.NewChunker(rag.ChunkerConfig{})
	score := rag.NewScore()

	retriever := rag.NewRetriever(store.agentRepository, store.vectorStore,
		embedder, chunker, score,
		rag.RetrieverConfig{
			TopK:          c.Agent.TopK,
			MaxPerArticle: 2,
			MinScore:      c.Agent.MinScore,
			SnippetRunes:  160,
		})

	indexer := rag.NewIndexer(store.agentRepository, embedder, store.vectorStore, chunker,
		rag.IndexConfig{
			ChunkSize:       c.Agent.ChunkSize,
			ChunkOverlap:    c.Agent.ChunkOverlap,
			EmbedBatch:      c.Agent.EmbedBatch,
			MaxChunks:       c.Agent.MaxChunks,
			EnableEmbedding: c.Agent.EnableEmbedding,
		})

	engine.SetRAG(retriever, indexer)

	return engineCollection{
		engine:       engine,
		sessionStore: sessionStore,
		retriever:    retriever,
		indexer:      indexer,
	}
}

// engineEmbedder 把 Engine 适配成 rag.Embedder
type engineEmbedder struct {
	engine *agentcore.Engine
}

func (e *engineEmbedder) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	if e.engine == nil {
		return nil, ai.ErrEmbeddingDisabled
	}
	return e.engine.Embed(ctx, inputs)
}

func (e *engineEmbedder) Model(ctx context.Context) string {
	if e.engine == nil {
		return ""
	}
	return e.engine.Model(ctx)
}
