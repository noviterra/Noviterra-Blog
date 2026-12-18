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
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	inputBlogDataCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	inputBlogDataServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	inputBlogDataAgentModel interface {
		InputBlogData(ctx context.Context, in *agentrpc.InputBlogDataRequest,
			opts ...grpc.CallOption) (*agentrpc.InputBlogDataResponse, error)
	}
	InputBlogDataLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 inputBlogDataCtxdata
		serviceTokenInterceptor inputBlogDataServiceTokenInterceptor
		agentModel              inputBlogDataAgentModel
	}
)

// 输入手动知识库内容
func NewInputBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InputBlogDataLogic {
	return &InputBlogDataLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *InputBlogDataLogic) InputBlogData(
	req *types.InputBlogDataRequest,
) (resp *types.InputBlogDataResponse, err error) {
	resp = new(types.InputBlogDataResponse)
	if req == nil {
		return l.failInputBlogDataResponse(resp, "请求参数不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	if validateErr := Validate.Struct(*req); validateErr != nil {
		logValidationFailure(l.Logger, "输入知识库内容：参数校验失败", validateErr)
		return l.failInputBlogDataResponse(resp, validationMessage(validateErr),
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		l.Debugw("输入知识库内容：标题或正文为空")
		return l.failInputBlogDataResponse(resp, "标题和正文不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if operator == "" || role == -1 {
		l.Debugw("输入知识库内容：身份校验失败",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failInputBlogDataResponse(resp, "未登录，身份验证失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Infow("输入知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failInputBlogDataResponse(resp, "权限不足，无法输入知识库内容！",
			errcode.Forbidden, errcode.AgentBlogInputFail)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", operator,
	)
	rep, callErr := l.agentModel.InputBlogData(ctx, &agentrpc.InputBlogDataRequest{
		Title:   title,
		Content: content,
	})
	if callErr != nil {
		l.Errorw("输入知识库内容：RPC 调用失败",
			logx.Field("rpc", "InputBlogData"),
			logx.Field("user-id", operator),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return l.failInputBlogDataResponse(resp, "知识库内容输入服务暂不可用！",
			errcode.BadGateway, errcode.AgentBlogInputFail)
	}
	if rep == nil || rep.GetResp() == nil {
		l.Errorw("输入知识库内容：RPC 响应缺少状态",
			logx.Field("rpc", "InputBlogData"),
			logx.Field("user-id", operator),
		)
		return l.failInputBlogDataResponse(resp, "知识库内容输入失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("输入知识库内容：RPC 返回业务失败",
			logx.Field("rpc", "InputBlogData"),
			logx.Field("user-id", operator),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failInputBlogDataResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}
	if rep.GetBlogID() <= 0 {
		l.Errorw("输入知识库内容：RPC 响应缺少有效BlogID",
			logx.Field("rpc", "InputBlogData"),
			logx.Field("user-id", operator),
		)
		return l.failInputBlogDataResponse(resp, "知识库内容输入失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	resp.BlogID = strconv.FormatInt(rep.GetBlogID(), 10)
	resp.ChunkCount = rep.GetChunkCount()
	resp.EmbeddedCount = rep.GetEmbeddedCount()
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "知识库内容输入完成！",
	}

	l.Infow("输入知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", resp.BlogID),
		logx.Field("chunk-count", resp.ChunkCount),
		logx.Field("embedded-count", resp.EmbeddedCount),
	)
	return resp, nil
}

func (l *InputBlogDataLogic) failInputBlogDataResponse(resp *types.InputBlogDataResponse,
	msg string, status, code int) (*types.InputBlogDataResponse, error) {
	if resp == nil {
		resp = new(types.InputBlogDataResponse)
	}
	resp.BlogID = ""
	resp.ChunkCount = 0
	resp.EmbeddedCount = 0
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp, nil
}
