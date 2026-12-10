// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	chatStreamCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	chatStreamServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	chatStreamAgentModel interface {
		ChatStream(ctx context.Context, in *agentrpc.ChatRequest,
			opts ...grpc.CallOption) (agentrpc.AgentService_ChatStreamClient, error)
	}
	ChatStreamLogic struct {
		logx.Logger
		ctx                     context.Context
		svcCtx                  *svc.ServiceContext
		ctxdata                 chatStreamCtxdata
		serviceTokenInterceptor chatStreamServiceTokenInterceptor
		agentModel              chatStreamAgentModel
	}
)

const (
	defaultStreamTimeout = 180 * time.Second
	defaultHeartbeat     = 15 * time.Second
)

// 流式回复
func NewChatStreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatStreamLogic {
	return &ChatStreamLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		svcCtx:                  svcCtx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *ChatStreamLogic) ChatStream(req *types.ChatRequest, w http.ResponseWriter) error {
	query := strings.TrimSpace(req.Query)
	if query == "" {
		writeStreamError(w, errcode.InvalidParam, "问题不能为空！")
		return nil
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeStreamError(w, errcode.InternalError, "当前服务不支持流式响应")
		return nil
	}

	// 在写头之前鉴权
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Debugw("站点助手对话：未获取到登录用户",
			logx.Field("session-id", req.SessionID),
		)
		writeStreamError(w, errcode.Unauthorized, "用户未登录！")
		return nil
	}
	if userID != req.User {
		l.Errorw("站点助手对话：请求用户与登录用户不一致",
			logx.Field("context-user-id", userID),
			logx.Field("param-user-id", req.User),
			logx.Field("session-id", req.SessionID),
		)
		writeStreamError(w, errcode.Unauthorized, "用户信息异常，请联系管理员！")
		return nil
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	stream := newSSEStream(w, flusher)

	ctx, cancel := context.WithTimeout(l.ctx, l.streamTimeout())
	defer cancel()

	outCtx := metadata.AppendToOutgoingContext(ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	client, err := l.agentModel.ChatStream(outCtx, &agentrpc.ChatRequest{
		SessionID: req.SessionID,
		Query:     query,
		User:      userID,
	})
	if err != nil {
		l.Errorf("建立对话流失败：%v", err)
		_ = stream.send(streamPayload{
			Type:    SSEEventError,
			Status:  errcode.BadGateway,
			Code:    errcode.Failed,
			Message: "站点助手暂时不可用：" + err.Error(),
		})
		return nil
	}

	stopHeartbeat := stream.heartbeat(ctx, l.heartbeatInterval())
	defer stopHeartbeat()

	for {
		event, err := client.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			switch {
			case l.ctx.Err() != nil:
				return nil
			case errors.Is(ctx.Err(), context.DeadlineExceeded):
				_ = stream.send(streamPayload{
					Type:    SSEEventError,
					Status:  errcode.GatewayTimeout,
					Code:    errcode.Failed,
					Message: "回答超时，请重试或把问题拆小一些",
				})
			default:
				l.Errorf("对话流中断：%v", err)
				_ = stream.send(streamPayload{
					Type:    SSEEventError,
					Status:  errcode.BadGateway,
					Code:    errcode.Failed,
					Message: "对话中断：" + err.Error(),
				})
			}
			return nil
		}

		if err := stream.send(toStreamPayload(event)); err != nil {
			return nil
		}

		if kind := event.GetType(); kind == SSEEventDone || kind == SSEEventError {
			return nil
		}
	}

	return nil
}

func (l *ChatStreamLogic) streamTimeout() time.Duration {
	if seconds := l.svcCtx.Config.Agent.StreamTimeout; seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return defaultStreamTimeout
}

func (l *ChatStreamLogic) heartbeatInterval() time.Duration {
	if seconds := l.svcCtx.Config.Agent.Heartbeat; seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return defaultHeartbeat
}

// ========================================================= SSE ========================================================

type streamPayload struct {
	Type      string         `json:"type"`
	SessionID int64          `json:"session_id,omitempty"`
	MessageID string         `json:"message_id,omitempty"`
	Delta     string         `json:"delta,omitempty"`
	Sources   []types.Source `json:"sources,omitempty"`
	Status    int32          `json:"status"`
	Code      int64          `json:"code"`
	Message   string         `json:"message,omitempty"`
}

func toStreamPayload(event *agentrpc.ChatStreamEvent) streamPayload {
	payload := streamPayload{
		Type:      event.Type,
		SessionID: event.SessionID,
		MessageID: event.MessageID,
		Delta:     event.Delta,
		Status:    event.Resp.Status,
		Code:      event.Resp.Code,
		Message:   event.Resp.Message,
	}
	if sources := event.Sources; len(sources) > 0 {
		payload.Sources = toSources(sources)
	}
	return payload
}

func writeStreamError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(types.Response{
		Status:  status,
		Code:    errcode.Failed,
		Message: message,
	})
}

// sseStream 串行化写帧+心跳
type sseStream struct {
	writer  http.ResponseWriter
	flusher http.Flusher
	mu      sync.Mutex
	closed  bool
}

func newSSEStream(writer http.ResponseWriter, flusher http.Flusher) *sseStream {
	return &sseStream{
		writer:  writer,
		flusher: flusher,
	}
}

func (s *sseStream) send(payload streamPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化事件失败：%w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("SSE 连接已关闭")
	}

	if _, err := fmt.Fprintf(s.writer, "data:%s\n\n", data); err != nil {
		s.closed = true
		return err
	}
	s.flusher.Flush()
	return nil
}

func (s *sseStream) heartbeat(ctx context.Context, interval time.Duration) func() {
	if interval <= 0 {
		return func() {}
	}

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.mu.Lock()
				if s.closed {
					s.mu.Unlock()
					return
				}
				if _, err := io.WriteString(s.writer, ": ping\n\n"); err != nil {
					s.closed = true
					s.mu.Unlock()
					return
				}
				s.flusher.Flush()
				s.mu.Unlock()
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() { close(done) })
	}
}
