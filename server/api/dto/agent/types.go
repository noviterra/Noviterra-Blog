package agent

import "Noviterra/server/api/dto"

type AgentSessionDetail struct {
	SessionID int64         `json:"session_id"`
	Title     string        `json:"title"`
	Messages  []ChatMessage `json:"messages"`
}

type AgentSessionItem struct {
	SessionID int64  `json:"session_id"`
	Title     string `json:"title"`
	CreatedAt int64  `json:"created_at"`
}

type AgentStatusResponse struct {
	Enabled        bool     `json:"enabled"`
	Configured     bool     `json:"configured"`
	Model          string   `json:"model"`
	ModelName      string   `json:"model_name"`
	EmbeddingModel string   `json:"embedding_model"`
	EmbeddingName  string   `json:"embedding_name"`
	Resp           Response `json:"response"`
}

type BlogDataItem struct {
	BlogID     string `json:"blog_id"`
	ChunkIndex int32  `json:"chunk_index"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

type ChatMessage struct {
	Role    string      `json:"role"`
	Content string      `json:"content"`
	At      int64       `json:"at"`
	Sources []SourceRef `json:"sources,omitempty"`
}

type ChatRequest struct {
	SessionID int64  `json:"session_id"`
	Query     string `json:"query" validate:"required"`
	User      string `json:"user"`
}

type ChatResponse struct {
	Content   string   `json:"content"`
	SessionID int64    `json:"session_id"`
	Sources   []Source `json:"sources"`
	Resp      Response `json:"response"`
}

type DeleteBlogDataRequest struct {
	BlogID int64 `uri:"blog_id" json:"blog_id" validate:"required,gt=0"`
}

type DeleteBlogDataResponse struct {
	BlogID string   `json:"blog_id"`
	Resp   Response `json:"response"`
}

type DeployAgentRequest struct {
	Model            string `json:"model" validate:"required"`
	ModelName        string `json:"model_name" validate:"required"`
	ModelAPIKey      string `json:"model_api_key" validate:"required"`
	ModelBaseURL     string `json:"model_base_url" validate:"required"`
	EmbeddingModel   string `json:"embedding_model"`
	EmbeddingName    string `json:"embedding_name"`
	EmbeddingAPIKey  string `json:"embedding_api_key"`
	EmbeddingBaseURL string `json:"embedding_base_url"`
}

type GetAgentSessionDetailRequest struct {
	SessionID int64 `uri:"session_id" json:"session_id" validate:"required,gt=0"`
}

type GetAgentSessionDetailResponse struct {
	Session AgentSessionDetail `json:"session"`
	Resp    Response           `json:"response"`
}

type InputBlogDataRequest struct {
	Title   string `json:"title" validate:"required,max=255"`
	Content string `json:"content" validate:"required"`
}

type InputBlogDataResponse struct {
	BlogID        string   `json:"blog_id"`
	ChunkCount    int64    `json:"chunk_count"`
	EmbeddedCount int64    `json:"embedded_count"`
	Resp          Response `json:"response"`
}

type ListAgentSessionsResponse struct {
	Sessions []AgentSessionItem `json:"sessions"`
	Resp     Response           `json:"response"`
}

type ListBlogDataResponse struct {
	Blogs []BlogDataItem `json:"blogs"`
	Resp  Response       `json:"response"`
}

type Response = dto.CodeResponse

type SetAgentEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type Source struct {
	ArticleID  int64   `json:"article_id"`
	Title      string  `json:"title"`
	Snippet    string  `json:"snippet"`
	Score      float64 `json:"score"`
	ChunkIndex int32   `json:"chunk_index"`
}

type SourceRef struct {
	ArticleID  int64   `json:"article_id"`
	Title      string  `json:"title"`
	Snippet    string  `json:"snippet"`
	Score      float64 `json:"score"`
	ChunkIndex int     `json:"chunk_index"`
}

type SyncKnowledgeRequest struct {
	Full bool `json:"full"`
}

type SyncKnowledgeResponse struct {
	ArticleCount  int64    `json:"article_count"`
	ChunkCount    int64    `json:"chunk_count"`
	EmbeddedCount int64    `json:"embedded_count"`
	SkippedCount  int64    `json:"skipped_count"`
	FailedCount   int64    `json:"failed_count"`
	DurationMS    int64    `json:"duration_ms"`
	Resp          Response `json:"response"`
}
