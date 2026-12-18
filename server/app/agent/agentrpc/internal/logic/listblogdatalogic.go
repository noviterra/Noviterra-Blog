package logic

import (
	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	storageRepo "Noviterra/server/pkg/storage/repo"
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	listBlogDataCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	listBlogDataIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	listBlogDataRepository interface {
		ListChunksBySourceType(ctx context.Context,
			sourceType string) ([]model.AgentKnowledgeChunk, error)
	}
	listBlogDataResponse interface {
		SuccessListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
			msg string, chunks []model.AgentKnowledgeChunk) (*agentrpc.ListBlogDataResponse, error)
		FailListBlogDataResponse(resp *agentrpc.ListBlogDataResponse,
			msg string, status int32, code int64) (*agentrpc.ListBlogDataResponse, error)
	}
	ListBlogDataLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata       listBlogDataCtxData
		identity      listBlogDataIdentityRepository
		repository    listBlogDataRepository
		agentResponse listBlogDataResponse
	}
)

func NewListBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBlogDataLogic {
	return &ListBlogDataLogic{
		ctx:           ctx,
		Logger:        logx.WithContext(ctx),
		ctxdata:       svcCtx.CtxData,
		identity:      svcCtx.IdentityRepository,
		repository:    svcCtx.AgentRepository,
		agentResponse: svcCtx.AgentResponse,
	}
}

// ListBlogData 获取手动输入的全部知识库切片，供后台查看和删除。
func (l *ListBlogDataLogic) ListBlogData(
	in *agentrpc.ListBlogDataRequest,
) (*agentrpc.ListBlogDataResponse, error) {
	resp := new(agentrpc.ListBlogDataResponse)

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debugw("获取知识库输入列表：上下文缺少操作者ID")
		return l.agentResponse.FailListBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identity.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("获取知识库输入列表：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.agentResponse.FailListBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("获取知识库输入列表：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.agentResponse.FailListBlogDataResponse(resp, "权限不足，无法查看知识库内容！",
			errcode.Forbidden, errcode.AgentBlogListFail)
	}

	chunks, err := l.repository.ListChunksBySourceType(l.ctx, storageRepo.SourceTypeBlog)
	if err != nil {
		l.Errorw("获取知识库输入列表失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.agentResponse.FailListBlogDataResponse(resp, "读取知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}

	l.Infow("获取知识库输入列表成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-chunk-count", len(chunks)),
	)
	return l.agentResponse.SuccessListBlogDataResponse(resp, "知识库内容加载完成！", chunks)
}
