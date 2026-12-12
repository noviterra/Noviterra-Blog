package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	deployCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deployIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	deployAgentEngine interface {
		Deploy(ctx context.Context, request model.DeployRequest) (*model.DeployResult, error)
	}
	DeployLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata     deployCtxdata
		identity    deployIdentityRepository
		agentEngine deployAgentEngine
	}
)

func NewDeployLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeployLogic {
	return &DeployLogic{
		ctx:         ctx,
		Logger:      logx.WithContext(ctx),
		ctxdata:     svcCtx.CtxData,
		identity:    svcCtx.IdentityRepository,
		agentEngine: svcCtx.AgentEngine,
	}
}

// 配置对话助手
func (l *DeployLogic) Deploy(in *agentrpc.DeployAgentRequest) (*agentrpc.Response, error) {
	resp := new(agentrpc.Response)

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debugw("配置站点助手：上下文缺少操作者 ID")
		return failResponse(resp, "用户信息校验失败！", errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identity.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("配置站点助手：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return failResponse(resp, "读取操作者权限失败！", errcode.InternalError, errcode.AgentDeployFail)
	}
	if role < model.RoleSuperAdmin {
		l.Errorw("配置站点助手：操作者权限不足",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return failResponse(resp, "权限不足，无法配置站点助手！", errcode.Forbidden, errcode.AgentDeployFail)
	}

	result, err := l.agentEngine.Deploy(l.ctx, model.DeployRequest{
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
		l.Errorw("配置站点助手：模型配置失败",
			logx.Field("user-id", operator),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
		)
		return failResponse(resp, err.Error(), errcode.InvalidParam, errcode.AgentDeployFail)
	}

	message := fmt.Sprintf("模型配置已保存：%s/%s", result.Model, result.ModelName)
	if result.EmbeddingName != "" {
		message += fmt.Sprintf("（向量模型：%s/%s）", result.EmbeddingModel, result.EmbeddingName)
	}
	if result.NeedReindex {
		message += "。向量模型已变更，请调用 /novblog/agent/knowledge/sync 重建知识库"
	}
	if result.EmbeddingWarning != "" {
		message += "。" + result.EmbeddingWarning
	}

	l.Infow("模型配置已保存",
		logx.Field("user-id", operator),
		logx.Field("has-embedding-model", result.EmbeddingName != ""),
		logx.Field("embedding-warning", result.EmbeddingWarning != ""),
		logx.Field("need-reindex", result.NeedReindex),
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
