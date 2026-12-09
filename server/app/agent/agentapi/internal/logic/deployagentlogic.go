// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeployAgentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 配置站点助手
func NewDeployAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeployAgentLogic {
	return &DeployAgentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeployAgentLogic) DeployAgent(req *types.DeployAgentRequest) (*types.Response, error) {
	resp := types.Response{
		Status:  errcode.NotImplemented,
		Code:    errcode.AgentNotImplemented,
		Message: "站点助手 HTTP 接口尚未接入",
	}
	if Validate.Struct(req) != nil {
		resp = types.Response{
			Status:  errcode.InvalidParam,
			Code:    errcode.AgentInvalidRequest,
			Message: "请求参数无效",
		}
	}
	l.Debugw("配置站点助手请求未执行",
		logx.Field("status", resp.Status),
		logx.Field("code", resp.Code),
	)
	return &resp, nil
}
