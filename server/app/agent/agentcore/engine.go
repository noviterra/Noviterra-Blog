package agentcore

import (
	"Noviterra/server/app/model"
	ai2 "Noviterra/server/pkg/agent/ai"
	"Noviterra/server/pkg/agent/prompt"
	rag2 "Noviterra/server/pkg/agent/rag"
	"Noviterra/server/pkg/infra/snowflake"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/storage/repo"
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
	knowledgeCatalogLimit  = 20
	defaultRequestTimeout  = 180 * time.Second
	defaultRetrieveTimeout = time.Second
	defaultDeployTimeout   = 30 * time.Second
)

var errEmitAborted = errors.New("时间推送失败")

type EngineConfig struct {
	SecretKey       string
	TopK            int
	Temperature     float64
	MaxTokens       int
	HistoryLimit    int
	HistoryMaxRunes int
	SourceMaxRunes  int
	ContextMaxRunes int
	RequestTimeout  time.Duration
	RetrieveTimeout time.Duration
	DeployTimeout   time.Duration
	ConfigCacheTTL  time.Duration
}

// Engine 站点助手引擎：会话记忆+RAG检索+模型流式调用
// 编排完整流程
type Engine struct {
	logx.Logger
	agentRepository *repo.AgentRepository
	sessionStore    *SessionStore
	snowflake       *snowflake.SnowFlake
	cfg             EngineConfig
	fallbackEmbed   *ai2.Client
	fallbackModel   string
	retriever       *rag2.Retriever
	indexer         *rag2.Indexer
	prompt          *prompt.Prompt

	mu     sync.RWMutex
	cached *cacheClient
}

type cacheClient struct {
	client   *ai2.Client
	embed    *ai2.Client
	config   *model.AgentModelConfig
	expireAt time.Time
}

func NewEngine(
	agentRepository *repo.AgentRepository,
	sessionStore *SessionStore,
	sf *snowflake.SnowFlake,
	cfg EngineConfig,
	fallbackEmbed *ai2.Client,
	fallbackModel string,
	prompt *prompt.Prompt,
) *Engine {
	return &Engine{
		Logger:          logx.WithContext(context.Background()),
		agentRepository: agentRepository,
		sessionStore:    sessionStore,
		snowflake:       sf,
		cfg:             cfg,
		fallbackEmbed:   fallbackEmbed,
		fallbackModel:   fallbackModel,
		prompt:          prompt,
		mu:              sync.RWMutex{},
	}
}

func (e *Engine) SetRAG(
	retriever *rag2.Retriever,
	indexer *rag2.Indexer,
) {
	e.retriever = retriever
	e.indexer = indexer
}

// ============================================================= 模型配置 =======================================================

