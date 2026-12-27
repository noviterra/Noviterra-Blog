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

type SetAgentEnabledLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 开启或关闭站点助手
func NewSetAgentEnabledLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAgentEnabledLogic {
	return &SetAgentEnabledLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetAgentEnabledLogic) SetAgentEnabled(req *types.SetAgentEnabledRequest) (resp *types.AgentStatusResponse, err error) {
	resp = new(types.AgentStatusResponse)
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	role := l.svcCtx.CtxData.GetUserRoleFromContext(l.ctx)
	if operator == "" {
		return l.failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized)
	}
	if role < 2 {
		l.Infow("切换站点助手状态：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
			logx.Field("enabled", req.Enabled),
		)
		return l.failResponse(resp, "仅超级管理员可以开启或关闭站点助手！", errcode.Forbidden)
	}
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", operator,
	)
	rep, err := l.svcCtx.AgentModel.SetAgentEnabled(ctx, &agentrpc.SetAgentEnabledRequest{
		Enabled: req.Enabled,
	})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("切换站点助手状态：RPC 调用失败",
			logx.Field("user-id", operator),
			logx.Field("enabled", req.Enabled),
			logx.Field("error", err),
		)
		return l.failResponse(resp, "切换站点助手状态失败", errcode.BadGateway)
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

func (l *SetAgentEnabledLogic) failResponse(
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
