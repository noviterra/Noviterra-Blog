package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/agent/rag"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	syncKnowledgeAgentEngine interface {
		SyncKnowledge(ctx context.Context, full bool) (*rag.SyncReport, error)
	}
	syncKnowledgeCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	syncKnowledgeIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	SyncKnowledgeLogic struct {
		ctx context.Context
		logx.Logger
		agentEngine syncKnowledgeAgentEngine
		ctxdata     syncKnowledgeCtxData
		identity    syncKnowledgeIdentityRepository
	}
)

func NewSyncKnowledgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncKnowledgeLogic {
	return &SyncKnowledgeLogic{
		ctx:         ctx,
		Logger:      logx.WithContext(ctx),
		agentEngine: svcCtx.AgentEngine,
		ctxdata:     svcCtx.CtxData,
		identity:    svcCtx.IdentityRepository,
	}
}

// 重建知识库索引 切片+向量化
func (l *SyncKnowledgeLogic) SyncKnowledge(in *agentrpc.SyncKnowledgeRequest) (*agentrpc.SyncKnowledgeResponse, error) {
	resp := new(agentrpc.SyncKnowledgeResponse)
	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		return l.failSyncKnowledgeResponse(resp, nil, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identity.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("知识库同步：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.failSyncKnowledgeResponse(resp, nil, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentSyncFail)
	}
	if role < model.RoleAdmin {
		l.Errorw("知识库同步：操作者权限不足",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failSyncKnowledgeResponse(resp, nil, "权限不足，无法重建知识库！",
			errcode.Forbidden, errcode.AgentSyncFail)
	}

	report, err := l.agentEngine.SyncKnowledge(l.ctx, in.Full)

	if err != nil {
		l.Errorw("知识库同步失败",
			logx.Field("full", in.GetFull()),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
		)
		return l.failSyncKnowledgeResponse(resp, report, "知识库同步失败", errcode.InternalError, errcode.AgentSyncFail)
	}

	if report == nil || report.FailedCount > 0 {
		if report == nil {
			l.Errorw("知识库同步未返回处理结果",
				logx.Field("full", in.GetFull()),
			)
		} else {
			l.Errorw("知识库同步未全部完成",
				logx.Field("full", in.GetFull()),
				logx.Field("article-count", report.ArticleCount),
				logx.Field("failed-count", report.FailedCount),
				logx.Field("duration-ms", report.Duration.Milliseconds()),
			)
		}
		return l.failSyncKnowledgeResponse(resp, report, "知识库同步未全部完成", errcode.InternalError, errcode.AgentSyncFail)
	}

	l.Infow("知识库索引同步完成",
		logx.Field("full", in.GetFull()),
		logx.Field("article-count", report.ArticleCount),
		logx.Field("chunk-count", report.ChunkCount),
		logx.Field("embedded-count", report.EmbeddedCount),
		logx.Field("skipped-count", report.SkippedCount),
		logx.Field("removed-count", report.RemovedCount),
		logx.Field("vector-removed-count", report.VectorRemovedCount),
		logx.Field("duration-ms", report.Duration.Milliseconds()),
	)
	return l.successSyncKnowledgeResponse(resp, report)
}

func (l *SyncKnowledgeLogic) successSyncKnowledgeResponse(resp *agentrpc.SyncKnowledgeResponse,
	report *rag.SyncReport) (*agentrpc.SyncKnowledgeResponse, error) {
	if resp == nil {
		resp = new(agentrpc.SyncKnowledgeResponse)
	}
	resp.Resp = &agentrpc.Response{
		Status: errcode.RequestSuccess,
		Code:   errcode.Success,
	}

	resp.Resp.Message = fmt.Sprintf(
		"知识库同步完成：文章 %d 篇，切片 %d 条，向量化 %d 条，跳过 %d 篇，失败 %d 次，清理切片 %d 条，清理向量来源 %d 个",
		report.ArticleCount, report.ChunkCount, report.EmbeddedCount,
		report.SkippedCount, report.FailedCount, report.RemovedCount, report.VectorRemovedCount)

	resp.ArticleCount = report.ArticleCount
	resp.ChunkCount = report.ChunkCount
	resp.EmbeddedCount = report.EmbeddedCount
	resp.SkippedCount = report.SkippedCount
	resp.FailedCount = report.FailedCount
	resp.DurationMS = report.Duration.Milliseconds()

	return resp, nil
}

func (l *SyncKnowledgeLogic) failSyncKnowledgeResponse(resp *agentrpc.SyncKnowledgeResponse,
	report *rag.SyncReport, msg string, status int32, code int64) (*agentrpc.SyncKnowledgeResponse, error) {
	if resp == nil {
		resp = new(agentrpc.SyncKnowledgeResponse)
	}
	resp.Resp = &agentrpc.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	if report != nil {
		resp.ArticleCount = report.ArticleCount
		resp.ChunkCount = report.ChunkCount
		resp.EmbeddedCount = report.EmbeddedCount
		resp.SkippedCount = report.SkippedCount
		resp.FailedCount = report.FailedCount
		resp.DurationMS = report.Duration.Milliseconds()
	}

	return resp, nil
}
