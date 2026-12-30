package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	types "Noviterra/server/api/dto/agent"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AgentAPI struct {
	Base
	Client        agentrpc.AgentServiceClient
	StreamTimeout int64
	Heartbeat     int64
}

func (a *AgentAPI) AgentStatus(c *gin.Context) {
	ctx := a.publicContext(c)

	rep, err := a.Client.GetAgentStatus(ctx, &agentrpc.AgentStatusRequest{})
	if err != nil || rep.GetResp() == nil {
		a.Error("获取站点助手状态：RPC 调用失败",
			zap.Any("error", err),
		)

		response.FailAgentStatus(c, "读取站点助手状态失败", errcode.BadGateway)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		response.FailAgentStatus(c, rep.GetResp().GetMessage(), int(rep.GetResp().GetStatus()))
		return
	}

	response.AgentStatus(c, rep)
}

func (a *AgentAPI) Chat(c *gin.Context) {
	req := new(types.ChatRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("站点助手对话：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		logValidationFailure(a.Logger, "站点助手对话：参数校验失败", validateErr)

		response.FailChat(c, validationMessage(validateErr), errcode.InvalidParam, errcode.Failed)
		return
	}

	applicantID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if applicantID == "" {
		a.Debug("站点助手对话：未获取到登录用户",
			zap.Any("session-id", req.SessionID),
		)

		response.FailChat(c, "用户未登录！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if applicantID != req.User {
		a.Error("站点助手对话：请求用户与登录用户不一致",
			zap.Any("user-id", applicantID),
			zap.Any("session-id", req.SessionID),
		)

		response.FailChat(c, "用户信息异常，请联系管理员", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := a.userContext(c, applicantID)

	rep, callErr := a.Client.Chat(ctx, &agentrpc.ChatRequest{
		SessionID: req.SessionID,
		Query:     strings.TrimSpace(req.Query),
		User:      applicantID,
	})
	if callErr != nil {
		a.Error("站点助手对话：RPC 调用失败",
			zap.Any("rpc", "Chat"),
			zap.Any("user-id", applicantID),
			zap.Any("session-id", req.SessionID),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.FailChat(c, "站点助手服务暂时不可用", errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		a.Error("站点助手对话：RPC 返回业务失败",
			zap.Any("rpc", "Chat"),
			zap.Any("user-id", applicantID),
			zap.Any("session-id", req.SessionID),
			zap.Any("status", rep.Resp.Status),
			zap.Any("code", rep.Resp.Code),
		)

		response.FailChat(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	a.Info("站点助手对话完成",
		zap.Any("user-id", applicantID),
		zap.Any("session-id", rep.GetSessionID()),
		zap.Any("source-count", len(rep.GetSoureces())),
	)

	response.Chat(c, rep)
}

func (a *AgentAPI) ChatStream(c *gin.Context) {
	req := new(types.ChatRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("站点助手流式对话：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	query := strings.TrimSpace(req.Query)
	if query == "" {
		response.Code(c, "问题不能为空！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 在写头之前鉴权
	userID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		a.Debug("站点助手对话：未获取到登录用户",
			zap.Any("session-id", req.SessionID),
		)

		response.Code(c, "用户未登录！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if userID != req.User {
		a.Error("站点助手对话：请求用户与登录用户不一致",
			zap.Any("context-user-id", userID),
			zap.Any("param-user-id", req.User),
			zap.Any("session-id", req.SessionID),
		)

		response.Code(c, "用户信息异常，请联系管理员！", errcode.Unauthorized, errcode.Failed)
		return
	}

	stream := response.NewStream(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), a.streamTimeout())
	defer cancel()

	outCtx := metadata.AppendToOutgoingContext(ctx,
		"service-token", a.Tokens.ServiceToken,
		"user-id", userID,
	)

	client, err := a.Client.ChatStream(outCtx, &agentrpc.ChatRequest{
		SessionID: req.SessionID,
		Query:     query,
		User:      userID,
	})
	if err != nil {
		a.Sugar().Errorf("建立对话流失败：%v", err)
		stream.Error(errcode.BadGateway, "站点助手暂时不可用："+err.Error())
		return
	}

	stopHeartbeat := stream.Heartbeat(ctx, a.heartbeatInterval())
	defer stopHeartbeat()

	for {
		event, err := client.Recv()
		if errors.Is(err, io.EOF) {
			return
		}

		if err != nil {
			switch {
			case c.Request.Context().Err() != nil:
				return
			case errors.Is(ctx.Err(), context.DeadlineExceeded):
				stream.Error(errcode.GatewayTimeout, "回答超时，请重试或把问题拆小一些")
			default:
				a.Sugar().Errorf("对话流中断：%v", err)
				stream.Error(errcode.BadGateway, "对话中断："+err.Error())
			}
			return
		}

		if err := stream.Send(event); err != nil {
			return
		}

		if kind := event.GetType(); kind == response.SSEEventDone || kind == response.SSEEventError {
			return
		}
	}
}

func (a *AgentAPI) ListAgentSessions(c *gin.Context) {
	// 会话列表与用户绑定 登录态由鉴权中间件写入上下文
	userID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		a.Debug("站点助手会话列表：身份校验失败")

		response.FailListAgentSessions(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := a.userContext(c, userID)

	rep, err := a.Client.ListUserSessions(ctx, &agentrpc.ListUserSessionsRequest{
		UserID: userID,
	})
	if err != nil {
		a.Error("站点助手会话列表：RPC 调用失败",
			zap.Any("rpc", "ListUserSessions"),
			zap.Any("user-id", userID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailListAgentSessions(c, "服务错误："+err.Error(), errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailListAgentSessions(c, "会话列表加载失败", errcode.InternalError, errcode.Failed)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		a.Error("站点助手会话列表：RPC 返回业务失败",
			zap.Any("rpc", "ListUserSessions"),
			zap.Any("user-id", userID),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailListAgentSessions(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	a.Info("站点助手会话列表获取成功",
		zap.Any("user-id", userID),
		zap.Any("session-count", len(rep.GetSessions())),
	)

	response.ListAgentSessions(c, rep)
}

func (a *AgentAPI) GetAgentSessionDetail(c *gin.Context) {
	req := new(types.GetAgentSessionDetailRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	// 路径参数与基础参数校验 会话归属与详情数据由rpc层负责
	if validateErr := check.Struct(req); validateErr != nil {
		logValidationFailure(a.Logger, "站点助手会话详情：参数校验失败", validateErr)

		response.FailAgentSessionDetail(c, validationMessage(validateErr), errcode.InvalidParam, errcode.Failed)
		return
	}

	userID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		a.Debug("站点助手会话详情：身份校验失败",
			zap.Any("session-id", req.SessionID),
		)

		response.FailAgentSessionDetail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := a.userContext(c, userID)

	rep, err := a.Client.GetSessionDetail(ctx, &agentrpc.GetSessionDetailRequest{
		SessionID: req.SessionID,
		UserID:    userID,
	})
	if err != nil {
		a.Error("站点助手会话详情：RPC 调用失败",
			zap.Any("rpc", "GetSessionDetail"),
			zap.Any("user-id", userID),
			zap.Any("session-id", req.SessionID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailAgentSessionDetail(c, "服务错误："+err.Error(), errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailAgentSessionDetail(c, "会话详情加载失败", errcode.InternalError, errcode.Failed)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		a.Error("站点助手会话详情：RPC 返回业务失败",
			zap.Any("rpc", "GetSessionDetail"),
			zap.Any("user-id", userID),
			zap.Any("session-id", req.SessionID),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailAgentSessionDetail(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	if rep.GetSession() == nil {
		response.FailAgentSessionDetail(c, "会话详情加载失败", errcode.InternalError, errcode.Failed)
		return
	}

	a.Info("站点助手会话详情获取成功",
		zap.Any("user-id", userID),
		zap.Any("session-id", req.SessionID),
		zap.Any("message-count", len(rep.GetSession().GetMessages())),
	)

	response.AgentSessionDetail(c, rep)
}

func (a *AgentAPI) DeployAgent(c *gin.Context) {
	req := new(types.DeployAgentRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("配置站点助手：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		logValidationFailure(a.Logger, "配置站点助手：参数校验失败", validateErr)

		response.Code(c, validationMessage(validateErr), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 管理员校验（中间件已完成登录态校验，这里再校验角色）
	id := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if id == "" || role == -1 {
		a.Debug("配置站点助手：身份校验失败",
			zap.Any("user-id", id),
			zap.Any("role", role),
		)

		response.Code(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		a.Info("配置站点助手：拒绝非超级管理员操作",
			zap.Any("user-id", id),
			zap.Any("role", role),
		)

		response.Code(c, "权限不足，无法配置站点助手！", errcode.Forbidden, errcode.Failed)
		return
	}

	ctx := a.userContext(c, id)

	rep, callErr := a.Client.Deploy(ctx, &agentrpc.DeployAgentRequest{
		Model:            strings.TrimSpace(req.Model),
		ModelName:        strings.TrimSpace(req.ModelName),
		ModelAPIKey:      strings.TrimSpace(req.ModelAPIKey),
		ModelBaseURL:     strings.TrimSpace(req.ModelBaseURL),
		EmbeddingModel:   strings.TrimSpace(req.EmbeddingModel),
		EmbeddingName:    strings.TrimSpace(req.EmbeddingName),
		EmbeddingAPIKey:  strings.TrimSpace(req.EmbeddingAPIKey),
		EmbeddingBaseURL: strings.TrimSpace(req.EmbeddingBaseURL),
	})
	if callErr != nil {
		a.Error("配置站点助手：RPC 调用失败",
			zap.Any("rpc", "Deploy"),
			zap.Any("user-id", id),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.Code(c, "服务错误："+callErr.Error(), errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.GetCode() != errcode.Success {
		a.Error("配置站点助手：RPC 返回业务失败",
			zap.Any("rpc", "Deploy"),
			zap.Any("user-id", id),
			zap.Any("status", rep.GetStatus()),
			zap.Any("code", rep.GetCode()),
		)

		response.Code(c, rep.GetMessage(), int(rep.GetStatus()), errcode.Failed)
		return
	}

	a.Info("站点助手配置成功",
		zap.Any("user-id", id),
		zap.Any("role", role),
	)

	response.Code(c, rep.GetMessage(), errcode.RequestSuccess, errcode.Success)
}

func (a *AgentAPI) SetAgentEnabled(c *gin.Context) {
	req := new(types.SetAgentEnabledRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	operator := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if operator == "" {
		response.FailAgentStatus(c, "未登录，身份验证失败！", errcode.Unauthorized)
		return
	}

	if role < 2 {
		a.Info("切换站点助手状态：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
			zap.Any("enabled", req.Enabled),
		)

		response.FailAgentStatus(c, "仅超级管理员可以开启或关闭站点助手！", errcode.Forbidden)
		return
	}

	ctx := a.userContext(c, operator)

	rep, err := a.Client.SetAgentEnabled(ctx, &agentrpc.SetAgentEnabledRequest{
		Enabled: req.Enabled,
	})
	if err != nil || rep.GetResp() == nil {
		a.Error("切换站点助手状态：RPC 调用失败",
			zap.Any("user-id", operator),
			zap.Any("enabled", req.Enabled),
			zap.Any("error", err),
		)

		response.FailAgentStatus(c, "切换站点助手状态失败", errcode.BadGateway)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		response.FailAgentStatus(c, rep.GetResp().GetMessage(), int(rep.GetResp().GetStatus()))
		return
	}

	response.AgentStatus(c, rep)
}

func (a *AgentAPI) SyncKnowledge(c *gin.Context) {
	req := new(types.SyncKnowledgeRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("同步知识库：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	id := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if id == "" || role == -1 {
		a.Debug("同步知识库：身份校验失败",
			zap.Any("user-id", id),
			zap.Any("role", role),
		)

		response.FailSyncKnowledge(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		a.Info("同步知识库：拒绝非超级管理员操作",
			zap.Any("user-id", id),
			zap.Any("role", role),
			zap.Any("full", req.Full),
		)

		response.FailSyncKnowledge(c, "权限不足，无法重建知识库！", errcode.Forbidden, errcode.Failed)
		return
	}

	ctx := a.userContext(c, id)

	rep, callErr := a.Client.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{
		Full: req.Full,
	})
	if callErr != nil {
		a.Error("同步知识库：RPC 调用失败",
			zap.Any("rpc", "SyncKnowledge"),
			zap.Any("user-id", id),
			zap.Any("full", req.Full),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.FailSyncKnowledge(c, callErr.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		a.Error("同步知识库：RPC 返回业务失败",
			zap.Any("rpc", "SyncKnowledge"),
			zap.Any("user-id", id),
			zap.Any("full", req.Full),
			zap.Any("status", rep.Resp.Status),
			zap.Any("code", rep.Resp.Code),
			zap.Any("failed-count", rep.GetFailedCount()),
			zap.Any("duration-ms", rep.GetDurationMS()),
		)

		response.FailSyncKnowledge(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	a.Info("知识库同步完成",
		zap.Any("user-id", id),
		zap.Any("full", req.Full),
		zap.Any("article-count", rep.GetArticleCount()),
		zap.Any("chunk-count", rep.GetChunkCount()),
		zap.Any("duration-ms", rep.GetDurationMS()),
	)

	response.SyncKnowledge(c, rep)
}

func (a *AgentAPI) InputBlogData(c *gin.Context) {
	req := new(types.InputBlogDataRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("输入知识库内容：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	if req == nil {
		response.FailInputBlogData(c, "请求参数不能为空！", errcode.InvalidParam, errcode.AgentInvalidRequest)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		logValidationFailure(a.Logger, "输入知识库内容：参数校验失败", validateErr)

		response.FailInputBlogData(
			c,
			validationMessage(validateErr),
			errcode.InvalidParam,
			errcode.AgentInvalidRequest,
		)
		return
	}

	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		a.Debug("输入知识库内容：标题或正文为空")

		response.FailInputBlogData(c, "标题和正文不能为空！", errcode.InvalidParam, errcode.AgentInvalidRequest)
		return
	}

	operator := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if operator == "" || role == -1 {
		a.Debug("输入知识库内容：身份校验失败",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)

		response.FailInputBlogData(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		a.Info("输入知识库内容：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)

		response.FailInputBlogData(c, "权限不足，无法输入知识库内容！", errcode.Forbidden, errcode.AgentBlogInputFail)
		return
	}

	ctx := a.userContext(c, operator)

	rep, callErr := a.Client.InputBlogData(ctx, &agentrpc.InputBlogDataRequest{
		Title:   title,
		Content: content,
	})
	if callErr != nil {
		a.Error("输入知识库内容：RPC 调用失败",
			zap.Any("rpc", "InputBlogData"),
			zap.Any("user-id", operator),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.FailInputBlogData(c, "知识库内容输入服务暂不可用！", errcode.BadGateway, errcode.AgentBlogInputFail)
		return
	}

	if rep == nil || rep.GetResp() == nil {
		a.Error("输入知识库内容：RPC 响应缺少状态",
			zap.Any("rpc", "InputBlogData"),
			zap.Any("user-id", operator),
		)

		response.FailInputBlogData(c, "知识库内容输入失败！", errcode.InternalError, errcode.AgentBlogInputFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		a.Error("输入知识库内容：RPC 返回业务失败",
			zap.Any("rpc", "InputBlogData"),
			zap.Any("user-id", operator),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailInputBlogData(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	if rep.GetBlogID() <= 0 {
		a.Error("输入知识库内容：RPC 响应缺少有效BlogID",
			zap.Any("rpc", "InputBlogData"),
			zap.Any("user-id", operator),
		)

		response.FailInputBlogData(c, "知识库内容输入失败！", errcode.InternalError, errcode.AgentBlogInputFail)
		return
	}

	a.Info("输入知识库内容成功",
		zap.Any("user-id", operator),
		zap.Any("role", role),
		zap.Any("blog-id", rep.GetBlogID()),
		zap.Any("chunk-count", rep.GetChunkCount()),
		zap.Any("embedded-count", rep.GetEmbeddedCount()),
	)

	response.InputBlogData(c, rep)
}

func (a *AgentAPI) ListBlogData(c *gin.Context) {
	operator := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if operator == "" || role == -1 {
		a.Debug("获取知识库输入列表：身份校验失败",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)

		response.FailListBlogData(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		a.Info("获取知识库输入列表：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)

		response.FailListBlogData(c, "权限不足，无法查看知识库内容！", errcode.Forbidden, errcode.AgentBlogListFail)
		return
	}

	ctx := a.userContext(c, operator)

	rep, callErr := a.Client.ListBlogData(ctx, &agentrpc.ListBlogDataRequest{})
	if callErr != nil {
		a.Error("获取知识库输入列表：RPC 调用失败",
			zap.Any("rpc", "ListBlogData"),
			zap.Any("user-id", operator),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.FailListBlogData(c, "知识库内容查询服务暂不可用！", errcode.BadGateway, errcode.AgentBlogListFail)
		return
	}

	if rep == nil || rep.GetResp() == nil {
		a.Error("获取知识库输入列表：RPC 响应缺少状态",
			zap.Any("rpc", "ListBlogData"),
			zap.Any("user-id", operator),
		)

		response.FailListBlogData(c, "读取知识库内容失败！", errcode.InternalError, errcode.AgentBlogListFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		a.Error("获取知识库输入列表：RPC 返回业务失败",
			zap.Any("rpc", "ListBlogData"),
			zap.Any("user-id", operator),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailListBlogData(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	a.Info("获取知识库输入列表成功",
		zap.Any("user-id", operator),
		zap.Any("role", role),
		zap.Any("blog-chunk-count", len(rep.GetBlogs())),
	)

	response.ListBlogData(c, rep)
}

func (a *AgentAPI) DeleteBlogData(c *gin.Context) {
	req := new(types.DeleteBlogDataRequest)
	if err := c.ShouldBindUri(req); err != nil {
		a.Debug("删除知识库内容：请求解析失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)

		response.BadRequest(c)
		return
	}

	if req == nil {
		response.FailDeleteBlogData(c, "请求参数不能为空！", errcode.InvalidParam, errcode.AgentInvalidRequest)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		logValidationFailure(a.Logger, "删除知识库内容：参数校验失败", validateErr)

		response.FailDeleteBlogData(
			c,
			validationMessage(validateErr),
			errcode.InvalidParam,
			errcode.AgentInvalidRequest,
		)
		return
	}

	operator := a.CtxData.GetUserIDFromContext(c.Request.Context())
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if operator == "" || role == -1 {
		a.Debug("删除知识库内容：身份校验失败",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)

		response.FailDeleteBlogData(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		a.Info("删除知识库内容：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
			zap.Any("blog-id", req.BlogID),
		)

		response.FailDeleteBlogData(c, "权限不足，无法删除知识库内容！", errcode.Forbidden, errcode.AgentBlogDeleteFail)
		return
	}

	ctx := a.userContext(c, operator)

	rep, callErr := a.Client.DeleteBlogData(ctx, &agentrpc.DeleteBlogDataRequest{
		BlogID: req.BlogID,
	})
	if callErr != nil {
		a.Error("删除知识库内容：RPC 调用失败",
			zap.Any("rpc", "DeleteBlogData"),
			zap.Any("user-id", operator),
			zap.Any("blog-id", req.BlogID),
			zap.Any("grpc-code", status.Code(callErr).String()),
		)

		response.FailDeleteBlogData(c, "知识库内容删除服务暂不可用！", errcode.BadGateway, errcode.AgentBlogDeleteFail)
		return
	}

	if rep == nil || rep.GetResp() == nil {
		a.Error("删除知识库内容：RPC 响应缺少状态",
			zap.Any("rpc", "DeleteBlogData"),
			zap.Any("user-id", operator),
			zap.Any("blog-id", req.BlogID),
		)

		response.FailDeleteBlogData(c, "删除知识库内容失败！", errcode.InternalError, errcode.AgentBlogDeleteFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		a.Error("删除知识库内容：RPC 返回业务失败",
			zap.Any("rpc", "DeleteBlogData"),
			zap.Any("user-id", operator),
			zap.Any("blog-id", req.BlogID),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailDeleteBlogData(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	a.Info("删除知识库内容成功",
		zap.Any("user-id", operator),
		zap.Any("role", role),
		zap.Any("blog-id", rep.GetBlogID()),
	)

	response.DeleteBlogData(c, rep)
}

const (
	defaultStreamTimeout = 180 * time.Second
	defaultHeartbeat     = 15 * time.Second
)

// 流式回复

func (a *AgentAPI) streamTimeout() time.Duration {
	if seconds := a.StreamTimeout; seconds > 0 {
		return time.Duration(seconds) * time.Second
	}

	return defaultStreamTimeout
}

func (a *AgentAPI) heartbeatInterval() time.Duration {
	if seconds := a.Heartbeat; seconds > 0 {
		return time.Duration(seconds) * time.Second
	}

	return defaultHeartbeat
}
