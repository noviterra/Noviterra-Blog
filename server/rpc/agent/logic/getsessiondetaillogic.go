package logic

import (
	"context"
	"errors"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/agentcore"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

type GetSessionDetailLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSessionDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSessionDetailLogic {
	return &GetSessionDetailLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 获取单个会话详情
func (l *GetSessionDetailLogic) GetSessionDetail(in *agentrpc.GetSessionDetailRequest) (*agentrpc.GetSessionDetailResponse, error) {
	resp := new(agentrpc.GetSessionDetailResponse)
	// 会话归属用户以拦截器写入上下文的用户ID为准 不接受仅由请求参数指定的用户
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Error("站点助手会话详情：上下文获取用户ID失败")
		return l.svcCtx.AgentResponse.FailGetSessionDetailResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}
	if in.GetUserID() != "" && userID != in.GetUserID() {
		l.Error("站点助手会话详情：上下文用户ID与请求参数不一致",
			zap.Any("context-user-id", userID),
			zap.Any("param-user-id", in.GetUserID()),
		)
		return l.svcCtx.AgentResponse.FailGetSessionDetailResponse(resp, "用户信息异常，请联系管理员！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验会话ID
	if in.GetSessionID() <= 0 {
		l.Error("站点助手会话详情：会话ID无效",
			zap.Any("user-id", userID),
			zap.Any("session-id", in.GetSessionID()),
		)
		return l.svcCtx.AgentResponse.FailGetSessionDetailResponse(resp, "会话不存在！",
			errcode.NotFound, errcode.AgentInvalidRequest)
	}

	// 从聚合缓存读取会话 未命中时会自动从MySQL回填
	state, err := l.svcCtx.SessionStore.Get(l.ctx, userID, in.GetSessionID())
	if err != nil {
		l.Error("读取会话详情失败",
			zap.Any("user-id", userID),
			zap.Any("session-id", in.GetSessionID()),
			zap.Any("error", err),
		)
		if errors.Is(err, agentcore.ErrSessionNotFound) {
			return l.svcCtx.AgentResponse.FailGetSessionDetailResponse(resp, "会话不存在！",
				errcode.NotFound, errcode.AgentInvalidRequest)
		}
		if errors.Is(err, agentcore.ErrSessionForbidden) {
			return l.svcCtx.AgentResponse.FailGetSessionDetailResponse(resp, "无权访问该会话！",
				errcode.Forbidden, errcode.AgentInvalidRequest)
		}
		return l.svcCtx.AgentResponse.FailGetSessionDetailResponseWithErr(resp, err)
	}

	title := state.Title
	if title == "" {
		title = "新对话"
	}
	messages := state.ChatContent

	l.Info("站点助手会话详情获取成功",
		zap.Any("user-id", userID),
		zap.Any("session-id", in.GetSessionID()),
		zap.Any("message-count", len(messages)),
	)
	return l.svcCtx.AgentResponse.SuccessGetSessionDetailResponse(resp, "对话加载完成！",
		in.GetSessionID(), title, messages)
}
