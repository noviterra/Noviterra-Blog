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
	getAgentSessionDetailCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getAgentSessionDetailServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	getAgentSessionDetailAgentModel interface {
		GetSessionDetail(ctx context.Context, in *agentrpc.GetSessionDetailRequest,
			opts ...grpc.CallOption) (*agentrpc.GetSessionDetailResponse, error)
	}
	GetAgentSessionDetailLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 getAgentSessionDetailCtxData
		serviceTokenInterceptor getAgentSessionDetailServiceTokenInterceptor
		agentModel              getAgentSessionDetailAgentModel
	}
)

// 获取单个会话详情
func NewGetAgentSessionDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentSessionDetailLogic {
	return &GetAgentSessionDetailLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		agentModel:              svcCtx.AgentModel,
	}
}

func (l *GetAgentSessionDetailLogic) GetAgentSessionDetail(req *types.GetAgentSessionDetailRequest) (resp *types.GetAgentSessionDetailResponse, err error) {
	resp = new(types.GetAgentSessionDetailResponse)
	// 路径参数与基础参数校验 会话归属与详情数据由rpc层负责
	if validateErr := Validate.Struct(*req); validateErr != nil {
		logValidationFailure(l.Logger, "站点助手会话详情：参数校验失败", validateErr)
		return l.failGetAgentSessionDetailResponse(resp, validationMessage(validateErr), errcode.InvalidParam, errcode.Failed)
	}

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Debugw("站点助手会话详情：身份校验失败",
			logx.Field("session-id", req.SessionID),
		)
		return l.failGetAgentSessionDetailResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	rep, err := l.agentModel.GetSessionDetail(ctx, &agentrpc.GetSessionDetailRequest{
		SessionID: req.SessionID,
		UserID:    userID,
	})
	if err != nil {
		l.Errorw("站点助手会话详情：RPC 调用失败",
			logx.Field("rpc", "GetSessionDetail"),
			logx.Field("user-id", userID),
			logx.Field("session-id", req.SessionID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failGetAgentSessionDetailResponseWithErr(resp, err, errcode.BadGateway, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failGetAgentSessionDetailResponse(resp, "会话详情加载失败", errcode.InternalError, errcode.Failed)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("站点助手会话详情：RPC 返回业务失败",
			logx.Field("rpc", "GetSessionDetail"),
			logx.Field("user-id", userID),
			logx.Field("session-id", req.SessionID),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.failGetAgentSessionDetailResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}
	if rep.GetSession() == nil {
		return l.failGetAgentSessionDetailResponse(resp, "会话详情加载失败", errcode.InternalError, errcode.Failed)
	}

	l.Infow("站点助手会话详情获取成功",
		logx.Field("user-id", userID),
		logx.Field("session-id", req.SessionID),
		logx.Field("message-count", len(rep.GetSession().GetMessages())),
	)
	return l.successGetAgentSessionDetailResponse(resp, rep)
}

func (l *GetAgentSessionDetailLogic) failGetAgentSessionDetailResponse(resp *types.GetAgentSessionDetailResponse,
	msg string, status, code int) (*types.GetAgentSessionDetailResponse, error) {
	if resp == nil {
		resp = new(types.GetAgentSessionDetailResponse)
	}

	resp.Session = types.AgentSessionDetail{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *GetAgentSessionDetailLogic) failGetAgentSessionDetailResponseWithErr(resp *types.GetAgentSessionDetailResponse,
	err error, status, code int) (*types.GetAgentSessionDetailResponse, error) {
	return l.failGetAgentSessionDetailResponse(resp, "服务错误："+err.Error(), status, code)
}

func (l *GetAgentSessionDetailLogic) successGetAgentSessionDetailResponse(resp *types.GetAgentSessionDetailResponse,
	rep *agentrpc.GetSessionDetailResponse) (*types.GetAgentSessionDetailResponse, error) {
	if resp == nil {
		resp = new(types.GetAgentSessionDetailResponse)
	}

	// 数据映射
	messages := make([]types.ChatMessage, 0, len(rep.GetSession().GetMessages()))
	for _, message := range rep.GetSession().GetMessages() {
		messages = append(messages, types.ChatMessage{
			Role:    message.GetRole(),
			Content: message.GetContent(),
			At:      message.GetAt(),
			Sources: toSourceRefs(message.GetSources()),
		})
	}
	resp.Session = types.AgentSessionDetail{
		SessionID: rep.GetSession().GetSessionID(),
		Title:     rep.GetSession().GetTitle(),
		Messages:  messages,
	}

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "对话加载完成！",
	}

	return resp, nil
}
