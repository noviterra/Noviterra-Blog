package logic

import (
	"context"
	"fmt"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteBlogDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBlogDataLogic {
	return &DeleteBlogDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteBlogData 同步删除数据库与Qdrant中的手动知识库内容。
func (l *DeleteBlogDataLogic) DeleteBlogData(
	in *agentrpc.DeleteBlogDataRequest,
) (*agentrpc.DeleteBlogDataResponse, error) {
	resp := new(agentrpc.DeleteBlogDataResponse)
	if in == nil || in.GetBlogID() <= 0 {
		return l.svcCtx.AgentResponse.FailDeleteBlogDataResponse(resp, "知识库内容ID无效！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}
	blogID := in.GetBlogID()

	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debugw("删除知识库内容：上下文缺少操作者ID")
		return l.svcCtx.AgentResponse.FailDeleteBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("删除知识库内容：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailDeleteBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogDeleteFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("删除知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
			logx.Field("blog-id", blogID),
		)
		return l.svcCtx.AgentResponse.FailDeleteBlogDataResponse(resp, "权限不足，无法删除知识库内容！",
			errcode.Forbidden, errcode.AgentBlogDeleteFail)
	}

	if err := l.svcCtx.AgentIndexer.DeleteBlogData(l.ctx, blogID); err != nil {
		l.Errorw("删除知识库内容失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailDeleteBlogDataResponse(resp, "删除知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogDeleteFail)
	}

	l.Infow("删除知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", blogID),
	)
	return l.svcCtx.AgentResponse.SuccessDeleteBlogDataResponse(resp, "知识库内容删除完成！", blogID)
}
