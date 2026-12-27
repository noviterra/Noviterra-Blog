package logic

import (
	"context"
	"fmt"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAgentStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentStatusLogic {
	return &GetAgentStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 获取助手运行状态
func (l *GetAgentStatusLogic) GetAgentStatus(in *agentrpc.AgentStatusRequest) (*agentrpc.AgentStatusResponse, error) {
	status, err := l.svcCtx.AgentEngine.Status(l.ctx)
	if err != nil {
		l.Errorw("获取站点助手状态失败",
			logx.Field("error-type", fmt.Sprintf("%T", err)),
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
