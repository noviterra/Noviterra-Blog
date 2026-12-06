package agentcore

type Event struct {
	Type      string
	SessionID string
	MessageID string
	Detla     string
	Sources   []SourceRef
	Status    int64
	Message   string
}

type SourceRef struct {
	ArticleID  int64
	Title      string
	Snippet    string
	Score      float64
	ChunkIndex int
}

type ChatResult struct {
	SessionID int64
	Content   string
	Sources   []SourceRef
}

type DeployRequest struct {
	Provider       string
	BaseURL        string
	APIKey         string
	Model          string
	EmbeddingModel string
	Operator       string
}

type DeployResult struct {
	Provider       string
	Model          string
	EmbeddingModel string
	NeedReindex    bool
}
