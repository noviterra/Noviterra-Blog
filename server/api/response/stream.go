package response

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	types "Noviterra/server/api/dto/agent"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"github.com/gin-gonic/gin"
)

const (
	SSEEventDone  = "done"
	SSEEventError = "error"
)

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
		Status:    event.GetResp().GetStatus(),
		Code:      event.GetResp().GetCode(),
		Message:   event.GetResp().GetMessage(),
	}

	if sources := event.Sources; len(sources) > 0 {
		payload.Sources = toSources(sources)
	}

	return payload
}

// Stream 让事件和心跳按顺序写入连接。
type Stream struct {
	writer gin.ResponseWriter
	mu     sync.Mutex
	closed bool
}

func NewStream(c *gin.Context) *Stream {
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.Writer.Flush()

	return &Stream{writer: c.Writer}
}

func (s *Stream) Send(event *agentrpc.ChatStreamEvent) error {
	return s.send(toStreamPayload(event))
}

func (s *Stream) Error(status int, message string) {
	_ = s.send(streamPayload{
		Type:    SSEEventError,
		Status:  int32(status),
		Code:    errcode.Failed,
		Message: message,
	})
}

func (s *Stream) send(payload streamPayload) error {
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
	s.writer.Flush()
	return nil
}

func (s *Stream) Heartbeat(ctx context.Context, interval time.Duration) func() {
	if interval <= 0 {
		return func() {}
	}

	done := make(chan struct{})
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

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
				s.writer.Flush()
				s.mu.Unlock()
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			// 保证 Gin 回收连接前，心跳协程已经停止写入。
			<-stopped
		})
	}
}
