// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"context"
	"strings"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	deployCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	deployServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	deployAgentModel interface {
		Deploy(ctx context.Context, in *agentrpc.DeployAgentRequest, opts ...grpc.CallOption) (*agentrpc.Response, error)
	}
	DeployAgentLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 deployCtxdata
		serviceTokenInterceptor deployServiceTokenInterceptor
		agentModel              deployAgentModel
	}
)

// 配置站点助手
func NewDeployAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeployAgentLogic {
	return &DeployAgentLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *DeployAgentLogic) DeployAgent(req *types.DeployAgentRequest) (*types.Response, error) {
	resp := new(types.Response)

	if validateErr := Validate.Struct(*req); validateErr != nil {
		logValidationFailure(l.Logger, "配置站点助手：参数校验失败", validateErr)
		return failResponse(resp, validationMessage(validateErr), errcode.InvalidParam, errcode.Failed)
	}

	// 管理员校验（中间件已完成登录态校验，这里再校验角色）
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if id == "" || role == -1 {
		l.Debugw("配置站点助手：身份校验失败",
			logx.Field("user-id", id),
			logx.Field("role", role),
		)
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Infow("配置站点助手：拒绝非超级管理员操作",
			logx.Field("user-id", id),
			logx.Field("role", role),
		)
		return failResponse(resp, "权限不足，无法配置站点助手！", errcode.Forbidden, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, callErr := l.agentModel.Deploy(ctx, &agentrpc.DeployAgentRequest{
		Model:            strings.TrimSpace(req.Model),
		ModelName:        strings.TrimSpace(req.ModelName),
		ModelAPIKey:      strings.TrimSpace(req.ModelAPIKey),
		ModelBaseURL:     strings.TrimSpace(req.ModelBaseURL),
		EmbeddingModel:   strings.TrimSpace(req.EmbeddingModel),
		EmbeddingName:    strings.TrimSpace(req.EmbeddingName),
		EmbeddingAPIKey:  strings.TrimSpace(req.EmbeddingAPIKey),
		EmbeddingBaseURL: strings.TrimSpace(req.EmbeddingBaseURL),
	})
	if callErr != nil {
		l.Errorw("配置站点助手：RPC 调用失败",
			logx.Field("rpc", "Deploy"),
			logx.Field("user-id", id),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return failResponseWithErr(resp, callErr, errcode.BadGateway, errcode.Failed)
	}
	if rep.GetCode() != errcode.Success {
		l.Errorw("配置站点助手：RPC 返回业务失败",
			logx.Field("rpc", "Deploy"),
			logx.Field("user-id", id),
			logx.Field("status", rep.GetStatus()),
			logx.Field("code", rep.GetCode()),
		)
		return failResponse(resp, rep.GetMessage(), int(rep.GetStatus()), errcode.Failed)
	}

	l.Infow("站点助手配置成功",
		logx.Field("user-id", id),
		logx.Field("role", role),
	)
	return successResponse(resp, rep.GetMessage())
}
