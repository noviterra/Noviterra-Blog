package logic

import (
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
	SyncKnowledgeLogic struct {
		ctx context.Context
		logx.Logger
		agentEngine syncKnowledgeAgentEngine
	}
)

func NewSyncKnowledgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncKnowledgeLogic {
	return &SyncKnowledgeLogic{
		ctx:         ctx,
		Logger:      logx.WithContext(ctx),
		agentEngine: svcCtx.AgentEngine,
	}
}

// 重建知识库索引 切片+向量化
func (l *SyncKnowledgeLogic) SyncKnowledge(in *agentrpc.SyncKnowledgeRequest) (*agentrpc.SyncKnowledgeResponse, error) {
	resp := new(agentrpc.SyncKnowledgeResponse)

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

	resp.Resp.Message = fmt.Sprintf("知识库同步完成：文章 %d 篇，切片 %d 条，向量化 %d 条，跳过 %d 篇，失败 %d 次，清理 %d 条",
		report.ArticleCount, report.ChunkCount, report.EmbeddedCount,
		report.SkippedCount, report.FailedCount, report.RemovedCount)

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
