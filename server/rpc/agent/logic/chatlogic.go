package logic

import (
	"context"
	"fmt"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type ChatLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatLogic {
	return &ChatLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 对话
func (l *ChatLogic) Chat(in *agentrpc.ChatRequest) (*agentrpc.ChatResponse, error) {
	resp := new(agentrpc.ChatResponse)

	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Debug("站点助手对话：上下文缺少用户 ID",
			zap.Any("session-id", in.GetSessionID()),
		)
		return l.failChatResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}
	if userID != in.User {
		l.Error("站点助手对话：请求用户与上下文用户不一致",
			zap.Any("user-id", userID),
			zap.Any("session-id", in.GetSessionID()),
		)
		return l.failChatResponse(resp, "用户信息异常，请联系管理员！", errcode.Unauthorized, errcode.Failed)
	}

	result, err := l.svcCtx.AgentEngine.Chat(l.ctx, userID, in.SessionID, in.Query)
	if err != nil {
		l.Error("站点助手对话：生成回答失败",
			zap.Any("user-id", userID),
			zap.Any("session-id", in.GetSessionID()),
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)
		return l.failChatResponse(resp, err.Error(), errcode.ServiceUnavail, errcode.Failed)
	}

	l.Debug("站点助手回答生成完成",
		zap.Any("user-id", userID),
		zap.Any("session-id", result.SessionID),
		zap.Any("source-count", len(result.Sources)),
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
