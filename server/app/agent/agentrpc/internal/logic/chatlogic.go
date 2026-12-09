package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	chatCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	chatAgentEngine interface {
		Chat(ctx context.Context, userID string, sessionID int64, query string) (*model.ChatResult, error)
	}
	ChatLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata     chatCtxdata
		agentEngine chatAgentEngine
	}
)

func NewChatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatLogic {
	return &ChatLogic{
		ctx:         ctx,
		Logger:      logx.WithContext(ctx),
		ctxdata:     svcCtx.CtxData,
		agentEngine: svcCtx.AgentEngine,
	}
}

// 对话
func (l *ChatLogic) Chat(in *agentrpc.ChatRequest) (*agentrpc.ChatResponse, error) {
	resp := new(agentrpc.ChatResponse)

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Error("agentrpc/Chat：校验用户信息失败，上下文中用户ID为空！")
		return l.failChatResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}
	if userID != in.User {
		l.Error("agentrpc/Chat：校验用户信息失败，传参用户ID与上下文中用户ID不同！",
			logx.Field("param-user-id", in.User),
			logx.Field("context-user-id", userID),
		)
		return l.failChatResponse(resp, "用户信息异常，请联系管理员！", errcode.Unauthorized, errcode.Failed)
	}

	result, err := l.agentEngine.Chat(l.ctx, userID, in.SessionID, in.Query)
	if err != nil {
		return l.failChatResponse(resp, err.Error(), errcode.InvalidParam, errcode.Failed)
	}

	return l.successResponse(resp, result)
}

func (l *ChatLogic) failChatResponse(resp *agentrpc.ChatResponse,
	msg string, status int32, code int64) (*agentrpc.ChatResponse, error) {
	resp.Resp = &agentrpc.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *ChatLogic) successResponse(resp *agentrpc.ChatResponse,
	result *model.ChatResult) (*agentrpc.ChatResponse, error) {
	resp.Resp = &agentrpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "回答完成！",
	}

	resp.SessionID = result.SessionID
	resp.Content = result.Content
	resp.Soureces = toProtoSources(result.Sources)

	return resp, nil
}
