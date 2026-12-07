package agentcore

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/ai"
	"Noviterra/server/pkg/cache"
	"Noviterra/server/pkg/errcode"
	"Noviterra/server/pkg/prompt"
	"Noviterra/server/pkg/rag"
	"Noviterra/server/pkg/repo"
	"Noviterra/server/pkg/snowflake"
	"context"
	"errors"
	"fmt"
	"strings"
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
	prompt          *prompt.Prompt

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
	prompt *prompt.Prompt,
) *Engine {
	return &Engine{
		agentRepository: agentRepository,
		agentCache:      agentCache,
		snowflake:       sf,
		cfg:             cfg,
		fallbackEmbed:   fallbackEmbed,
		fallbackModel:   fallbackModel,
		prompt:          prompt,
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
	e.mu.RUnlock()
	if cached != nil && now.Before(cached.expireAt) {
		return cached.client, cached.config, nil
	}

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

	ttl := e.cfg.ConfigCacheTTL
	if ttl <= 0 {
		ttl = 30 * time.Second
	}

	e.mu.Lock()
	e.cached = &cacheClient{
		client:   client,
		config:   cfg,
		expireAt: now.Add(ttl),
	}
	e.mu.Unlock()

	return client, cfg, nil
}

// embedClient 选择向量化客户端
func (e *Engine) embedClient(ctx context.Context) (*ai.Client, error) {
	client, cfg, err := e.client(ctx)
	if err == nil && strings.TrimSpace(cfg.EmbeddingModel) != "" {
		return client, nil
	}
	if e.fallbackEmbed != nil {
		return e.fallbackEmbed, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, ai.ErrEmbeddingDisabled
}

// invalidate 清掉客户端换成 如换取新模型就重新读库
func (e *Engine) invalidate() {
	e.mu.Lock()
	e.cached = nil
	e.mu.Unlock()
}

// Embed 把文字交给选中的Embedding模型转换成向量
func (e *Engine) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	client, err := e.embedClient(ctx)
	if err != nil {
		return nil, err
	}
	return client.Embed(ctx, inputs)
}

// Model 返回当前使用的Embedding模型
func (e *Engine) Model(ctx context.Context) string {
	client, err := e.embedClient(ctx)
	if err != nil || client == nil {
		return ""
	}
	return client.Model()
}

// ========================================================== 对话 ===============================================================

// Stream 流式回答 通过emit推送session/sources/delta/done/error事件
func (e *Engine) Stream(ctx context.Context, userID string, sessionID int64,
	query string, emit func(model.Event) error) error {
	if emit == nil {
		return errors.New("事件回调不能为空！")
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return e.emitError(emit, 0, "", errcode.InvalidParam, errcode.Failed, "问题不能为空！")
	}
	if len([]rune(query)) > maxQueryRunes {
		query = e.prompt.TruncateRunes(query, maxQueryRunes)
	}

	// 会话
	if sessionID <= 0 {
		sessionID = e.snowflake.GenerateSnowFlakeID()
	}
	if e.agentCache != nil {
		allowed, err := e.agentCache.Bind(ctx, sessionID, userID)
		if err != nil {
			e.Error("会话绑定失败",
				logx.Field("session-id", sessionID),
				logx.Field("error", err),
			)
		} else if !allowed {
			e.Error("会话归属不匹配，以改用新会话",
				logx.Field("session-id", sessionID),
				logx.Field("user-id", userID),
			)
			sessionID = e.snowflake.GenerateSnowFlakeID()
		}
	}
	messageID := fmt.Sprintf("%d", e.snowflake.GenerateSnowFlakeID())

	if err := emit(
		model.Event{
			//Type:      ,
			SessionID: sessionID,
			MessageID: messageID,
			Status:    errcode.RequestSuccess,
			Code:      errcode.Success,
		},
	); err != nil {
		return err
	}

	// 历史消息
	var history []model.ChatMessage
	if e.agentCache != nil {
		loaded, err := e.agentCache.Load(ctx, sessionID)
		if err != nil {
			e.Error("读取会话历史失败",
				logx.Field("session-id", sessionID),
				logx.Field("error", err),
			)
		} else {
			history = loaded
		}
	}

	// 知识库检索
	sources, err := e.retriever.Retrieve(ctx, query)
	if len(sources) > 0 {
		if err := emit(model.Event{
			//Type:
			SessionID: sessionID,
			MessageID: messageID,
			Sources:   e.toSourceRefs(sources),
		}); err != nil {
			return err
		}
	}

	// 模型调用
	client, _, err := e.client(ctx)
	if err != nil {
		return e.emitError(emit, sessionID, messageID,
			errcode.ServiceUnavail, errcode.Failed, e.friendlyModelError(err))
	}

	messages := e.prompt.BuildMessages(history, sources, query, prompt.PromptOptions{
		HistoryLimit:    e.cfg.HistoryLimit,
		HistoryMaxRunes: e.cfg.HistoryMaxRunes,
		SourceList:      e.cfg.TopK,
		SourceMaxRunes:  e.cfg.SourceMaxRunes,
		ContextMaxRunes: e.cfg.ContenxtMaxRunes,
	})

	streamCtx, cancel := context.WithTimeout(ctx, e.requestTimeout())
	defer cancel()

	answer, streamErr := client.StreamChat(streamCtx, messages, ai.ChatOptions{
		Temperature: e.cfg.Temperature,
		MaxTokens:   e.cfg.MaxTokens,
	}, func(delta string) error {
		if err := emit(model.Event{
			//Type:
			SessionID: sessionID,
			MessageID: messageID,
			Detla:     delta,
		}); err != nil {
			return fmt.Errorf("%w：%v", errEmitAborted, err)
		}
		return nil
	})

	switch {
	case errors.Is(streamErr, errEmitAborted):
		e.Info("下游连接已断开，提前结束生成",
			logx.Field("session-id", sessionID),
		)
	case errors.Is(streamErr, context.Canceled) && ctx.Err() != nil:
		return nil
	case errors.Is(streamErr, context.DeadlineExceeded):
		return e.emitError(emit, sessionID, messageID, errcode.BadGateway, errcode.Failed, "模型响应超时，请稍后重试或缩短问题")
	case streamErr != nil:
		return e.emitError(emit, sessionID, messageID, errcode.BadGateway, errcode.Failed, "模型调用失败："+streamErr.Error())
	}

	if strings.TrimSpace(answer) == "" {
		return e.emitError(emit, sessionID, messageID, errcode.BadGateway, errcode.Failed, "模型没有返回内容")
	}

	// 写入会话记忆
	now := time.Now().UnixMilli()
	e.save(ctx, sessionID,
		model.ChatMessage{
			Role:    ai.RoleUser,
			Content: query,
			At:      now,
		},
		model.ChatMessage{
			Role:    ai.RoleAssistant,
			Content: answer,
			At:      time.Now().UnixMilli(),
			Sources: e.toSourceRefs(sources),
		},
	)

	return emit(
		model.Event{
			//Type:
			SessionID: sessionID,
			MessageID: messageID,
			Status:    errcode.RequestSuccess,
			Code:      errcode.Success,
			Message:   "ok",
		},
	)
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
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := e.agentCache.Append(saveCtx, sessionID, messages...); err != nil {
		e.Error("对话写入缓存失败",
			logx.Field("session-id", sessionID),
			logx.Field("error", err),
		)
		return
	}
}

// emitError 将错误作为事件发送给调用方
func (e *Engine) emitError(emit func(model.Event) error,
	sessionID int64, messageID string,
	status int, code int64, message string,
) error {
	e.Error("站点助手对话失败",
		logx.Field("session-id", sessionID),
		logx.Field("message", message),
	)
	return emit(model.Event{
		//Type:      EventError,
		SessionID: sessionID,
		MessageID: messageID,
		Status:    status,
		Code:      code,
		Message:   message,
	})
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

// deployTimeout 返回保存模型之前的连通性测试
func (e *Engine) deployTimeout() time.Duration {
	if e.cfg.DeployTimeout <= 0 {
		return defaultDeployTimeout
	}
	return e.cfg.DeployTimeout
}

// toSourceRefs 把检索结果转成简短的引用信息
func (e *Engine) toSourceRefs(sources []rag.Source) []model.SourceRef {
	if len(sources) == 0 {
		return nil
	}
	refs := make([]model.SourceRef, 0, len(sources))
	for _, source := range sources {
		refs = append(refs, model.SourceRef{
			ArticleID:  source.ArticleID,
			Title:      source.Title,
			Snippet:    source.Snippet,
			Score:      source.Score,
			ChunkIndex: source.ChunkIndex,
		})
	}
	return refs
}

// friendlyModelError 把模型配置错误换成一句提示
func (e *Engine) friendlyModelError(err error) string {
	if errors.Is(err, repo.ErrModelConfigMissing) {
		return "站点助手尚未配置模型，请联系管理员在后台完成配置。"
	}
	return "模型服务暂时不可用：" + err.Error()
}
