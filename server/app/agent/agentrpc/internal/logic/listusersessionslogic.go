package logic

import (
	"context"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUserSessionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListUserSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserSessionsLogic {
	return &ListUserSessionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 获取当前用户的所有会话列表
func (l *ListUserSessionsLogic) ListUserSessions(in *agentrpc.ListUserSessionsRequest) (*agentrpc.ListUserSessionsResponse, error) {
	resp := new(agentrpc.ListUserSessionsResponse)
	// 会话归属用户以拦截器写入上下文的用户ID为准 不接受仅由请求参数指定的用户
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("站点助手会话列表：上下文获取用户ID失败")
		return l.svcCtx.AgentResponse.FailListUserSessionsResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}
	if in.GetUserID() != "" && userID != in.GetUserID() {
		l.Errorw("站点助手会话列表：上下文用户ID与请求参数不一致",
			logx.Field("context-user-id", userID),
			logx.Field("param-user-id", in.GetUserID()),
		)
		return l.svcCtx.AgentResponse.FailListUserSessionsResponse(resp, "用户信息异常，请联系管理员！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	persisted, err := l.svcCtx.AgentRepository.ListAgentSessions(l.ctx, userID, 50)
	if err != nil {
		l.Errorw("读取用户会话列表失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailListUserSessionsResponseWithErr(resp, err)
	}
	if len(persisted) == 0 {
		l.Infow("站点助手会话列表：用户暂无历史会话",
			logx.Field("user-id", userID),
		)
		return l.svcCtx.AgentResponse.SuccessListUserSessionsResponse(resp, "暂无会话记录",
			[]*agentrpc.AgentSessionItem{})
	}

	sessions := make([]*agentrpc.AgentSessionItem, 0, len(persisted))
	for _, session := range persisted {
		title := session.Title
		if title == "" {
			title = "新对话"
		}

		sessions = append(sessions, &agentrpc.AgentSessionItem{
			SessionID: session.SessionID,
			Title:     title,
			CreatedAt: session.CreatedAt.Unix(),
		})
	}

	l.Infow("站点助手会话列表获取成功",
		logx.Field("user-id", userID),
		logx.Field("session-count", len(sessions)),
	)
	return l.svcCtx.AgentResponse.SuccessListUserSessionsResponse(resp, "会话列表加载完成！", sessions)
}
