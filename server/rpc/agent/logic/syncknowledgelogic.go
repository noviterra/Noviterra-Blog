package logic

import (
	"context"
	"fmt"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/agent/rag"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type SyncKnowledgeLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSyncKnowledgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncKnowledgeLogic {
	return &SyncKnowledgeLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 重建知识库索引 切片+向量化
func (l *SyncKnowledgeLogic) SyncKnowledge(in *agentrpc.SyncKnowledgeRequest) (*agentrpc.SyncKnowledgeResponse, error) {
	resp := new(agentrpc.SyncKnowledgeResponse)
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		return l.failSyncKnowledgeResponse(resp, nil, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("知识库同步：读取操作者权限失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return l.failSyncKnowledgeResponse(resp, nil, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentSyncFail)
	}
	if role < model.RoleAdmin {
		l.Error("知识库同步：操作者权限不足",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)
		return l.failSyncKnowledgeResponse(resp, nil, "权限不足，无法重建知识库！",
			errcode.Forbidden, errcode.AgentSyncFail)
	}

	report, err := l.svcCtx.AgentEngine.SyncKnowledge(l.ctx, in.Full)

	if err != nil {
		l.Error("知识库同步失败",
			zap.Any("full", in.GetFull()),
			zap.Any("error-type", fmt.Sprintf("%T", err)),
		)
		return l.failSyncKnowledgeResponse(resp, report, "知识库同步失败", errcode.InternalError, errcode.AgentSyncFail)
	}

	if report == nil || report.FailedCount > 0 {
		if report == nil {
			l.Error("知识库同步未返回处理结果",
				zap.Any("full", in.GetFull()),
			)
		} else {
			l.Error("知识库同步未全部完成",
				zap.Any("full", in.GetFull()),
				zap.Any("article-count", report.ArticleCount),
				zap.Any("failed-count", report.FailedCount),
				zap.Any("duration-ms", report.Duration.Milliseconds()),
			)
		}
		return l.failSyncKnowledgeResponse(resp, report, "知识库同步未全部完成", errcode.InternalError, errcode.AgentSyncFail)
	}

	l.Info("知识库索引同步完成",
		zap.Any("full", in.GetFull()),
		zap.Any("article-count", report.ArticleCount),
		zap.Any("chunk-count", report.ChunkCount),
		zap.Any("embedded-count", report.EmbeddedCount),
		zap.Any("skipped-count", report.SkippedCount),
		zap.Any("removed-count", report.RemovedCount),
		zap.Any("vector-removed-count", report.VectorRemovedCount),
		zap.Any("duration-ms", report.Duration.Milliseconds()),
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
