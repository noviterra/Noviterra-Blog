package logic

import (
	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/agent/rag"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

const maxBlogTitleRunes = 255

type (
	inputBlogDataCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	inputBlogDataIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	inputBlogDataSnowflake interface {
		GenerateSnowFlakeID() int64
	}
	inputBlogDataIndexer interface {
		InputBlogData(ctx context.Context, blogID int64, title, content string) (*rag.BlogInputReport, error)
	}
	inputBlogDataResponse interface {
		SuccessInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
			msg string, blogID, chunkCount, embeddedCount int64) (*agentrpc.InputBlogDataResponse, error)
		FailInputBlogDataResponse(resp *agentrpc.InputBlogDataResponse,
			msg string, status int32, code int64) (*agentrpc.InputBlogDataResponse, error)
	}
	InputBlogDataLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata       inputBlogDataCtxData
		identity      inputBlogDataIdentityRepository
		snowflake     inputBlogDataSnowflake
		indexer       inputBlogDataIndexer
		agentResponse inputBlogDataResponse
	}
)

func NewInputBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InputBlogDataLogic {
	return &InputBlogDataLogic{
		ctx:           ctx,
		Logger:        logx.WithContext(ctx),
		ctxdata:       svcCtx.CtxData,
		identity:      svcCtx.IdentityRepository,
		snowflake:     svcCtx.Snowflake,
		indexer:       svcCtx.AgentIndexer,
		agentResponse: svcCtx.AgentResponse,
	}
}

// InputBlogData 输入手动知识库内容 生成BlogID后切片、向量化并写入知识库。
func (l *InputBlogDataLogic) InputBlogData(
	in *agentrpc.InputBlogDataRequest,
) (*agentrpc.InputBlogDataResponse, error) {
	resp := new(agentrpc.InputBlogDataResponse)
	if in == nil {
		return l.agentResponse.FailInputBlogDataResponse(resp, "请求参数不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	title := strings.TrimSpace(in.GetTitle())
	content := strings.TrimSpace(in.GetContent())
	if title == "" || content == "" {
		return l.agentResponse.FailInputBlogDataResponse(resp, "标题和正文不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}
	if len([]rune(title)) > maxBlogTitleRunes {
		return l.agentResponse.FailInputBlogDataResponse(resp, "标题不能超过255个字符！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debugw("输入知识库内容：上下文缺少操作者ID")
		return l.agentResponse.FailInputBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identity.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("输入知识库内容：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.agentResponse.FailInputBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("输入知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.agentResponse.FailInputBlogDataResponse(resp, "权限不足，无法输入知识库内容！",
			errcode.Forbidden, errcode.AgentBlogInputFail)
	}

	blogID := l.snowflake.GenerateSnowFlakeID()
	if blogID <= 0 {
		l.Errorw("输入知识库内容：生成BlogID失败",
			logx.Field("user-id", operator),
		)
		return l.agentResponse.FailInputBlogDataResponse(resp, "生成知识库内容ID失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	report, err := l.indexer.InputBlogData(l.ctx, blogID, title, content)
	if err != nil {
		l.Errorw("输入知识库内容失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
			logx.Field("error", err),
		)
		return l.agentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if report == nil {
		l.Errorw("输入知识库内容未返回处理结果",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
		)
		return l.agentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	l.Infow("输入知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", report.BlogID),
		logx.Field("chunk-count", report.ChunkCount),
		logx.Field("embedded-count", report.EmbeddedCount),
	)
	return l.agentResponse.SuccessInputBlogDataResponse(resp, "知识库内容输入完成！",
		report.BlogID, report.ChunkCount, report.EmbeddedCount)
}
