package logic

import (
	"context"

	"Noviterra/server/domain/model"
	storageRepo "Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type ListBlogDataLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBlogDataLogic {
	return &ListBlogDataLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListBlogData 获取手动输入的全部知识库切片，供后台查看和删除。
func (l *ListBlogDataLogic) ListBlogData(
	in *agentrpc.ListBlogDataRequest,
) (*agentrpc.ListBlogDataResponse, error) {
	resp := new(agentrpc.ListBlogDataResponse)

	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debug("获取知识库输入列表：上下文缺少操作者ID")
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("获取知识库输入列表：读取操作者权限失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}
	if role < model.RoleSuperAdmin {
		l.Info("获取知识库输入列表：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "权限不足，无法查看知识库内容！",
			errcode.Forbidden, errcode.AgentBlogListFail)
	}

	chunks, err := l.svcCtx.AgentRepository.ListChunksBySourceType(l.ctx, storageRepo.SourceTypeBlog)
	if err != nil {
		l.Error("获取知识库输入列表失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "读取知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}

	l.Info("获取知识库输入列表成功",
		zap.Any("user-id", operator),
		zap.Any("role", role),
		zap.Any("blog-chunk-count", len(chunks)),
	)
	return l.svcCtx.AgentResponse.SuccessListBlogDataResponse(resp, "知识库内容加载完成！", chunks)
}
