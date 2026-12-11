package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"time"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	listUserSessionsCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	listUserSessionsResponse interface {
		SuccessListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
			msg string, sessions []*agentrpc.AgentSessionItem) (*agentrpc.ListUserSessionsResponse, error)
		FailListUserSessionsResponse(resp *agentrpc.ListUserSessionsResponse,
			msg string, status int32, code int64) (*agentrpc.ListUserSessionsResponse, error)
		FailListUserSessionsResponseWithErr(resp *agentrpc.ListUserSessionsResponse,
			err error) (*agentrpc.ListUserSessionsResponse, error)
	}
	listUserSessionsAgentCache interface {
		ListUserSessions(ctx context.Context, userID string) ([]int64, error)
		GetSessionPreview(ctx context.Context, sessionID int64) (string, error)
	}
	ListUserSessionsLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata       listUserSessionsCtxData
		agentResponse listUserSessionsResponse
		agentCache    listUserSessionsAgentCache
	}
)

func NewListUserSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserSessionsLogic {
	return &ListUserSessionsLogic{
		ctx:           ctx,
		Logger:        logx.WithContext(ctx),
		ctxdata:       svcCtx.CtxData,
		agentResponse: svcCtx.AgentResponse,
		agentCache:    svcCtx.AgentCache,
	}
}

// 获取当前用户的所有会话列表
func (l *ListUserSessionsLogic) ListUserSessions(in *agentrpc.ListUserSessionsRequest) (*agentrpc.ListUserSessionsResponse, error) {
	resp := new(agentrpc.ListUserSessionsResponse)
	// 会话归属用户以拦截器写入上下文的用户ID为准 不接受仅由请求参数指定的用户
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("站点助手会话列表：上下文获取用户ID失败")
		return l.agentResponse.FailListUserSessionsResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}
	if in.GetUserID() != "" && userID != in.GetUserID() {
		l.Errorw("站点助手会话列表：上下文用户ID与请求参数不一致",
			logx.Field("context-user-id", userID),
			logx.Field("param-user-id", in.GetUserID()),
		)
		return l.agentResponse.FailListUserSessionsResponse(resp, "用户信息异常，请联系管理员！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	sessionIDs, err := l.agentCache.ListUserSessions(l.ctx, userID)
	if err != nil {
		l.Errorw("缓存操作失败：获取用户会话ID列表失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.agentResponse.FailListUserSessionsResponseWithErr(resp, err)
	}
	if len(sessionIDs) == 0 {
		l.Infow("站点助手会话列表：用户暂无历史会话",
			logx.Field("user-id", userID),
		)
		return l.agentResponse.SuccessListUserSessionsResponse(resp, "暂无会话记录",
			[]*agentrpc.AgentSessionItem{})
	}

	// 逐个会话读取首条消息作为标题 单个会话读取失败只跳过不中断整个列表
	sessions := make([]*agentrpc.AgentSessionItem, 0, len(sessionIDs))
	for _, sessionID := range sessionIDs {
		title, err := l.agentCache.GetSessionPreview(l.ctx, sessionID)
		if err != nil {
			l.Errorw("缓存操作失败：获取会话预览失败",
				logx.Field("user-id", userID),
				logx.Field("session-id", sessionID),
				logx.Field("error", err),
			)
			continue
		}
		if title == "" {
			title = "新对话"
		}

		sessions = append(sessions, &agentrpc.AgentSessionItem{
			SessionID: sessionID,
			Title:     title,
			CreatedAt: time.Now().Unix(), // TODO: 缓存暂未记录会话创建时间，待底层补充后回填
		})
	}

	l.Infow("站点助手会话列表获取成功",
		logx.Field("user-id", userID),
		logx.Field("session-count", len(sessions)),
	)
	return l.agentResponse.SuccessListUserSessionsResponse(resp, "会话列表加载完成！", sessions)
}
