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
	listBlogDataCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	listBlogDataServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	listBlogDataAgentModel interface {
		ListBlogData(ctx context.Context, in *agentrpc.ListBlogDataRequest,
			opts ...grpc.CallOption) (*agentrpc.ListBlogDataResponse, error)
	}
	ListBlogDataLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 listBlogDataCtxdata
		serviceTokenInterceptor listBlogDataServiceTokenInterceptor
		agentModel              listBlogDataAgentModel
	}
)

// 获取手动输入的知识库内容
func NewListBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBlogDataLogic {
	return &ListBlogDataLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *ListBlogDataLogic) ListBlogData() (resp *types.ListBlogDataResponse, err error) {
	resp = new(types.ListBlogDataResponse)

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if operator == "" || role == -1 {
		l.Debugw("获取知识库输入列表：身份校验失败",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failListBlogDataResponse(resp, "未登录，身份验证失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Infow("获取知识库输入列表：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.failListBlogDataResponse(resp, "权限不足，无法查看知识库内容！",
			errcode.Forbidden, errcode.AgentBlogListFail)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", operator,
	)
	rep, callErr := l.agentModel.ListBlogData(ctx, &agentrpc.ListBlogDataRequest{})
	if callErr != nil {
		l.Errorw("获取知识库输入列表：RPC 调用失败",
			logx.Field("rpc", "ListBlogData"),
			logx.Field("user-id", operator),
			logx.Field("grpc-code", status.Code(callErr).String()),
		)
		return l.failListBlogDataResponse(resp, "知识库内容查询服务暂不可用！",
			errcode.BadGateway, errcode.AgentBlogListFail)
	}
	if rep == nil || rep.GetResp() == nil {
		l.Errorw("获取知识库输入列表：RPC 响应缺少状态",
			logx.Field("rpc", "ListBlogData"),
			logx.Field("user-id", operator),
		)
		return l.failListBlogDataResponse(resp, "读取知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogListFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("获取知识库输入列表：RPC 返回业务失败",
			logx.Field("rpc", "ListBlogData"),
			logx.Field("user-id", operator),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failListBlogDataResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	blogs := make([]types.BlogDataItem, 0, len(rep.GetBlogs()))
	for _, item := range rep.GetBlogs() {
		blogs = append(blogs, types.BlogDataItem{
			BlogID:     strconv.FormatInt(item.GetBlogID(), 10),
			ChunkIndex: item.GetChunkIndex(),
			Title:      item.GetTitle(),
			Content:    item.GetContent(),
		})
	}
	resp.Blogs = blogs
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "知识库内容加载完成！",
	}

	l.Infow("获取知识库输入列表成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-chunk-count", len(resp.Blogs)),
	)
	return resp, nil
}

func (l *ListBlogDataLogic) failListBlogDataResponse(resp *types.ListBlogDataResponse,
	msg string, status, code int) (*types.ListBlogDataResponse, error) {
	if resp == nil {
		resp = new(types.ListBlogDataResponse)
	}
	resp.Blogs = []types.BlogDataItem{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp, nil
}
