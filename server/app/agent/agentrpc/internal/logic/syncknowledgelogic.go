package logic

import (
	"context"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SyncKnowledgeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSyncKnowledgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncKnowledgeLogic {
	return &SyncKnowledgeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 重建知识库索引 切片+向量化
func (l *SyncKnowledgeLogic) SyncKnowledge(in *agentrpc.SyncKnowledgeRequest) (*agentrpc.SyncKnowledgeResponse, error) {
	// todo: add your logic here and delete this line

	return &agentrpc.SyncKnowledgeResponse{}, nil
}
