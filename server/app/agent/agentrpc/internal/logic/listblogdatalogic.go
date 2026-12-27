package logic

import (
	"context"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	storageRepo "Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBlogDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBlogDataLogic {
	return &ListBlogDataLogic{
		Logger: logx.WithContext(ctx),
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
		l.Debugw("获取知识库输入列表：上下文缺少操作者ID")
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("获取知识库输入列表：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("获取知识库输入列表：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "权限不足，无法查看知识库内容！",
			errcode.Forbidden, errcode.AgentBlogListFail)
	}

	chunks, err := l.svcCtx.AgentRepository.ListChunksBySourceType(l.ctx, storageRepo.SourceTypeBlog)
	if err != nil {
		l.Errorw("获取知识库输入列表失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailListBlogDataResponse(resp, "读取知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}

	l.Infow("获取知识库输入列表成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-chunk-count", len(chunks)),
	)
	return l.svcCtx.AgentResponse.SuccessListBlogDataResponse(resp, "知识库内容加载完成！", chunks)
}
