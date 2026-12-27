// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ChatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发起一次请求
func NewChatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatLogic {
	return &ChatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChatLogic) Chat(req *types.ChatRequest) (*types.ChatResponse, error) {
	resp := new(types.ChatResponse)

	if validateErr := Validate.Struct(*req); validateErr != nil {
		logValidationFailure(l.Logger, "站点助手对话：参数校验失败", validateErr)
		return l.failChatResponse(resp, validationMessage(validateErr),
			errcode.InvalidParam, errcode.Failed)
	}

	applicantID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if applicantID == "" {
		l.Debugw("站点助手对话：未获取到登录用户",
			logx.Field("session-id", req.SessionID),
		)
		return l.failChatResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}
	if applicantID != req.User {
		l.Errorw("站点助手对话：请求用户与登录用户不一致",
			logx.Field("user-id", applicantID),
			logx.Field("session-id", req.SessionID),
		)
		return l.failChatResponse(resp, "用户信息异常，请联系管理员", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", applicantID,
	)

	rep, callErr := l.svcCtx.AgentModel.Chat(ctx, &agentrpc.ChatRequest{
		SessionID: req.SessionID,
		Query:     strings.TrimSpace(req.Query),
		User:      applicantID,
	})
	if callErr != nil {
		l.Errorw("站点助手对话：RPC 调用失败",
			logx.Field("rpc", "Chat"),
			logx.Field("user-id", applicantID),
			logx.Field("session-id", req.SessionID),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return l.failChatResponse(resp, "站点助手服务暂时不可用", errcode.BadGateway, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("站点助手对话：RPC 返回业务失败",
			logx.Field("rpc", "Chat"),
			logx.Field("user-id", applicantID),
			logx.Field("session-id", req.SessionID),
			logx.Field("status", rep.Resp.Status),
			logx.Field("code", rep.Resp.Code),
		)
		return l.failChatResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	l.Infow("站点助手对话完成",
		logx.Field("user-id", applicantID),
		logx.Field("session-id", rep.GetSessionID()),
		logx.Field("source-count", len(rep.GetSoureces())),
	)
	return l.successChatResponse(resp, rep)
}

func (l *ChatLogic) failChatResponse(resp *types.ChatResponse, msg string, status, code int) (*types.ChatResponse, error) {
	if resp == nil {
		resp = new(types.ChatResponse)
	}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *ChatLogic) successChatResponse(resp *types.ChatResponse, rep *agentrpc.ChatResponse) (*types.ChatResponse, error) {
	if resp == nil {
		resp = new(types.ChatResponse)
	}

	resp.Resp = types.Response{
		Status:  int(rep.Resp.Status),
		Code:    int(rep.Resp.Code),
		Message: "助手回复完成！",
	}

	resp.SessionID = rep.SessionID
	resp.Content = rep.Content
	resp.Sources = toSources(rep.Soureces)

	return resp, nil
}
