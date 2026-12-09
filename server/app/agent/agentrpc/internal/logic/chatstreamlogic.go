package logic

import (
	"Noviterra/server/app/model"
	"context"
	"errors"
	"strings"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	chatStreamServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	chatStreamCtxdata interface {
		StoreUserIDInContext(ctx context.Context, usserID string) context.Context
		GetUserIDFromContext(ctx context.Context) string
	}
	chatStreamAgentEngine interface {
		Stream(ctx context.Context, userID string,
			sessionID int64, query string, emit func(model.Event) error) error
	}
	ChatStreamLogic struct {
		ctx context.Context
		logx.Logger
		serviceTokenInterceptor chatStreamServiceTokenInterceptor
		ctxdata                 chatStreamCtxdata
		agentEngine             chatStreamAgentEngine
	}
)

func NewChatStreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatStreamLogic {
	return &ChatStreamLogic{
		ctx:                     ctx,
		Logger:                  logx.WithContext(ctx),
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		ctxdata:                 svcCtx.CtxData,
		agentEngine:             svcCtx.AgentEngine,
	}
}

// 流式对话 API层转SSE
func (l *ChatStreamLogic) ChatStream(in *agentrpc.ChatRequest, stream agentrpc.AgentService_ChatStreamServer) error {
	// go-zero只注册unary拦截器 流式RPC不受ServiceTokenInterceptor覆盖 这里自行校验
	ctx, err := l.authorize(l.ctx)
	if err != nil {
		l.Error("流式对话鉴权失败！",
			logx.Field("error", err),
		)
		return status.Error(codes.Unauthenticated, err.Error())
	}

	userID := l.ctxdata.GetUserIDFromContext(ctx)
	if userID == "" {
		l.Error("agentrpc/ChatStream：用户信息校验失败，上下文中的用户ID未空！",
			logx.Field("error", err),
		)
		return status.Error(codes.Unauthenticated, "用户未登录！")
	}
	if userID != in.User {
		l.Error("agentrpc/ChatStream：用户信息校验失败，传参ID与上下文ID不同！",
			logx.Field("param-user-id", in.User),
			logx.Field("context-user-id", userID),
		)
		return status.Error(codes.Unauthenticated, "用户信息异常，请联系管理员！")
	}

	return l.agentEngine.Stream(ctx, userID, in.SessionID, in.Query, func(event model.Event) error {
		return stream.Send(&agentrpc.ChatStreamEvent{
			Type:      event.Type,
			SessionID: event.SessionID,
			MessageID: event.MessageID,
			Delta:     event.Detla,
			Sources:   toProtoSources(event.Sources),
			Resp: &agentrpc.Response{
				Status:  int32(event.Status),
				Code:    event.Code,
				Message: event.Message,
			},
		})
	})
}

func (l *ChatStreamLogic) authorize(ctx context.Context) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx, errors.New("metadata数据丢失！")
	}

	tokens := md.Get("service-token")
	if len(tokens) == 0 || tokens[0] != l.serviceTokenInterceptor.GetServiceTokenInConf() {
		return ctx, errors.New("无效的service-token")
	}

	if ids := md.Get("user-id"); len(ids) > 0 && strings.TrimSpace(ids[0]) != "" {
		ctx = l.ctxdata.StoreUserIDInContext(ctx, strings.TrimSpace(ids[0]))
	}
	return ctx, nil
}
