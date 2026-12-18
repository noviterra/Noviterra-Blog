package logic

import (
	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	deleteBlogDataCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deleteBlogDataIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	deleteBlogDataIndexer interface {
		DeleteBlogData(ctx context.Context, blogID int64) error
	}
	deleteBlogDataResponse interface {
		SuccessDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
			msg string, blogID int64) (*agentrpc.DeleteBlogDataResponse, error)
		FailDeleteBlogDataResponse(resp *agentrpc.DeleteBlogDataResponse,
			msg string, status int32, code int64) (*agentrpc.DeleteBlogDataResponse, error)
	}
	DeleteBlogDataLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata       deleteBlogDataCtxData
		identity      deleteBlogDataIdentityRepository
		indexer       deleteBlogDataIndexer
		agentResponse deleteBlogDataResponse
	}
)

func NewDeleteBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBlogDataLogic {
	return &DeleteBlogDataLogic{
		ctx:           ctx,
		Logger:        logx.WithContext(ctx),
		ctxdata:       svcCtx.CtxData,
		identity:      svcCtx.IdentityRepository,
		indexer:       svcCtx.AgentIndexer,
		agentResponse: svcCtx.AgentResponse,
	}
}

// DeleteBlogData 同步删除数据库与Qdrant中的手动知识库内容。
func (l *DeleteBlogDataLogic) DeleteBlogData(
	in *agentrpc.DeleteBlogDataRequest,
) (*agentrpc.DeleteBlogDataResponse, error) {
	resp := new(agentrpc.DeleteBlogDataResponse)
	if in == nil || in.GetBlogID() <= 0 {
		return l.agentResponse.FailDeleteBlogDataResponse(resp, "知识库内容ID无效！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}
	blogID := in.GetBlogID()

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debugw("删除知识库内容：上下文缺少操作者ID")
		return l.agentResponse.FailDeleteBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identity.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("删除知识库内容：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
		return l.agentResponse.FailDeleteBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogDeleteFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("删除知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
			logx.Field("blog-id", blogID),
		)
		return l.agentResponse.FailDeleteBlogDataResponse(resp, "权限不足，无法删除知识库内容！",
			errcode.Forbidden, errcode.AgentBlogDeleteFail)
	}

	if err := l.indexer.DeleteBlogData(l.ctx, blogID); err != nil {
		l.Errorw("删除知识库内容失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
			logx.Field("error", err),
		)
		return l.agentResponse.FailDeleteBlogDataResponse(resp, "删除知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogDeleteFail)
	}

	l.Infow("删除知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", blogID),
	)
	return l.agentResponse.SuccessDeleteBlogDataResponse(resp, "知识库内容删除完成！", blogID)
}
