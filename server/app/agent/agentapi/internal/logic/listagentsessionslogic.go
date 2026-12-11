// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	listAgentSessionsCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	listAgentSessionsServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	listAgentSessionsAgentModel interface {
		ListUserSessions(ctx context.Context, in *agentrpc.ListUserSessionsRequest,
			opts ...grpc.CallOption) (*agentrpc.ListUserSessionsResponse, error)
	}
	ListAgentSessionsLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 listAgentSessionsCtxData
		serviceTokenInterceptor listAgentSessionsServiceTokenInterceptor
		agentModel              listAgentSessionsAgentModel
	}
)

// 获取当前用户的所有会话列表
func NewListAgentSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAgentSessionsLogic {
	return &ListAgentSessionsLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *ListAgentSessionsLogic) ListAgentSessions() (resp *types.ListAgentSessionsResponse, err error) {
	resp = new(types.ListAgentSessionsResponse)
	// 会话列表与用户绑定 登录态由鉴权中间件写入上下文
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Debugw("站点助手会话列表：身份校验失败")
		return l.failListAgentSessionsResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	rep, err := l.agentModel.ListUserSessions(ctx, &agentrpc.ListUserSessionsRequest{
		UserID: userID,
	})
	if err != nil {
		l.Errorw("站点助手会话列表：RPC 调用失败",
			logx.Field("rpc", "ListUserSessions"),
			logx.Field("user-id", userID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failListAgentSessionsResponseWithErr(resp, err, errcode.BadGateway, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failListAgentSessionsResponse(resp, "会话列表加载失败", errcode.InternalError, errcode.Failed)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("站点助手会话列表：RPC 返回业务失败",
			logx.Field("rpc", "ListUserSessions"),
			logx.Field("user-id", userID),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failListAgentSessionsResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.Infow("站点助手会话列表获取成功",
		logx.Field("user-id", userID),
		logx.Field("session-count", len(rep.GetSessions())),
	)
	return l.successListAgentSessionsResponse(resp, rep)
}

func (l *ListAgentSessionsLogic) failListAgentSessionsResponse(resp *types.ListAgentSessionsResponse,
	msg string, status, code int) (*types.ListAgentSessionsResponse, error) {
	if resp == nil {
		resp = new(types.ListAgentSessionsResponse)
	}

	resp.Sessions = []types.AgentSessionItem{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *ListAgentSessionsLogic) failListAgentSessionsResponseWithErr(resp *types.ListAgentSessionsResponse,
	err error, status, code int) (*types.ListAgentSessionsResponse, error) {
	return l.failListAgentSessionsResponse(resp, "服务错误："+err.Error(), status, code)
}

func (l *ListAgentSessionsLogic) successListAgentSessionsResponse(resp *types.ListAgentSessionsResponse,
	rep *agentrpc.ListUserSessionsResponse) (*types.ListAgentSessionsResponse, error) {
	if resp == nil {
		resp = new(types.ListAgentSessionsResponse)
	}

	// 数据映射
	sessions := make([]types.AgentSessionItem, 0, len(rep.GetSessions()))
	for _, session := range rep.GetSessions() {
		sessions = append(sessions, types.AgentSessionItem{
			SessionID: session.GetSessionID(),
			Title:     session.GetTitle(),
			CreatedAt: session.GetCreatedAt(),
		})
	}
	resp.Sessions = sessions

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "会话列表加载完成！",
	}

	return resp, nil
}
