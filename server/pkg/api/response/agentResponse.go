package response

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
)

type AgentResponse struct {
}

func NewAgentResponse() *AgentResponse {
	return &AgentResponse{}
}

// SuccessResponse 封装基础Response响应并返回
func (ar *AgentResponse) SuccessResponse(resp *agentrpc.Response, msg string) (*agentrpc.Response, error) {
	if resp == nil {
		resp = new(agentrpc.Response)
	}
	resp.Message = msg
	resp.Code = errcode.Success
	resp.Status = errcode.RequestSuccess

	return resp, nil
}

// FailResponse 返回错误提示而非错误本身
func (ar *AgentResponse) FailResponse(resp *agentrpc.Response, msg string, status int32, code int64) (*agentrpc.Response, error) {
	if resp == nil {
		resp = new(agentrpc.Response)
	}
	resp.Message = msg
	resp.Code = code
	resp.Status = status

	return resp, nil
}

// FailResponseWithErr 返回错误本身 rpc层返回error api层不会收到结构体中的内容
func (ar *AgentResponse) FailResponseWithErr(resp *agentrpc.Response, err error) (*agentrpc.Response, error) {
	if resp == nil {
		resp = new(agentrpc.Response)
	}

	return resp, err
}

// SuccessInputBlogDataResponse 封装InputBlogDataResponse
func (ar *AgentResponse) SuccessInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
	msg string, blogID, chunkCount, embeddedCount int64) (*agentrpc.InputBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.InputBlogDataResponse)
	}

	resp.BlogID = blogID
	resp.ChunkCount = chunkCount
	resp.EmbeddedCount = embeddedCount
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}
	return resp, nil
}

// FailInputBlogDataResponse 封装InputBlogDataResponse失败状态
func (ar *AgentResponse) FailInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
	msg string, status int32, code int64) (*agentrpc.InputBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.InputBlogDataResponse)
	}

	resp.BlogID = 0
	resp.ChunkCount = 0
	resp.EmbeddedCount = 0
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}
	return resp, nil
}

// SuccessListBlogDataResponse 封装ListBlogDataResponse，切片记录按一行一项返回。
func (ar *AgentResponse) SuccessListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
	msg string, chunks []model.AgentKnowledgeChunk) (*agentrpc.ListBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.ListBlogDataResponse)
	}

	blogs := make([]*agentrpc.BlogDataItem, 0, len(chunks))
	for _, chunk := range chunks {
		blogs = append(blogs, &agentrpc.BlogDataItem{
			BlogID:     chunk.SourceID,
			ChunkIndex: int32(chunk.ChunkIndex),
			Title:      chunk.Title,
			Content:    chunk.Content,
		})
	}
	resp.Blogs = blogs
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}
	return resp, nil
}

// FailListBlogDataResponse 封装ListBlogDataResponse失败状态
func (ar *AgentResponse) FailListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
	msg string, status int32, code int64) (*agentrpc.ListBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.ListBlogDataResponse)
	}

	resp.Blogs = []*agentrpc.BlogDataItem{}
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}
	return resp, nil
}

// SuccessDeleteBlogDataResponse 封装DeleteBlogDataResponse
func (ar *AgentResponse) SuccessDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
	msg string, blogID int64) (*agentrpc.DeleteBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.DeleteBlogDataResponse)
	}

	resp.BlogID = blogID
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}
	return resp, nil
}

// FailDeleteBlogDataResponse 封装DeleteBlogDataResponse失败状态
func (ar *AgentResponse) FailDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
	msg string, status int32, code int64) (*agentrpc.DeleteBlogDataResponse, error) {
	if resp == nil {
		resp = new(agentrpc.DeleteBlogDataResponse)
	}

	resp.BlogID = 0
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}
	return resp, nil
}

// SuccessListUserSessionsResponse 封装ListUserSessionsResponse
func (ar *AgentResponse) SuccessListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
	msg string, sessions []*agentrpc.AgentSessionItem) (*agentrpc.ListUserSessionsResponse, error) {
	if resp == nil {
		resp = new(agentrpc.ListUserSessionsResponse)
	}
	if sessions == nil {
		sessions = []*agentrpc.AgentSessionItem{}
	}

	resp.Sessions = sessions
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

// FailListUserSessionsResponse 不携带err
func (ar *AgentResponse) FailListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
	msg string, status int32, code int64) (*agentrpc.ListUserSessionsResponse, error) {
	if resp == nil {
		resp = new(agentrpc.ListUserSessionsResponse)
	}

	resp.Sessions = nil
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

// FailListUserSessionsResponseWithErr 携带err
func (ar *AgentResponse) FailListUserSessionsResponseWithErr(resp *agentrpc.ListUserSessionsResponse,
	err error) (*agentrpc.ListUserSessionsResponse, error) {
	if resp == nil {
		resp = new(agentrpc.ListUserSessionsResponse)
	}

	return resp, err
}

// SuccessGetSessionDetailResponse 封装GetSessionDetailResponse 会话消息在此完成结构转换
func (ar *AgentResponse) SuccessGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
	msg string, sessionID int64, title string, messages []model.ChatMessage) (*agentrpc.GetSessionDetailResponse, error) {
	if resp == nil {
		resp = new(agentrpc.GetSessionDetailResponse)
	}
	if resp.Session == nil {
		resp.Session = new(agentrpc.AgentSessionDetail)
	}

	sessionMessages := make([]*agentrpc.ChatMessage, 0, len(messages))
	for _, message := range messages {
		sources := make([]*agentrpc.SourceRef, 0, len(message.Sources))
		for _, source := range message.Sources {
			sources = append(sources, &agentrpc.SourceRef{
				ArticleID:  source.ArticleID,
				Title:      source.Title,
				Snippet:    source.Snippet,
				Score:      source.Score,
				ChunkIndex: int32(source.ChunkIndex),
			})
		}

		sessionMessages = append(sessionMessages, &agentrpc.ChatMessage{
			Role:    message.Role,
			Content: message.Content,
			At:      message.At,
			Sources: sources,
		})
	}

	resp.Session.SessionID = sessionID
	resp.Session.Title = title
	resp.Session.Messages = sessionMessages

	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

// FailGetSessionDetailResponse 不携带err
func (ar *AgentResponse) FailGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
	msg string, status int32, code int64) (*agentrpc.GetSessionDetailResponse, error) {
	if resp == nil {
		resp = new(agentrpc.GetSessionDetailResponse)
	}

	resp.Session = nil
	resp.Resp = &agentrpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

// FailGetSessionDetailResponseWithErr 携带err
func (ar *AgentResponse) FailGetSessionDetailResponseWithErr(resp *agentrpc.GetSessionDetailResponse,
	err error) (*agentrpc.GetSessionDetailResponse, error) {
	if resp == nil {
		resp = new(agentrpc.GetSessionDetailResponse)
	}

	return resp, err
}
