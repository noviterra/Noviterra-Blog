package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getSessionDetailCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getSessionDetailResponse interface {
		SuccessGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
			msg string, sessionID int64, title string,
			messages []model.ChatMessage) (*agentrpc.GetSessionDetailResponse, error)
		FailGetSessionDetailResponse(resp *agentrpc.GetSessionDetailResponse,
			msg string, status int32, code int64) (*agentrpc.GetSessionDetailResponse, error)
		FailGetSessionDetailResponseWithErr(resp *agentrpc.GetSessionDetailResponse,
			err error) (*agentrpc.GetSessionDetailResponse, error)
	}
	getSessionDetailAgentCache interface {
		LoadSessionOwner(ctx context.Context, sessionID int64) (string, error)
		GetSessionPreview(ctx context.Context, sessionID int64) (string, error)
		Load(ctx context.Context, sessionID int64) ([]model.ChatMessage, error)
	}
	GetSessionDetailLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata       getSessionDetailCtxData
		agentResponse getSessionDetailResponse
		agentCache    getSessionDetailAgentCache
	}
)

func NewGetSessionDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSessionDetailLogic {
	return &GetSessionDetailLogic{
		ctx:           ctx,
		Logger:        logx.WithContext(ctx),
		ctxdata:       svcCtx.CtxData,
		agentResponse: svcCtx.AgentResponse,
		agentCache:    svcCtx.AgentCache,
	}
}

// 获取单个会话详情
func (l *GetSessionDetailLogic) GetSessionDetail(in *agentrpc.GetSessionDetailRequest) (*agentrpc.GetSessionDetailResponse, error) {
	resp := new(agentrpc.GetSessionDetailResponse)
	// 会话归属用户以拦截器写入上下文的用户ID为准 不接受仅由请求参数指定的用户
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("站点助手会话详情：上下文获取用户ID失败")
		return l.agentResponse.FailGetSessionDetailResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}
	if in.GetUserID() != "" && userID != in.GetUserID() {
		l.Errorw("站点助手会话详情：上下文用户ID与请求参数不一致",
			logx.Field("context-user-id", userID),
			logx.Field("param-user-id", in.GetUserID()),
		)
		return l.agentResponse.FailGetSessionDetailResponse(resp, "用户信息异常，请联系管理员！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验会话ID
	if in.GetSessionID() <= 0 {
		l.Errorw("站点助手会话详情：会话ID无效",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
		)
		return l.agentResponse.FailGetSessionDetailResponse(resp, "会话不存在！",
			errcode.NotFound, errcode.AgentInvalidRequest)
	}

	// 校验会话归属 只能读取自己的会话
	owner, err := l.agentCache.LoadSessionOwner(l.ctx, in.GetSessionID())
	if err != nil {
		l.Errorw("缓存操作失败：读取会话归属失败",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
			logx.Field("error", err),
		)
		return l.agentResponse.FailGetSessionDetailResponseWithErr(resp, err)
	}
	if owner == "" {
		l.Errorw("站点助手会话详情：会话不存在或已过期",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
		)
		return l.agentResponse.FailGetSessionDetailResponse(resp, "会话不存在或已过期！",
			errcode.NotFound, errcode.AgentInvalidRequest)
	}
	if owner != userID {
		l.Errorw("站点助手会话详情：无权访问他人会话",
			logx.Field("user-id", userID),
			logx.Field("session-owner", owner),
			logx.Field("session-id", in.GetSessionID()),
		)
		return l.agentResponse.FailGetSessionDetailResponse(resp, "无权访问该会话！",
			errcode.Forbidden, errcode.AgentInvalidRequest)
	}

	// 会话标题取首条消息预览 读取失败降级为默认标题 不阻塞详情返回
	title, err := l.agentCache.GetSessionPreview(l.ctx, in.GetSessionID())
	if err != nil {
		l.Errorw("缓存操作失败：获取会话预览失败",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
			logx.Field("error", err),
		)
	}
	if title == "" {
		title = "新对话"
	}

	// 加载完整对话历史
	messages, err := l.agentCache.Load(l.ctx, in.GetSessionID())
	if err != nil {
		l.Errorw("缓存操作失败：加载会话历史失败",
			logx.Field("user-id", userID),
			logx.Field("session-id", in.GetSessionID()),
			logx.Field("error", err),
		)
		return l.agentResponse.FailGetSessionDetailResponseWithErr(resp, err)
	}

	l.Infow("站点助手会话详情获取成功",
		logx.Field("user-id", userID),
		logx.Field("session-id", in.GetSessionID()),
		logx.Field("message-count", len(messages)),
	)
	return l.agentResponse.SuccessGetSessionDetailResponse(resp, "对话加载完成！",
		in.GetSessionID(), title, messages)
}
