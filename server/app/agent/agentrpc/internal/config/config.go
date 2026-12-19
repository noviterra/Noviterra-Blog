package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Interceptor struct {
		ServiceToken string
		SkipToken    string
	}
	Repo struct {
		UserName string
		Password string
		Host     string
		Port     int
		DBName   string
	}
	Cache struct {
		Addr     string
		Password string
		DB       int
	}
	Agent struct {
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
		EnableEmbedding bool `json:",default=true"`

		// 向量存储
		VectorStore struct {
			Driver string `json:",default=memory"`
			Qdrant struct {
				Host          string `json:",default=127.0.0.1"`
				Port          int    `json:",default=6333"`
				APIKey        string `json:",optional"`
				Collection    string `json:",default=noviterra_agent_chunks"`
				Timeout       int64  `json:",default=10"`
				Distance      string `json:",default=Cosine"`
				OnDiskPayload bool   `json:",default=false"`
				BatchSize     int    `json:",default=128"`
				UseTLS        bool   `json:",default=false"`
			} `json:",optional"`
		} `json:",optional"`
		// Embedding 可选的独立向量服务
		// 对话用DeepSeek 向量用OpenAI/SiliconFlow时填这里
		// 若模型配置里已填EmbeddingModel 则优先使用模型配置
		Embedding struct {
			BaseURL string `json:",optional"`
			APIKey  string `json:",optional"`
			Model   string `json:",optional"`
		} `json:",optional"`
	}
}
