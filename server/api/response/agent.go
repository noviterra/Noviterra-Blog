package response

import (
	"net/http"
	"strconv"

	types "Noviterra/server/api/dto/agent"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"github.com/gin-gonic/gin"
)

func toSourceRefs(refs []*agentrpc.SourceRef) []types.SourceRef {
	if len(refs) == 0 {
		return nil
	}

	result := make([]types.SourceRef, 0, len(refs))
	for _, ref := range refs {
		result = append(result, types.SourceRef{
			ArticleID:  ref.ArticleID,
			Title:      ref.Title,
			Snippet:    ref.Snippet,
			Score:      ref.Score,
			ChunkIndex: int(ref.ChunkIndex),
		})
	}

	return result
}

func toSources(sources []*agentrpc.Source) []types.Source {
	result := make([]types.Source, 0, len(sources))
	for _, source := range sources {
		result = append(result, types.Source{
			ArticleID:  source.ArticleID,
			Title:      source.Title,
			Snippet:    source.Snippet,
			Score:      source.Score,
			ChunkIndex: source.ChunkIndex,
		})
	}

	return result
}

func AgentStatus(c *gin.Context, rep *agentrpc.AgentStatusResponse) {
	write(c, http.StatusOK, types.AgentStatusResponse{
		Enabled:        rep.GetEnabled(),
		Configured:     rep.GetConfigured(),
		Model:          rep.GetModel(),
		ModelName:      rep.GetModelName(),
		EmbeddingModel: rep.GetEmbeddingModel(),
		EmbeddingName:  rep.GetEmbeddingName(),
		Resp:           codeSuccess(""),
	})
}

func FailAgentStatus(c *gin.Context, message string, status int) {
	write(c, status, types.AgentStatusResponse{
		Resp: coded(message, status, errcode.Failed),
	})
}

func InputBlogData(c *gin.Context, rep *agentrpc.InputBlogDataResponse) {
	write(c, http.StatusOK, types.InputBlogDataResponse{
		BlogID:        strconv.FormatInt(rep.GetBlogID(), 10),
		ChunkCount:    rep.GetChunkCount(),
		EmbeddedCount: rep.GetEmbeddedCount(),
		Resp:          codeSuccess("知识库内容输入完成！"),
	})
}

func FailInputBlogData(c *gin.Context, msg string, status, code int) {
	write(c, status, types.InputBlogDataResponse{
		Resp: coded(msg, status, code),
	})
}

func ListBlogData(c *gin.Context, rep *agentrpc.ListBlogDataResponse) {
	resp := new(types.ListBlogDataResponse)

	blogs := make([]types.BlogDataItem, 0, len(rep.GetBlogs()))
	for _, item := range rep.GetBlogs() {
		blogs = append(blogs, types.BlogDataItem{
			BlogID:     strconv.FormatInt(item.GetBlogID(), 10),
			ChunkIndex: item.GetChunkIndex(),
			Title:      item.GetTitle(),
			Content:    item.GetContent(),
		})
	}

	resp.Blogs = blogs

	resp.Resp = codeSuccess("知识库内容加载完成！")

	write(c, http.StatusOK, resp)
}

func FailListBlogData(c *gin.Context, msg string, status, code int) {
	write(c, status, types.ListBlogDataResponse{
		Blogs: []types.BlogDataItem{},
		Resp:  coded(msg, status, code),
	})
}

func DeleteBlogData(c *gin.Context, rep *agentrpc.DeleteBlogDataResponse) {
	write(c, http.StatusOK, types.DeleteBlogDataResponse{
		BlogID: strconv.FormatInt(rep.GetBlogID(), 10),
		Resp:   codeSuccess("知识库内容删除完成！"),
	})
}

func FailDeleteBlogData(c *gin.Context, msg string, status, code int) {
	write(c, status, types.DeleteBlogDataResponse{
		Resp: coded(msg, status, code),
	})
}

func SyncKnowledge(c *gin.Context, rep *agentrpc.SyncKnowledgeResponse) {
	resp := new(types.SyncKnowledgeResponse)

	resp.ArticleCount = rep.GetArticleCount()
	resp.ChunkCount = rep.GetChunkCount()
	resp.EmbeddedCount = rep.GetEmbeddedCount()
	resp.SkippedCount = rep.GetSkippedCount()
	resp.FailedCount = rep.GetFailedCount()
	resp.DurationMS = rep.GetDurationMS()

	resp.Resp = coded("知识库建立完成！", int(rep.Resp.Status), int(rep.Resp.Code))

	write(c, http.StatusOK, resp)
}

func FailSyncKnowledge(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.SyncKnowledgeResponse{
		Resp: coded(msg, status, code),
	})
}

func Chat(c *gin.Context, rep *agentrpc.ChatResponse) {
	resp := new(types.ChatResponse)

	resp.Resp = coded("助手回复完成！", int(rep.Resp.Status), int(rep.Resp.Code))

	resp.SessionID = rep.SessionID
	resp.Content = rep.Content
	resp.Sources = toSources(rep.Soureces)

	write(c, resp.Resp.Status, resp)
}

func FailChat(c *gin.Context, msg string, status, code int) {
	write(c, status, types.ChatResponse{
		Resp: coded(msg, status, code),
	})
}

func ListAgentSessions(c *gin.Context, rep *agentrpc.ListUserSessionsResponse) {
	resp := new(types.ListAgentSessionsResponse)

	// 数据映射
	sessions := make([]types.AgentSessionItem, 0, len(rep.GetSessions()))
	for _, session := range rep.GetSessions() {
		sessions = append(sessions, types.AgentSessionItem{
			SessionID: session.GetSessionID(),
			Title:     session.GetTitle(),
			CreatedAt: session.GetCreatedAt(),
		})
	}

	resp.Sessions = sessions

	resp.Resp = codeSuccess("会话列表加载完成！")

	write(c, resp.Resp.Status, resp)
}

func FailListAgentSessions(c *gin.Context, msg string, status, code int) {
	write(c, status, types.ListAgentSessionsResponse{
		Sessions: []types.AgentSessionItem{},
		Resp:     coded(msg, status, code),
	})
}

func AgentSessionDetail(c *gin.Context, rep *agentrpc.GetSessionDetailResponse) {
	resp := new(types.GetAgentSessionDetailResponse)

	// 数据映射
	messages := make([]types.ChatMessage, 0, len(rep.GetSession().GetMessages()))
	for _, message := range rep.GetSession().GetMessages() {
		messages = append(messages, types.ChatMessage{
			Role:    message.GetRole(),
			Content: message.GetContent(),
			At:      message.GetAt(),
			Sources: toSourceRefs(message.GetSources()),
		})
	}

	resp.Session = types.AgentSessionDetail{
		SessionID: rep.GetSession().GetSessionID(),
		Title:     rep.GetSession().GetTitle(),
		Messages:  messages,
	}

	resp.Resp = codeSuccess("对话加载完成！")

	write(c, resp.Resp.Status, resp)
}

func FailAgentSessionDetail(c *gin.Context, msg string, status, code int) {
	write(c, status, types.GetAgentSessionDetailResponse{
		Resp: coded(msg, status, code),
	})
}
