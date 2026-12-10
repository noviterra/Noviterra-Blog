package logic

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type agentLogRecorder struct {
	logx.Logger
	level   string
	message string
	fields  []logx.LogField
}

func (l *agentLogRecorder) Debugw(message string, fields ...logx.LogField) {
	l.level, l.message, l.fields = "debug", message, fields
}

func (l *agentLogRecorder) Errorw(message string, fields ...logx.LogField) {
	l.level, l.message, l.fields = "error", message, fields
}

func (l *agentLogRecorder) Infow(message string, fields ...logx.LogField) {
	l.level, l.message, l.fields = "info", message, fields
}

func (l *agentLogRecorder) assert(t *testing.T, level, field string, value any) {
	t.Helper()
	if l.level != level {
		t.Fatalf("log level = %q, want %q", l.level, level)
	}
	for _, entry := range l.fields {
		if entry.Key == field && entry.Value == value {
			return
		}
	}
	t.Fatalf("missing %s=%v in %v", field, value, l.fields)
}

const agentLogTestSensitive = "test-sensitive-payload"

type agentLogDependencies struct{}

func (agentLogDependencies) GetUserIDFromContext(context.Context) string { return "123456" }
func (agentLogDependencies) GetUserRoleFromContext(context.Context) int  { return 2 }
func (agentLogDependencies) GetServiceTokenInConf() string               { return agentLogTestSensitive }

func (agentLogDependencies) Chat(context.Context, *agentrpc.ChatRequest, ...grpc.CallOption) (*agentrpc.ChatResponse, error) {
	return &agentrpc.ChatResponse{
		SessionID: 42,
		Content:   agentLogTestSensitive,
		Resp: &agentrpc.Response{
			Status: errcode.RequestSuccess,
		},
	}, nil
}

func (agentLogDependencies) Deploy(context.Context, *agentrpc.DeployAgentRequest, ...grpc.CallOption) (*agentrpc.Response, error) {
	return nil, status.Error(codes.Unavailable, agentLogTestSensitive)
}

func (agentLogDependencies) SyncKnowledge(context.Context, *agentrpc.SyncKnowledgeRequest, ...grpc.CallOption) (*agentrpc.SyncKnowledgeResponse, error) {
	return &agentrpc.SyncKnowledgeResponse{
		FailedCount: 2,
		DurationMS:  1000,
		Resp: &agentrpc.Response{
			Status:  errcode.InternalError,
			Code:    errcode.AgentSyncFail,
			Message: agentLogTestSensitive,
		},
	}, nil
}

func TestAgentOperationLogs(t *testing.T) {
	deps := agentLogDependencies{}
	t.Run("chat result", func(t *testing.T) {
		logs := &agentLogRecorder{}
		logic := ChatLogic{
			Logger:                  logs,
			ctx:                     context.Background(),
			ctxdata:                 deps,
			serviceTokenInterceptor: deps,
			agentModel:              deps,
		}
		resp, err := logic.Chat(&types.ChatRequest{
			Query: agentLogTestSensitive,
			User:  "123456",
		})
		if err != nil || resp.Resp.Code != errcode.Success {
			t.Fatalf("unexpected chat response: %+v, %v", resp, err)
		}
		logs.assert(t, "info", "session-id", int64(42))
		assertAgentLogPayloadOmitted(t, logs)
	})
	t.Run("deploy transport failure", func(t *testing.T) {
		logs := &agentLogRecorder{}
		logic := DeployAgentLogic{
			Logger:                  logs,
			ctx:                     context.Background(),
			ctxdata:                 deps,
			serviceTokenInterceptor: deps,
			agentModel:              deps,
		}
		req := &types.DeployAgentRequest{
			APIKey: agentLogTestSensitive,
		}
		resp, err := logic.DeployAgent(req)
		if err != nil || resp.Status != errcode.InvalidParam {
			t.Fatalf("unexpected validation response: %+v, %v", resp, err)
		}
		logs.assert(t, "debug", "rule", "required")
		assertAgentLogPayloadOmitted(t, logs)

		req.BaseURL = "https://example.invalid"
		req.Model = "test-model"
		req.Provider = "test-provider"
		resp, err = logic.DeployAgent(req)
		if err != nil || resp.Status != errcode.BadGateway {
			t.Fatalf("unexpected deploy response: %+v, %v", resp, err)
		}
		logs.assert(t, "error", "grpc-code", codes.Unavailable.String())
		assertAgentLogPayloadOmitted(t, logs)
	})
	t.Run("partial knowledge sync", func(t *testing.T) {
		logs := &agentLogRecorder{}
		logic := SyncKnowledgeLogic{
			Logger:                  logs,
			ctx:                     context.Background(),
			ctxdata:                 deps,
			serviceTokenInterceptor: deps,
			agentModel:              deps,
		}
		resp, err := logic.SyncKnowledge(&types.SyncKnowledgeRequest{
			Full: true,
		})
		if err != nil || resp.Resp.Code != errcode.AgentSyncFail {
			t.Fatalf("unexpected sync response: %+v, %v", resp, err)
		}
		logs.assert(t, "error", "failed-count", int64(2))
		logs.assert(t, "error", "full", true)
		assertAgentLogPayloadOmitted(t, logs)
	})
}

func assertAgentLogPayloadOmitted(t *testing.T, logs *agentLogRecorder) {
	t.Helper()
	if strings.Contains(fmt.Sprint(logs.message, logs.fields), agentLogTestSensitive) {
		t.Fatal("sensitive payload appeared in the business log")
	}
}
