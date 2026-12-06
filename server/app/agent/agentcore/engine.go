package agentcore

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/ai"
	"Noviterra/server/pkg/cache"
	"Noviterra/server/pkg/rag"
	"Noviterra/server/pkg/repo"
	"Noviterra/server/pkg/snowflake"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	maxQueryRunes          = 2000
	defaultRequestTimeout  = 180 * time.Second
	defaultRetrieveTimeout = time.Second
	defaultDeployTimeout   = 30 * time.Second
)

var errEmitAborted = errors.New("时间推送失败")

type EngineConfig struct {
	SecretKey         string
	TopK              int
	Temperature       float64
	MaxTokens         int
	HistoryLimit      int
	HistoryMaxRunes   int
	SourceMaxRunes    int
	ContenxtMaxRunes  int
	RequestTimeout    time.Duration
	RetrieveTimeout   time.Duration
	DeployTimeout     time.Duration
	ConfigCacheTTL    time.Duration
	MemoryTTL         time.Duration
	MemoryMaxMessages int
}

// Engine 站点助手引擎：会话记忆+RAG检索+模型流式调用
// 编排完整流程
type Engine struct {
	logx.Logger
	agentRepository *repo.AgentRepository
	agentCache      *cache.AgentCache
	snowflake       *snowflake.SnowFlake
	cfg             EngineConfig
	fallbackEmbed   *ai.Client
	fallbackModel   string
	retriever       *rag.Retriever
	indexer         *rag.Indexer

	mu     sync.RWMutex
	cached *cacheClient
}

type cacheClient struct {
	client   *ai.Client
	config   *model.AgentModelConfig
	expireAt time.Time
}

func NewEngine(
	agentRepository *repo.AgentRepository,
	agentCache *cache.AgentCache,
	sf *snowflake.SnowFlake,
	cfg EngineConfig,
	fallbackEmbed *ai.Client,
	fallbackModel string,
) *Engine {
	return &Engine{
		agentRepository: agentRepository,
		agentCache:      agentCache,
		snowflake:       sf,
		cfg:             cfg,
		fallbackEmbed:   fallbackEmbed,
		fallbackModel:   fallbackModel,
		mu:              sync.RWMutex{},
	}
}

func (e *Engine) SetRAG(
	retriever *rag.Retriever,
	indexer *rag.Indexer,
) {
	e.retriever = retriever
	e.indexer = indexer
}

// ============================================================= 模型配置 =======================================================

func (e *Engine) client(ctx context.Context) (*ai.Client, *model.AgentModelConfig, error) {
	now := time.Now()

	e.mu.Lock()
	cached := e.cached
	e.mu.Unlock()

	cfg, err := e.agentRepository.GetModelConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	apiKey, err := ai.DecryptSecret(cfg.APIKeyCipher, e.cfg.SecretKey)
	if err != nil {
		return nil, nil, fmt.Errorf("模型密钥解密失败，请确认Agent.SecretKey未被修改：%w", err)
	}

	client := ai.NewClient(ai.ClientConfig{
		BaseURL:        cfg.BaseURL,
		APIKey:         apiKey,
		Model:          cfg.Model,
		EmbeddingModel: cfg.EmbeddingModel,
		Timeout:        e.requestTimeout(),
	})
}

// =========================================================== 内部私有方法 ===========================================================

// retrieve 查站内资料
func (e *Engine) retrieve(ctx context.Context, query string) []rag.Source {
	if e.retriever == nil {
		return nil
	}
	retrieveCtx, cancel := context.WithTimeout(ctx, e.retrieveTimeout())
	defer cancel()

	sources, err := e.retriever.Retrieve(retrieveCtx, query)
	if err != nil {
		e.WithContext(ctx).Error("知识库检索失败",
			logx.Field("query", query),
			logx.Field("error", err),
		)
		return nil
	}
	if topK := e.cfg.TopK; topK > 0 && len(sources) > topK {
		sources = sources[:topK]
	}
	return sources
}

// save 将本轮对话存入到Redis中
func (e *Engine) save(ctx context.Context, sessionID int64, messages ...model.ChatMessage) {
	if e.agentCache == nil {
		return
	}
}

// retrieveTimeout 返回查知识库超时时间设置
func (e *Engine) retrieveTimeout() time.Duration {
	if e.cfg.RetrieveTimeout <= 0 {
		return defaultRetrieveTimeout
	}
	return e.cfg.RetrieveTimeout
}

// requestTimeout 返回请求超时时间设置
func (e *Engine) requestTimeout() time.Duration {
	if e.cfg.RequestTimeout <= 0 {
		return defaultRequestTimeout
	}
	return e.cfg.RequestTimeout
}
