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
	deployAgentEngine interface {
		Deploy(ctx context.Context, request model.DeployRequest) (*model.DeployResult, error)
	}
	DeployLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata     deployCtxdata
		agentEngine deployAgentEngine
	}
)

func NewDeployLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeployLogic {
	return &DeployLogic{
		ctx:         ctx,
		Logger:      logx.WithContext(ctx),
		ctxdata:     svcCtx.CtxData,
		agentEngine: svcCtx.AgentEngine,
	}
}

// 配置对话助手
func (l *DeployLogic) Deploy(in *agentrpc.DeployAgentRequest) (*agentrpc.Response, error) {
	resp := new(agentrpc.Response)

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Error("agentrpc/Deploy：身份校验失败，上下文中操作者的ID为空！")
		return failResponse(resp, "用户信息校验失败！", errcode.Unauthorized, errcode.Failed)
	}

	result, err := l.agentEngine.Deploy(l.ctx, model.DeployRequest{
		Provider:       in.Provider,
		BaseURL:        in.BaseURL,
		APIKey:         in.APIKey,
		Model:          in.Model,
		EmbeddingModel: in.EmbeddingModel,
		Operator:       operator,
	})
	if err != nil {
		l.Error("agentrpc/Deploy：模型配置保存失败！",
			logx.Field("error", err),
		)
		return failResponse(resp, err.Error(), errcode.InvalidParam, errcode.AgentDeployFail)
	}

	message := fmt.Sprintf("模型配置已保存：%s/%s", result.Provider, result.Model)
	if result.EmbeddingModel != "" {
		message += fmt.Sprintf("（向量模型：%s）", result.EmbeddingModel)
	}
	if result.NeedReindex {
		message += "。向量模型已变更，请调用 /novblog/agent/knowledge/sync 重建知识库"
	}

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
