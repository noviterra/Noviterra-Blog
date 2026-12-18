// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	deleteBlogDataCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	deleteBlogDataServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	deleteBlogDataAgentModel interface {
		DeleteBlogData(ctx context.Context, in *agentrpc.DeleteBlogDataRequest,
			opts ...grpc.CallOption) (*agentrpc.DeleteBlogDataResponse, error)
	}
	DeleteBlogDataLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 deleteBlogDataCtxdata
		serviceTokenInterceptor deleteBlogDataServiceTokenInterceptor
		agentModel              deleteBlogDataAgentModel
	}
)

// 删除手动输入的知识库内容
func NewDeleteBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBlogDataLogic {
	return &DeleteBlogDataLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *DeleteBlogDataLogic) DeleteBlogData(
	req *types.DeleteBlogDataRequest,
) (resp *types.DeleteBlogDataResponse, err error) {
	resp = new(types.DeleteBlogDataResponse)
	if req == nil {
		return l.failDeleteBlogDataResponse(resp, "请求参数不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}
	if validateErr := Validate.Struct(*req); validateErr != nil {
		logValidationFailure(l.Logger, "删除知识库内容：参数校验失败", validateErr)
		return l.failDeleteBlogDataResponse(resp, validationMessage(validateErr),
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if operator == "" || role == -1 {
		l.Debugw("删除知识库内容：身份校验失败",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failDeleteBlogDataResponse(resp, "未登录，身份验证失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Infow("删除知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
			logx.Field("blog-id", req.BlogID),
		)
		return l.failDeleteBlogDataResponse(resp, "权限不足，无法删除知识库内容！",
			errcode.Forbidden, errcode.AgentBlogDeleteFail)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", operator,
	)
	rep, callErr := l.agentModel.DeleteBlogData(ctx, &agentrpc.DeleteBlogDataRequest{
		BlogID: req.BlogID,
	})
	if callErr != nil {
		l.Errorw("删除知识库内容：RPC 调用失败",
			logx.Field("rpc", "DeleteBlogData"),
			logx.Field("user-id", operator),
			logx.Field("blog-id", req.BlogID),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return l.failDeleteBlogDataResponse(resp, "知识库内容删除服务暂不可用！",
			errcode.BadGateway, errcode.AgentBlogDeleteFail)
	}
	if rep == nil || rep.GetResp() == nil {
		l.Errorw("删除知识库内容：RPC 响应缺少状态",
			logx.Field("rpc", "DeleteBlogData"),
			logx.Field("user-id", operator),
			logx.Field("blog-id", req.BlogID),
		)
		return l.failDeleteBlogDataResponse(resp, "删除知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogDeleteFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("删除知识库内容：RPC 返回业务失败",
			logx.Field("rpc", "DeleteBlogData"),
			logx.Field("user-id", operator),
			logx.Field("blog-id", req.BlogID),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failDeleteBlogDataResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	resp.BlogID = strconv.FormatInt(rep.GetBlogID(), 10)
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "知识库内容删除完成！",
	}
	l.Infow("删除知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", resp.BlogID),
	)
	return resp, nil
}

func (l *DeleteBlogDataLogic) failDeleteBlogDataResponse(resp *types.DeleteBlogDataResponse,
	msg string, status, code int) (*types.DeleteBlogDataResponse, error) {
	if resp == nil {
		resp = new(types.DeleteBlogDataResponse)
	}
	resp.BlogID = ""
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp, nil
}
