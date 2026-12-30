package logic

import (
	"context"
	"fmt"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type GetAgentStatusLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentStatusLogic {
	return &GetAgentStatusLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 获取助手运行状态
func (l *GetAgentStatusLogic) GetAgentStatus(in *agentrpc.AgentStatusRequest) (*agentrpc.AgentStatusResponse, error) {
	status, err := l.svcCtx.AgentEngine.Status(l.ctx)
	if err != nil {
		l.Error("获取站点助手状态失败",
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)
		return &agentrpc.AgentStatusResponse{
			Resp: &agentrpc.Response{
				Status:  errcode.InternalError,
				Code:    errcode.GetUserInfoFail,
				Message: "读取站点助手状态失败",
			},
		}, nil
	}

	return &agentrpc.AgentStatusResponse{
		Enabled:        status.Enabled,
		Configured:     status.Configured,
		Model:          status.Model,
		ModelName:      status.ModelName,
		EmbeddingModel: status.EmbeddingModel,
		EmbeddingName:  status.EmbeddingName,
		Resp: &agentrpc.Response{
			Status: errcode.RequestSuccess,
			Code:   errcode.Success,
		},
	}, nil
}
