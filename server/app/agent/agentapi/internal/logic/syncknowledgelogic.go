// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	syncKnowledgeCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	syncKnowledgeServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	syncKnowledgeAgentModel interface {
		SyncKnowledge(ctx context.Context, in *agentrpc.SyncKnowledgeRequest,
			opts ...grpc.CallOption) (*agentrpc.SyncKnowledgeResponse, error)
	}
	SyncKnowledgeLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 syncKnowledgeCtxdata
		serviceTokenInterceptor syncKnowledgeServiceTokenInterceptor
		agentModel              syncKnowledgeAgentModel
	}
)

// 建立知识库索引
func NewSyncKnowledgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncKnowledgeLogic {
	return &SyncKnowledgeLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *SyncKnowledgeLogic) SyncKnowledge(req *types.SyncKnowledgeRequest) (resp *types.SyncKnowledgeResponse, err error) {
	resp = new(types.SyncKnowledgeResponse)

	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if id == "" || role == -1 {
		l.Debugw("同步知识库：身份校验失败",
			logx.Field("user-id", id),
			logx.Field("role", role),
		)
		return l.failSyncKnowledgeResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}
	if role < 1 {
		l.Infow("同步知识库：拒绝非管理员操作",
			logx.Field("user-id", id),
			logx.Field("role", role),
			logx.Field("full", req.Full),
		)
		return l.failSyncKnowledgeResponse(resp, "权限不足，无法重建知识库！", errcode.Forbidden, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, callErr := l.agentModel.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{
		Full: req.Full,
	})
	if callErr != nil {
		l.Errorw("同步知识库：RPC 调用失败",
			logx.Field("rpc", "SyncKnowledge"),
			logx.Field("user-id", id),
			logx.Field("full", req.Full),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return l.failSyncKnowledgeResponse(resp, callErr.Error(), errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("同步知识库：RPC 返回业务失败",
			logx.Field("rpc", "SyncKnowledge"),
			logx.Field("user-id", id),
			logx.Field("full", req.Full),
			logx.Field("status", rep.Resp.Status),
			logx.Field("code", rep.Resp.Code),
			logx.Field("failed-count", rep.GetFailedCount()),
			logx.Field("duration-ms", rep.GetDurationMS()),
		)
		return l.failSyncKnowledgeResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	l.Infow("知识库同步完成",
		logx.Field("user-id", id),
		logx.Field("full", req.Full),
		logx.Field("article-count", rep.GetArticleCount()),
		logx.Field("chunk-count", rep.GetChunkCount()),
		logx.Field("duration-ms", rep.GetDurationMS()),
	)
	return l.successSyncKnowledgeResponse(resp, rep)
}

func (l *SyncKnowledgeLogic) failSyncKnowledgeResponse(resp *types.SyncKnowledgeResponse,
	msg string, status, code int) (*types.SyncKnowledgeResponse, error) {
	if resp == nil {
		resp = new(types.SyncKnowledgeResponse)
	}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "知识库建立完成！",
	}

	return resp, nil
}

func (l *SyncKnowledgeLogic) successSyncKnowledgeResponse(resp *types.SyncKnowledgeResponse,
	rep *agentrpc.SyncKnowledgeResponse) (*types.SyncKnowledgeResponse, error) {
	if resp == nil {
		resp = new(types.SyncKnowledgeResponse)
	}

	resp.ArticleCount = rep.GetArticleCount()
	resp.ChunkCount = rep.GetChunkCount()
	resp.EmbeddedCount = rep.GetEmbeddedCount()
	resp.SkippedCount = rep.GetSkippedCount()
	resp.FailedCount = rep.GetFailedCount()
	resp.DurationMS = rep.GetDurationMS()

	resp.Resp = types.Response{
		Status:  int(rep.Resp.Status),
		Code:    int(rep.Resp.Code),
		Message: "知识库建立完成！",
	}

	return resp, nil
}
