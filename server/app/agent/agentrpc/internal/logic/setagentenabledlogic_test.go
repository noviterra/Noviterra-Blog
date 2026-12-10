package logic

import (
	"context"
	"testing"

	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type setEnabledTestCtxData struct {
	id string
}

func (c setEnabledTestCtxData) GetUserIDFromContext(context.Context) string { return c.id }

type setEnabledTestIdentity struct {
	role int
}

func (i setEnabledTestIdentity) GetUserRole(context.Context, string) (int, error) {
	return i.role, nil
}

type setEnabledTestEngine struct {
	called bool
}

func (e *setEnabledTestEngine) SetEnabled(
	context.Context,
	bool,
) (*model.AgentStatus, error) {
	e.called = true
	return &model.AgentStatus{
		Enabled:    true,
		Configured: true,
	}, nil
}

func TestRPCSetAgentEnabledRequiresSuperAdmin(t *testing.T) {
	engine := new(setEnabledTestEngine)
	logic := SetAgentEnabledLogic{
		Logger:      logx.WithContext(context.Background()),
		ctx:         context.Background(),
		agentEngine: engine,
		ctxdata:     setEnabledTestCtxData{id: "123456"},
		identity:    setEnabledTestIdentity{role: 1},
	}
	resp, err := logic.SetAgentEnabled(&agentrpc.SetAgentEnabledRequest{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Resp.Status != errcode.Forbidden || engine.called {
		t.Fatalf("non-super-admin should be rejected: %+v called=%v", resp, engine.called)
	}
}

func TestRPCSetAgentEnabledAllowsSuperAdmin(t *testing.T) {
	engine := new(setEnabledTestEngine)
	logic := SetAgentEnabledLogic{
		Logger:      logx.WithContext(context.Background()),
		ctx:         context.Background(),
		agentEngine: engine,
		ctxdata:     setEnabledTestCtxData{id: "123456"},
		identity:    setEnabledTestIdentity{role: 2},
	}
	resp, err := logic.SetAgentEnabled(&agentrpc.SetAgentEnabledRequest{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Resp.Code != errcode.Success || !engine.called {
		t.Fatalf("super-admin call failed: %+v called=%v", resp, engine.called)
	}
}
