package logic

import (
	"context"
	"fmt"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type DeployLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeployLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeployLogic {
	return &DeployLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 配置对话助手
func (l *DeployLogic) Deploy(in *agentrpc.DeployAgentRequest) (*agentrpc.Response, error) {
	resp := new(agentrpc.Response)

	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debug("配置站点助手：上下文缺少操作者 ID")
		return failResponse(resp, "用户信息校验失败！", errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("配置站点助手：读取操作者权限失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return failResponse(resp, "读取操作者权限失败！", errcode.InternalError, errcode.AgentDeployFail)
	}
	if role < model.RoleSuperAdmin {
		l.Error("配置站点助手：操作者权限不足",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)
		return failResponse(resp, "权限不足，无法配置站点助手！", errcode.Forbidden, errcode.AgentDeployFail)
	}

	result, err := l.svcCtx.AgentEngine.Deploy(l.ctx, model.DeployRequest{
		Model:            in.Model,
		ModelName:        in.ModelName,
		ModelAPIKey:      in.ModelAPIKey,
		ModelBaseURL:     in.ModelBaseURL,
		EmbeddingModel:   in.EmbeddingModel,
		EmbeddingName:    in.EmbeddingName,
		EmbeddingAPIKey:  in.EmbeddingAPIKey,
		EmbeddingBaseURL: in.EmbeddingBaseURL,
		Operator:         operator,
	})
	if err != nil {
		l.Error("配置站点助手：模型配置失败",
			zap.Any("user-id", operator),
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)
		return failResponse(resp, err.Error(), errcode.InvalidParam, errcode.AgentDeployFail)
	}

	message := fmt.Sprintf("模型配置已保存：%s/%s", result.Model, result.ModelName)
	if result.EmbeddingName != "" {
		message += fmt.Sprintf("（向量模型：%s/%s）", result.EmbeddingModel, result.EmbeddingName)
	}
	if result.NeedReindex {
		message += "。向量模型已变更，请调用 /api/agent/knowledge/sync 重建知识库"
	}
	if result.EmbeddingWarning != "" {
		message += "。" + result.EmbeddingWarning
	}

	l.Info("模型配置已保存",
		zap.Any("user-id", operator),
		zap.Any("has-embedding-model", result.EmbeddingName != ""),
		zap.Any("embedding-warning", result.EmbeddingWarning != ""),
		zap.Any("need-reindex", result.NeedReindex),
	)
	return successResponse(resp, message)
}

func failResponse(resp *agentrpc.Response, msg string, status int32, code int64) (*agentrpc.Response, error) {
	resp.Code = code
	resp.Status = status
	resp.Message = msg

	return resp, nil
}

func successResponse(resp *agentrpc.Response, msg string) (*agentrpc.Response, error) {
	resp.Message = msg
	resp.Status = errcode.RequestSuccess
	resp.Code = errcode.Success

	return resp, nil
}