func (e *Engine) client(ctx context.Context) (*ai2.Client, *model.AgentModelConfig, error) {
	now := time.Now()

	e.mu.RLock()
	cached := e.cached
	e.mu.RUnlock()
	if cached != nil && now.Before(cached.expireAt) {
		return cached.client, cached.config, nil
	}

	cfg, err := e.agentRepository.GetModelConfig(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !cfg.Enabled {
		return nil, nil, repo.ErrAgentDisabled
	}

	apiKey, err := ai2.DecryptSecret(cfg.ModelAPIKeyCipher, e.cfg.SecretKey)
	if err != nil {
		return nil, nil, fmt.Errorf("模型密钥解密失败，请确认Agent.SecretKey未被修改：%w", err)
	}

	client := ai2.NewClient(ai2.ClientConfig{
		BaseURL: cfg.ModelBaseURL,
		APIKey:  apiKey,
		Model:   cfg.ModelName,
		Timeout: e.requestTimeout(),
	})

	// 向量侧拥有独立地址与密钥 未启用向量模型时为nil
	embed, err := e.buildEmbedClient(cfg)
	if err != nil {
		return nil, nil, err
	}

	ttl := e.cfg.ConfigCacheTTL
	if ttl <= 0 {
		ttl = 30 * time.Second
	}

	e.mu.Lock()
	e.cached = &cacheClient{
		client:   client,
		embed:    embed,
		config:   cfg,
		expireAt: now.Add(ttl),
	}
	e.mu.Unlock()

	return client, cfg, nil
}

// embedClient 选择向量化客户端 优先模型配置的向量侧 其次yaml兜底
func (e *Engine) embedClient(ctx context.Context) (*ai2.Client, error) {
	_, cfg, err := e.client(ctx)
	if err == nil && strings.TrimSpace(cfg.EmbeddingName) != "" {
		if embed := e.cachedEmbed(); embed != nil {
			return embed, nil
		}
		return e.buildEmbedClient(cfg)
	}
	if e.fallbackEmbed != nil {
		return e.fallbackEmbed, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, ai2.ErrEmbeddingDisabled
}

// buildEmbedClient 构造向量客户端 地址与密钥留空表示沿用问答侧
func (e *Engine) buildEmbedClient(cfg *model.AgentModelConfig) (*ai2.Client, error) {
	embeddingName := strings.TrimSpace(cfg.EmbeddingName)
	if embeddingName == "" {
		return nil, nil
	}

	baseURL := strings.TrimSpace(cfg.EmbeddingBaseURL)
	if baseURL == "" {
		baseURL = cfg.ModelBaseURL
	}

	cipher := strings.TrimSpace(cfg.EmbeddingAPIKeyCipher)
	if cipher == "" {
		cipher = cfg.ModelAPIKeyCipher
	}
	apiKey, err := ai2.DecryptSecret(cipher, e.cfg.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("向量模型密钥解密失败，请确认Agent.SecretKey未被修改：%w", err)
	}

	return ai2.NewClient(ai2.ClientConfig{
		BaseURL:        baseURL,
		APIKey:         apiKey,
		EmbeddingModel: embeddingName,
		Timeout:        e.requestTimeout(),
	}), nil
}

// cachedEmbed 取出缓存里的向量客户端 未配置向量模型时返回nil
func (e *Engine) cachedEmbed() *ai2.Client {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.cached == nil {
		return nil
	}
	return e.cached.embed
}

// invalidate 清掉客户端换成 如换取新模型就重新读库
func (e *Engine) invalidate() {
	e.mu.Lock()
	e.cached = nil
	e.mu.Unlock()
}

// Status 返回不含密钥的站点助手运行状态。
func (e *Engine) Status(ctx context.Context) (*model.AgentStatus, error) {
	cfg, err := e.agentRepository.GetModelConfig(ctx)
	if errors.Is(err, repo.ErrModelConfigMissing) {
		return &model.AgentStatus{}, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.AgentStatus{
		Enabled:        cfg.Enabled,
		Configured:     true,
		Model:          cfg.Model,
		ModelName:      cfg.ModelName,
		EmbeddingModel: cfg.EmbeddingModel,
		EmbeddingName:  cfg.EmbeddingName,
	}, nil
}

// SetEnabled 开启或关闭站点助手对话。
func (e *Engine) SetEnabled(ctx context.Context, enabled bool) (*model.AgentStatus, error) {
	if err := e.agentRepository.SetModelEnabled(ctx, enabled); err != nil {
		return nil, err
	}
	e.invalidate()
	return e.Status(ctx)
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
	return client.EmbeddingModel()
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
	messageID := fmt.Sprintf("%d", e.snowflake.GenerateSnowFlakeID())

	var history []model.ChatMessage
	if e.sessionStore != nil {
		state, err := e.sessionStore.Open(ctx, userID, sessionID)
		if errors.Is(err, ErrSessionForbidden) {
			e.Error("会话归属不匹配，已改用新会话",
				logx.Field("session-id", sessionID),
				logx.Field("user-id", userID),
			)
			sessionID = e.snowflake.GenerateSnowFlakeID()
			state, err = e.sessionStore.Open(ctx, userID, sessionID)
		}
		if err != nil {
			e.Error("读取会话失败",
				logx.Field("session-id", sessionID),
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			return e.emitError(emit, sessionID, messageID,
				errcode.InternalError, errcode.Failed, "会话加载失败")
		}
		history = state.ChatContent
	}

	if err := emit(
		model.Event{
			Type:      model.EventSession,
			SessionID: sessionID,
			MessageID: messageID,
			Status:    errcode.RequestSuccess,
			Code:      errcode.Success,
		},
	); err != nil {
		return err
	}

	client, _, err := e.client(ctx)
	if err != nil {
		return e.emitError(emit, sessionID, messageID,
			errcode.ServiceUnavail, errcode.Failed, e.friendlyModelError(err))
	}

	// 知识库检索
	sources := e.retrieve(ctx, query)
	displaySources := e.filterDisplaySources(ctx, sources)
	if len(displaySources) > 0 {
		if err := emit(model.Event{
			Type:      model.EventSources,
			SessionID: sessionID,
			MessageID: messageID,
			Sources:   e.toSourceRefs(displaySources),
		}); err != nil {
			return err
		}
	}

	catalog, privateKnowledgeCount := e.knowledgeCatalog(ctx)
	messages := e.prompt.BuildMessages(history, sources, query, prompt.PromptOptions{
		HistoryLimit:    e.cfg.HistoryLimit,
		HistoryMaxRunes: e.cfg.HistoryMaxRunes,
		SourceList:      e.cfg.TopK,
		SourceMaxRunes:  e.cfg.SourceMaxRunes,
		ContextMaxRunes: e.cfg.ContextMaxRunes,
		Catalog:         catalog,
		PrivateCount:    privateKnowledgeCount,
	})

	streamCtx, cancel := context.WithTimeout(ctx, e.requestTimeout())
	defer cancel()

	answer, streamErr := client.StreamChat(streamCtx, messages, ai2.ChatOptions{
		Temperature: e.cfg.Temperature,
		MaxTokens:   e.cfg.MaxTokens,
	}, func(delta string) error {
		if err := emit(model.Event{
			Type:      model.EventDelta,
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
	e.save(ctx, userID, sessionID,
		model.ChatMessage{
			Role:    ai2.RoleUser,
			Content: query,
			At:      now,
		},
		model.ChatMessage{
			Role:    ai2.RoleAssistant,
			Content: answer,
			At:      time.Now().UnixMilli(),
			Sources: e.toSourceRefs(displaySources),
		},
	)

	return emit(
		model.Event{
			Type:      model.EventDone,
			SessionID: sessionID,
			MessageID: messageID,
			Status:    errcode.RequestSuccess,
			Code:      errcode.Success,
			Message:   "ok",
		},
	)
}

// Chat 非流式回答 内部复用Stream
func (e *Engine) Chat(ctx context.Context,
	userID string, sessionID int64, query string,
) (*model.ChatResult, error) {
	var (
		content    strings.Builder
		sources    []model.SourceRef
		resultID   int64
		eventError error
	)

	streamErr := e.Stream(ctx, userID, sessionID, query, func(event model.Event) error {
		switch event.Type {
		case model.EventSession:
			resultID = event.SessionID
		case model.EventSources:
			sources = event.Sources
		case model.EventDelta:
			content.WriteString(event.Detla)
		case model.EventError:
			eventError = errors.New(event.Message)
			return eventError
		}
		return nil
	})

	if eventError != nil {
		return nil, eventError
	}
	if streamErr != nil {
		return nil, streamErr
	}
	if strings.TrimSpace(content.String()) == "" {
		return nil, errors.New("模型没有返回内容！")
	}

	return &model.ChatResult{
		SessionID: resultID,
		Content:   content.String(),
		Sources:   sources,
	}, nil
}

// ============================================================ 配置与索引 ===========================================================

// Deploy 检验并保存模型配置 问答侧与向量侧分别校验分别加密
func (e *Engine) Deploy(ctx context.Context, req model.DeployRequest) (*model.DeployResult, error) {
	provider := strings.TrimSpace(req.Model)
	modelName := strings.TrimSpace(req.ModelName)
	baseURL := strings.TrimSpace(req.ModelBaseURL)
	apiKey := strings.TrimSpace(req.ModelAPIKey)
	embeddingProvider := strings.TrimSpace(req.EmbeddingModel)
	embeddingName := strings.TrimSpace(req.EmbeddingName)
	embeddingBaseURL := strings.TrimSpace(req.EmbeddingBaseURL)
	embeddingAPIKey := strings.TrimSpace(req.EmbeddingAPIKey)

	switch {
	case provider == "":
		return nil, errors.New("问答服务商不能为空！")
	case !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://"):
		return nil, errors.New("问答服务地址必须以http://或https://开头，例如：https://api.deepseek.com/v1")
	case apiKey == "":
		return nil, errors.New("问答密钥不能为空！")
	case modelName == "":
		return nil, errors.New("问答模型名不能为空！")
	}

	// 向量模型名为空即不启用向量检索 此时忽略其余向量字段
	// 向量地址与密钥留空表示沿用问答侧 只换模型名的场景不必重复填
	probeEmbedBaseURL := embeddingBaseURL
	if probeEmbedBaseURL == "" {
		probeEmbedBaseURL = baseURL
	}
	probeEmbedAPIKey := embeddingAPIKey
	if probeEmbedAPIKey == "" {
		probeEmbedAPIKey = apiKey
	}
	if embeddingName != "" &&
		!strings.HasPrefix(probeEmbedBaseURL, "http://") && !strings.HasPrefix(probeEmbedBaseURL, "https://") {
		return nil, errors.New("向量服务地址必须以http://或https://开头，例如：https://api.siliconflow.cn/v1")
	}

	if strings.TrimSpace(e.cfg.SecretKey) == "" {
		return nil, errors.New("未配置Agent.SecretKey，无法安全保存密钥")
	}

	previous, previousErr := e.agentRepository.GetModelConfig(ctx)
	enabled := true
	if previousErr == nil && previous != nil {
		enabled = previous.Enabled
	}

	probe := ai2.NewClient(ai2.ClientConfig{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Model:   modelName,
		Timeout: e.deployTimeout(),
	})
	probeCtx, cancel := context.WithTimeout(ctx, e.deployTimeout())
	defer cancel()
	if err := probe.Probe(probeCtx); err != nil {
		return nil, fmt.Errorf("问答模型连通性校验失败，请检查服务地址/密钥/模型名：%w", err)
	}

	// 向量侧单独探测 只有启用向量检索时才校验
	// 问答侧已经可用 向量侧失败不再阻断保存 检索会降级为无引用回答 索引同步会明确报失败
	embeddingWarning := ""
	if embeddingName != "" {
		embedProbe := ai2.NewClient(ai2.ClientConfig{
			BaseURL:        probeEmbedBaseURL,
			APIKey:         probeEmbedAPIKey,
			EmbeddingModel: embeddingName,
			Timeout:        e.deployTimeout(),
		})
		embedCtx, embedCancel := context.WithTimeout(ctx, e.deployTimeout())
		defer embedCancel()
		if err := embedProbe.ProbeEmbedding(embedCtx); err != nil {
			e.Errorw("站点助手配置：向量模型连通性校验失败",
				logx.Field("embedding-model", embeddingProvider),
				logx.Field("embedding-name", embeddingName),
				logx.Field("error", err),
			)
			embeddingWarning = fmt.Sprintf("向量模型连通性校验失败（%s），配置已保存但知识库检索暂不可用，请检查向量服务地址/密钥/向量模型名：%s",
				embeddingName, err.Error())
		}
	}

	cipherText, err := ai2.EncryptSecret(apiKey, e.cfg.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("问答密钥加密失败：%w", err)
	}

	// 与问答密钥相同则不落两份密文 读取时按留空沿用问答侧
	embeddingCipher := ""
	if embeddingAPIKey != "" && embeddingAPIKey != apiKey {
		embeddingCipher, err = ai2.EncryptSecret(embeddingAPIKey, e.cfg.SecretKey)
		if err != nil {
			return nil, fmt.Errorf("向量密钥加密失败：%w", err)
		}
	}

	saved := &model.AgentModelConfig{
		Model:             provider,
		ModelName:         modelName,
		ModelBaseURL:      baseURL,
		ModelAPIKeyCipher: cipherText,
		Enabled:           enabled,
		UpdatedBy:         strings.TrimSpace(req.Operator),
	}
	if embeddingName != "" {
		saved.EmbeddingModel = embeddingProvider
		saved.EmbeddingName = embeddingName
		saved.EmbeddingBaseURL = embeddingBaseURL
		saved.EmbeddingAPIKeyCipher = embeddingCipher
	}

	if err := e.agentRepository.SaveModelConfig(ctx, saved); err != nil {
		return nil, err
	}
	e.invalidate()

	needReindex := embeddingName != "" && embeddingWarning == "" &&
		(previousErr != nil || previous == nil || previous.EmbeddingName != embeddingName)

	return &model.DeployResult{
		Model:            provider,
		ModelName:        modelName,
		EmbeddingModel:   embeddingProvider,
		EmbeddingName:    embeddingName,
		NeedReindex:      needReindex,
		EmbeddingWarning: embeddingWarning,
	}, nil
}

// SyncKnowledge 重建/更新知识库并刷新索引
func (e *Engine) SyncKnowledge(ctx context.Context, full bool) (*rag2.SyncReport, error) {
	if e.indexer == nil {
		return nil, errors.New("知识库索引器未初始化")
	}
	report, err := e.indexer.Sync(ctx, full)
	if err != nil {
		return nil, err
	}
	return report, nil
}

// Bootstrap 服务启动预热 外部向量库为空但MySQL有数据时自动全量重建
func (e *Engine) Bootstrap(ctx context.Context) error {
	if e.indexer == nil {
		return nil
	}
	if err := e.indexer.Warm(ctx); err != nil {
		return fmt.Errorf("加载知识库索引失败：%w", err)
	}
	report, err := e.indexer.Sync(ctx, false)
	if err != nil {
		return fmt.Errorf("校验知识库增量索引失败：%w", err)
	}
	if report.FailedCount > 0 {
		return fmt.Errorf("知识库增量索引存在%d个失败项", report.FailedCount)
	}
	return nil
}

// =========================================================== 内部私有方法 ===========================================================

// retrieve 查站内资料
func (e *Engine) retrieve(ctx context.Context, query string) []rag2.Source {
	if e.retriever == nil {
		return nil
	}
	retrieveCtx, cancel := context.WithTimeout(ctx, e.retrieveTimeout())
	defer cancel()

	sources, err := e.retriever.Retrieve(retrieveCtx, query)
	if err != nil {
		e.WithContext(ctx).Error("知识库检索失败",
			logx.Field("error", err),
		)
		return nil
	}
	if topK := e.cfg.TopK; topK > 0 && len(sources) > topK {
		sources = sources[:topK]
	}
	return sources
}

// knowledgeCatalog 提供真实站内文章概览，让笼统问题和文章推荐不必依赖恰好的检索命中。
func (e *Engine) knowledgeCatalog(ctx context.Context) ([]rag2.Source, int64) {
	if e.agentRepository == nil {
		return nil, 0
	}
	catalogCtx, cancel := context.WithTimeout(ctx, e.retrieveTimeout())
	defer cancel()
	items, err := e.agentRepository.ListKnowledgeCatalog(catalogCtx, repo.SourceTypeArticle, knowledgeCatalogLimit)
	if err != nil {
		e.WithContext(ctx).Error("读取站内公开文章概览失败",
			logx.Field("error", err),
		)
	}
	catalog := make([]rag2.Source, 0, len(items))
	for _, item := range items {
		catalog = append(catalog, rag2.Source{
			ArticleID: item.SourceID,
			Title:     item.Title,
			Content:   item.Content,
			Snippet:   item.Content,
		})
	}
	privateCount, err := e.agentRepository.CountIndexedSources(catalogCtx, repo.SourceTypeBlog)
	if err != nil {
		e.WithContext(ctx).Error("统计站内私密知识来源失败",
			logx.Field("error", err),
		)
	}
	return catalog, privateCount
}

// filterDisplaySources 只展示文章来源，并按article_id保留最高分切片。
// sources已经按分数从高到低排序，因此第一次出现的就是该资源的最高分切片。
func (e *Engine) filterDisplaySources(ctx context.Context,
	sources []rag2.Source,
) []rag2.Source {
	if len(sources) == 0 || e.agentRepository == nil {
		return nil
	}

	sourceIDs := make([]int64, 0, len(sources))
	seen := make(map[int64]struct{}, len(sources))
	for _, source := range sources {
		if _, ok := seen[source.ArticleID]; ok {
			continue
		}
		seen[source.ArticleID] = struct{}{}
		sourceIDs = append(sourceIDs, source.ArticleID)
	}

	sourceTypes, err := e.agentRepository.GetSourceTypes(ctx, sourceIDs)
	if err != nil {
		e.WithContext(ctx).Error("读取参考来源类型失败",
			logx.Field("source-count", len(sourceIDs)),
			logx.Field("error", err),
		)
		return nil
	}
	return filterArticleSources(sources, sourceTypes)
}

// filterArticleSources 只保留文章类型来源，同一article_id仅保留首次出现的高分切片。
func filterArticleSources(sources []rag2.Source,
	sourceTypes map[int64]string,
) []rag2.Source {
	filtered := make([]rag2.Source, 0, len(sources))
	seen := make(map[int64]struct{}, len(sources))
	for _, source := range sources {
		if sourceTypes[source.ArticleID] != repo.SourceTypeArticle {
			continue
		}
		if _, ok := seen[source.ArticleID]; ok {
			continue
		}
		seen[source.ArticleID] = struct{}{}
		filtered = append(filtered, source)
	}
	return filtered
}

// save 将本轮对话合并到会话写回缓存
func (e *Engine) save(ctx context.Context, userID string,
	sessionID int64, messages ...model.ChatMessage) {
	if e.sessionStore == nil {
		return
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := e.sessionStore.Append(saveCtx, userID, sessionID, messages...); err != nil {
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
		Type:      model.EventError,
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
func (e *Engine) toSourceRefs(sources []rag2.Source) []model.SourceRef {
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
	if errors.Is(err, repo.ErrAgentDisabled) {
		return "站点助手当前已关闭，请联系超级管理员开启。"
	}
	return "模型服务暂时不可用：" + err.Error()
}
