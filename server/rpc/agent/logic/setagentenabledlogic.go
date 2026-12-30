package logic

import (
	"context"
	"errors"

	"Noviterra/server/domain/model"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type SetAgentEnabledLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetAgentEnabledLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAgentEnabledLogic {
	return &SetAgentEnabledLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 开启或关闭助手对话
func (l *SetAgentEnabledLogic) SetAgentEnabled(in *agentrpc.SetAgentEnabledRequest) (*agentrpc.AgentStatusResponse, error) {
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		return l.fail(errcode.Unauthorized, "用户信息校验失败！")
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("切换站点助手状态：读取操作者权限失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return l.fail(errcode.InternalError, "读取操作者权限失败！")
	}
	if role < model.RoleSuperAdmin {
		l.Error("切换站点助手状态：操作者权限不足",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)
		return l.fail(errcode.Forbidden, "仅超级管理员可以开启或关闭站点助手！")
	}

	status, err := l.svcCtx.AgentEngine.SetEnabled(l.ctx, in.Enabled)
	if errors.Is(err, repo.ErrModelConfigMissing) {
		return l.fail(errcode.InvalidParam, "请先完成站点助手模型配置")
	}
	if err != nil {
		l.Error("切换站点助手状态失败",
			zap.Any("user-id", operator),
			zap.Any("enabled", in.Enabled),
			zap.Any("error", err),
		)
		return l.fail(errcode.InternalError, "切换站点助手状态失败")
	}
	l.Info("切换站点助手状态成功",
		zap.Any("user-id", operator),
		zap.Any("enabled", status.Enabled),
	)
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

func (l *SetAgentEnabledLogic) fail(status int32, message string) (*agentrpc.AgentStatusResponse, error) {
	return &agentrpc.AgentStatusResponse{
		Resp: &agentrpc.Response{
			Status:  status,
			Code:    errcode.Failed,
			Message: message,
		},
	}, nil
}
