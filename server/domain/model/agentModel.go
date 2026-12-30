package model

import "time"

// ==================================================Models===========================================================

// AgentModelConfig 站点助手模型配置 全局单例 ID固定为1
// 问答模型与向量模型各自持有服务商、模型名、接口地址与密钥 互不共用
// APIKey不落明文 加密后存储
// 列名沿用既有字段 问答侧复用provider/model/base_url/api_key_cipher 向量模型名复用embedding_model
// 这样历史配置不丢 新增列都带默认值 AutoMigrate可直接补
type AgentModelConfig struct {
	ID int64 `gorm:"primaryKey;autoIncrement:false;comment:配置ID（固定1）"`

	Model             string `gorm:"column:provider;size:32;not null;comment:问答服务商标识 openai/deepseek/siliconflow/ollama..."`
	ModelName         string `gorm:"column:model;size:128;not null;comment:问答模型名"`
	ModelBaseURL      string `gorm:"column:base_url;size:255;not null;comment:问答OpenAI兼容接口地址（含/v1）"`
	ModelAPIKeyCipher string `gorm:"column:api_key_cipher;type:text;not null;comment:问答APIKey密文（AES-256-GCM，Base64URL）"`

	EmbeddingModel        string `gorm:"column:embedding_provider;size:32;not null;default:'';comment:向量服务商标识，为空表示复用问答服务商"`
	EmbeddingName         string `gorm:"column:embedding_model;size:128;not null;default:'';comment:向量模型名，为空表示不启用向量检索"`
	EmbeddingBaseURL      string `gorm:"size:255;not null;default:'';comment:向量OpenAI兼容接口地址，为空表示复用问答接口地址"`
	EmbeddingAPIKeyCipher string `gorm:"type:text;not null;comment:向量APIKey密文（AES-256-GCM，Base64URL）"`

	Enabled   bool   `gorm:"not null;default:true;comment:是否允许用户使用站点助手对话"`
	UpdatedBy string `gorm:"size:64;not null;default:'';comment:最后修改人"`

	CreatedAt time.Time `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;comment:更新时间"`
}

func (AgentModelConfig) TableName() string {
	return "agent_model_config"
}

// AgentKnowledgeChunk 站点知识库切片
// 来源：已发布的文章、传入的文档等
type AgentKnowledgeChunk struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;comment:切片ID"`
	SourceType string `gorm:"size:32;not null;uniqueIndex:uk_agent_chunk,priority:1;comment:来源类型：article"`
	SourceID   int64  `gorm:"not null;uniqueIndex:uk_agent_chunk,priority:2;comment:来源ID：article_id"`
	ChunkIndex int    `gorm:"not null;uniqueIndex:uk_agent_chunk,priority:3;comment:切片序号（从0开始）"`

	Title     string `gorm:"size:255;not null;default:'';comment:来源标题（冗余，检索展示用）"`
	Content   string `gorm:"type:text;not null;comment:切片正文"`
	CharCount int    `gorm:"not null;default:0;comment:切片字符数"`

	// SourceHash 来源内容指纹：标题+正文的 sha256，用于增量同步时跳过未变更的来源
	SourceHash string `gorm:"size:64;not null;default:'';index;comment:来源内容指纹"`
	// SourceUpdate 来源 updated_at（unix秒），用于水位增量同步
	SourceUpdate int64 `gorm:"not null;default:0;index;comment:来源更新时间"`

	Embedding  []float32 `gorm:"type:json;serializer:json;comment:向量（JSON数组）"`
	EmbedModel string    `gorm:"size:128;not null;default:'';comment:生成该向量的模型"`

	CreatedAt time.Time `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;comment:更新时间"`
}

func (AgentKnowledgeChunk) TableName() string {
	return "agent_knowledge_chunk"
}

// AgentSession 会话归属与摘要
type AgentSession struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;comment:自增序号，代表数据库记录条数"`
	SessionID int64     `gorm:"unique;not null;comment:会话雪花ID"`
	Title     string    `gorm:"size:128;not null;default:'';comment:会话标题"`
	UserID    string    `gorm:"size:64;not null;index:idx_agent_session_user_updated,priority:1;comment:用户ID"`
	CreatedAt time.Time `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;index:idx_agent_session_user_updated,priority:2;comment:更新时间"`
}

func (AgentSession) TableName() string { return "agent_session" }

type AgentSessionContent struct {
	ID             int64         `gorm:"primaryKey;autoIncrement;comment:自增序号"`
	SessionID      int64         `gorm:"not null;uniqueIndex:uk_agent_session_content_session;comment:会话雪花ID"`
	ChatContent    []ChatMessage `gorm:"column:chat_content;type:longtext;serializer:json;not null;comment:完整对话内容（JSON数组）"`
	ContentVersion int64         `gorm:"not null;default:1;comment:内容版本，用于防止旧快照覆盖新内容"`
	CreatedAt      time.Time     `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt      time.Time     `gorm:"autoUpdateTime;comment:更新时间"`
}

func (AgentSessionContent) TableName() string { return "agent_session_content" }

// ==================================================DTO===========================================================

// ArticleIndexSource 索引源的投影，避免把整表加载进内存
type ArticleIndexSource struct {
	ArticleID   int64
	Title       string
	Content     string
	Information string
	Tags        string // 原始 JSON 文本，由索引器自行解析
	Status      int8
	IsDeleted   bool
	UpdatedAt   int64
}

// ===================================================== agentcore =====================================================

const (
	EventSession = "session"
	EventSources = "sources"
	EventDelta   = "delta"
	EventDone    = "done"
	EventError   = "error"
)

type ChatMessage struct {
	Role    string      `json:"role"`
	Content string      `json:"content"`
	At      int64       `json:"at"`
	Sources []SourceRef `json:"sources,omitempty"`
}

type SourceRef struct {
	ArticleID  int64
	Title      string
	Snippet    string
	Score      float64
	ChunkIndex int
}

// Event 事件
type Event struct {
	Type      string
	SessionID int64
	MessageID string
	Detla     string
	Sources   []SourceRef
	Status    int
	Code      int64
	Message   string
}

type ChatResult struct {
	SessionID int64
	Content   string
	Sources   []SourceRef
}

// DeployRequest 模型配置请求 问答与向量各自携带一套凭证
type DeployRequest struct {
	Model            string // 问答服务商
	ModelName        string // 问答模型名
	ModelAPIKey      string // 问答密钥
	ModelBaseURL     string // 问答接口地址
	EmbeddingModel   string // 向量服务商 为空表示复用问答服务商
	EmbeddingName    string // 向量模型名 为空表示不启用向量检索
	EmbeddingAPIKey  string // 向量密钥 为空表示复用问答密钥
	EmbeddingBaseURL string // 向量接口地址 为空表示复用问答接口地址
	Operator         string
}

// DeployResult 模型配置结果
type DeployResult struct {
	Model          string
	ModelName      string
	EmbeddingModel string
	EmbeddingName  string
	NeedReindex    bool
	// EmbeddingWarning 向量模型探测失败的提示 非空表示配置已保存但向量检索暂不可用
	EmbeddingWarning string
}

type AgentStatus struct {
	Enabled        bool
	Configured     bool
	Model          string
	ModelName      string
	EmbeddingModel string
	EmbeddingName  string
}
