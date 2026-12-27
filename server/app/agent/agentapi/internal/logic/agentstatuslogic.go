// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type AgentStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取站点助手状态
func NewAgentStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentStatusLogic {
	return &AgentStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentStatusLogic) AgentStatus() (resp *types.AgentStatusResponse, err error) {
	resp = new(types.AgentStatusResponse)
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
	)
	rep, err := l.svcCtx.AgentModel.GetAgentStatus(ctx, &agentrpc.AgentStatusRequest{})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("获取站点助手状态：RPC 调用失败",
			logx.Field("error", err),
		)
		return l.failResponse(resp, "读取站点助手状态失败", errcode.BadGateway)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		return l.failResponse(resp, rep.GetResp().GetMessage(), int(rep.GetResp().GetStatus()))
	}
	resp.Enabled = rep.GetEnabled()
	resp.Configured = rep.GetConfigured()
	resp.Model = rep.GetModel()
	resp.ModelName = rep.GetModelName()
	resp.EmbeddingModel = rep.GetEmbeddingModel()
	resp.EmbeddingName = rep.GetEmbeddingName()
	resp.Resp = types.Response{
		Status: errcode.RequestSuccess,
		Code:   errcode.Success,
	}
	return resp, nil
}

func (l *AgentStatusLogic) failResponse(
	resp *types.AgentStatusResponse,
	message string,
	status int,
) (*types.AgentStatusResponse, error) {
	resp.Resp = types.Response{
		Status:  status,
		Code:    errcode.Failed,
		Message: message,
	}
	return resp, nil
}
