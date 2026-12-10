package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"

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
		l.Debugw("站点助手对话：上下文缺少用户 ID",
			logx.Field("session-id", in.GetSessionID()),
		)
		return l.failChatResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}
	if userID != in.User {
		l.Errorw("站点助手对话：请求用户与上下文用户不一致",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
		)
		return l.failChatResponse(resp, "用户信息异常，请联系管理员！", errcode.Unauthorized, errcode.Failed)
	}

	result, err := l.agentEngine.Chat(l.ctx, userID, in.SessionID, in.Query)
	if err != nil {
		l.Errorw("站点助手对话：生成回答失败",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
		)
		return l.failChatResponse(resp, err.Error(), errcode.ServiceUnavail, errcode.Failed)
	}

	l.Debugw("站点助手回答生成完成",
		logx.Field("user-id", userID),
		logx.Field("session-id", result.SessionID),
		logx.Field("source-count", len(result.Sources)),
	)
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
