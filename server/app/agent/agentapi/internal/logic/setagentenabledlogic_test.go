package logic

import (
	"context"
	"testing"

	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

type enabledTestCtxData struct {
	id   string
	role int
}

func (c enabledTestCtxData) GetUserIDFromContext(context.Context) string { return c.id }
func (c enabledTestCtxData) GetUserRoleFromContext(context.Context) int  { return c.role }

type enabledTestServiceToken struct{}

func (enabledTestServiceToken) GetServiceTokenInConf() string { return "service-token" }

type enabledTestAgent struct {
	called bool
}

func (a *enabledTestAgent) SetAgentEnabled(
	context.Context,
	*agentrpc.SetAgentEnabledRequest,
	...grpc.CallOption,
) (*agentrpc.AgentStatusResponse, error) {
	a.called = true
	return &agentrpc.AgentStatusResponse{
		Enabled:    true,
		Configured: true,
		Resp: &agentrpc.Response{
			Status: errcode.RequestSuccess,
			Code:   errcode.Success,
		},
	}, nil
}

func TestSetAgentEnabledRequiresSuperAdmin(t *testing.T) {
	agent := new(enabledTestAgent)
	logic := SetAgentEnabledLogic{
		Logger:       logx.WithContext(context.Background()),
		ctx:          context.Background(),
		ctxdata:      enabledTestCtxData{id: "123456", role: 1},
		agentModel:   agent,
		serviceToken: enabledTestServiceToken{},
	}
	resp, err := logic.SetAgentEnabled(&types.SetAgentEnabledRequest{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Resp.Status != errcode.Forbidden || agent.called {
		t.Fatalf("non-super-admin should be rejected: %+v called=%v", resp, agent.called)
	}
}

func TestSetAgentEnabledAllowsSuperAdmin(t *testing.T) {
	agent := new(enabledTestAgent)
	logic := SetAgentEnabledLogic{
		Logger:       logx.WithContext(context.Background()),
		ctx:          context.Background(),
		ctxdata:      enabledTestCtxData{id: "123456", role: 2},
		agentModel:   agent,
		serviceToken: enabledTestServiceToken{},
	}
	resp, err := logic.SetAgentEnabled(&types.SetAgentEnabledRequest{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Resp.Code != errcode.Success || !agent.called {
		t.Fatalf("super-admin call failed: %+v called=%v", resp, agent.called)
	}
}
