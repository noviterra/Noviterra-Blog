package logic

import (
	"context"
	"fmt"
	"strings"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"go.uber.org/zap"
)

const maxBlogTitleRunes = 255

type InputBlogDataLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInputBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InputBlogDataLogic {
	return &InputBlogDataLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// InputBlogData 输入手动知识库内容 生成BlogID后切片、向量化并写入知识库。
func (l *InputBlogDataLogic) InputBlogData(
	in *agentrpc.InputBlogDataRequest,
) (*agentrpc.InputBlogDataResponse, error) {
	resp := new(agentrpc.InputBlogDataResponse)
	if in == nil {
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "请求参数不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	title := strings.TrimSpace(in.GetTitle())
	content := strings.TrimSpace(in.GetContent())
	if title == "" || content == "" {
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "标题和正文不能为空！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}
	if len([]rune(title)) > maxBlogTitleRunes {
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "标题不能超过255个字符！",
			errcode.InvalidParam, errcode.AgentInvalidRequest)
	}

	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Debug("输入知识库内容：上下文缺少操作者ID")
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("输入知识库内容：读取操作者权限失败",
			zap.Any("user-id", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if role < model.RoleSuperAdmin {
		l.Info("输入知识库内容：拒绝非超级管理员操作",
			zap.Any("user-id", operator),
			zap.Any("role", role),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "权限不足，无法输入知识库内容！",
			errcode.Forbidden, errcode.AgentBlogInputFail)
	}

	blogID := l.svcCtx.Snowflake.GenerateSnowFlakeID()
	if blogID <= 0 {
		l.Error("输入知识库内容：生成BlogID失败",
			zap.Any("user-id", operator),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "生成知识库内容ID失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	report, err := l.svcCtx.AgentIndexer.InputBlogData(l.ctx, blogID, title, content)
	if err != nil {
		l.Error("输入知识库内容失败",
			zap.Any("user-id", operator),
			zap.Any("blog-id", blogID),
			zap.Any("error-type", fmt.Sprintf("%T", err)),
			zap.Any("error", err),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if report == nil {
		l.Error("输入知识库内容未返回处理结果",
			zap.Any("user-id", operator),
			zap.Any("blog-id", blogID),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	l.Info("输入知识库内容成功",
		zap.Any("user-id", operator),
		zap.Any("role", role),
		zap.Any("blog-id", report.BlogID),
		zap.Any("chunk-count", report.ChunkCount),
		zap.Any("embedded-count", report.EmbeddedCount),
	)
	return l.svcCtx.AgentResponse.SuccessInputBlogDataResponse(resp, "知识库内容输入完成！",
		report.BlogID, report.ChunkCount, report.EmbeddedCount)
}
