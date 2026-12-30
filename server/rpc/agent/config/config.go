package config

import (
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
)

type Config struct {
	settings.Endpoint

	Interceptor settings.Tokens
	Repo        repo.RepoConfig
	Cache       cache.RedisConfig
	Agent       struct {
		// Secretkey 用于加密模型API KEY
		SecretKey string

		// 检索与生成参数
		TopK            int
		Temperature     float64
		MaxTokens       int
		HistoryLimit    int
		HistoryMaxRunes int
		SourceMaxRunes  int
		ContextMaxRunes int
		MinScore        float64

		// 超时
		RequestTimeout  int64
		RetrieveTimeout int64
		DeployTimeout   int64
		ConfigCacheTTL  int64

		// 会话记忆
		SessionTTL         int64
		SessionMaxMessages int

		// 知识库切片与索引
		ChunkSize       int
		ChunkOverlap    int
		EmbedBatch      int
		MaxChunks       int
		EnableEmbedding bool

		// 向量存储
		VectorStore struct {
			Driver string
			Qdrant struct {
				Host          string
				Port          int
				APIKey        string
				Collection    string
				Timeout       int64
				Distance      string
				OnDiskPayload bool
				BatchSize     int
				UseTLS        bool
			}
		}
		// Embedding 可选的独立向量服务
		// 对话用DeepSeek 向量用OpenAI/SiliconFlow时填这里
		// 若模型配置里已填EmbeddingModel 则优先使用模型配置
		Embedding struct {
			BaseURL string
			APIKey  string
			Model   string
		}
	}
}

func Load() Config {
	var c Config
	c.Endpoint = settings.RPC("AGENT", 9007)
	c.Interceptor = settings.ServiceTokens()
	c.Repo = rpcconfig.MySQL()
	c.Cache = rpcconfig.Redis()
	c.Agent.SecretKey = settings.Required("AGENT_SECRET_KEY")
	c.Agent.TopK = settings.Int("AGENT_TOP_K", 4)
	c.Agent.Temperature = settings.Float("AGENT_TEMPERATURE", 0.3)
	c.Agent.MaxTokens = settings.Int("AGENT_MAX_TOKENS", 4096)
	c.Agent.HistoryLimit = settings.Int("AGENT_HISTORY_LIMIT", 8)
	c.Agent.HistoryMaxRunes = settings.Int("AGENT_HISTORY_MAX_RUNES", 800)
	c.Agent.SourceMaxRunes = settings.Int("AGENT_SOURCE_MAX_RUNES", 800)
	c.Agent.ContextMaxRunes = settings.Int("AGENT_CONTEXT_MAX_RUNES", 4000)
	c.Agent.MinScore = settings.Float("AGENT_MIN_SCORE", 0.35)
	c.Agent.RequestTimeout = int64(settings.Int("AGENT_REQUEST_TIMEOUT", 180))
	c.Agent.RetrieveTimeout = int64(settings.Int("AGENT_RETRIEVE_TIMEOUT", 8))
	c.Agent.DeployTimeout = int64(settings.Int("AGENT_DEPLOY_TIMEOUT", 30))
	c.Agent.ConfigCacheTTL = int64(settings.Int("AGENT_CONFIG_CACHE_TTL", 30))
	c.Agent.SessionTTL = int64(settings.Int("AGENT_SESSION_TTL", 86400))
	c.Agent.SessionMaxMessages = settings.Int("AGENT_SESSION_MAX_MESSAGES", 40)
	c.Agent.ChunkSize = settings.Int("AGENT_CHUNK_SIZE", 600)
	c.Agent.ChunkOverlap = settings.Int("AGENT_CHUNK_OVERLAP", 100)
	c.Agent.EmbedBatch = settings.Int("AGENT_EMBED_BATCH", 16)
	c.Agent.EnableEmbedding = settings.Bool("AGENT_ENABLE_EMBEDDING", true)
	c.Agent.MaxChunks = settings.Int("AGENT_MAX_CHUNKS", 20000)
	c.Agent.VectorStore.Driver = settings.String("AGENT_VECTOR_STORE_DRIVER", "qdrant")
	c.Agent.VectorStore.Qdrant.Host = settings.String("QDRANT_HOST", "127.0.0.1")
	c.Agent.VectorStore.Qdrant.Port = settings.Int("QDRANT_PORT", 6333)
	c.Agent.VectorStore.Qdrant.APIKey = settings.String("QDRANT_API_KEY", "")
	c.Agent.VectorStore.Qdrant.Collection = settings.String("QDRANT_COLLECTION", "noviterra_agent_chunks")
	c.Agent.VectorStore.Qdrant.Timeout = int64(settings.Int("QDRANT_TIMEOUT", 10))
	c.Agent.VectorStore.Qdrant.Distance = settings.String("QDRANT_DISTANCE", "Cosine")
	c.Agent.VectorStore.Qdrant.OnDiskPayload = settings.Bool("QDRANT_ON_DISK_PAYLOAD", false)
	c.Agent.VectorStore.Qdrant.BatchSize = settings.Int("QDRANT_BATCH_SIZE", 128)
	c.Agent.VectorStore.Qdrant.UseTLS = settings.Bool("QDRANT_USE_TLS", false)
	c.Agent.Embedding.BaseURL = settings.String("AGENT_EMBEDDING_BASE_URL", "")
	c.Agent.Embedding.APIKey = settings.String("AGENT_EMBEDDING_API_KEY", "")
	c.Agent.Embedding.Model = settings.String("AGENT_EMBEDDING_MODEL", "")
	return c
}
