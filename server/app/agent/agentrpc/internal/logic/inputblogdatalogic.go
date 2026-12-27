package logic

import (
	"context"
	"fmt"
	"strings"

	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

const maxBlogTitleRunes = 255

type InputBlogDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInputBlogDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InputBlogDataLogic {
	return &InputBlogDataLogic{
		Logger: logx.WithContext(ctx),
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
		l.Debugw("输入知识库内容：上下文缺少操作者ID")
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("输入知识库内容：读取操作者权限失败",
			logx.Field("user-id", operator),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "读取操作者权限失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if role < model.RoleSuperAdmin {
		l.Infow("输入知识库内容：拒绝非超级管理员操作",
			logx.Field("user-id", operator),
			logx.Field("role", role),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "权限不足，无法输入知识库内容！",
			errcode.Forbidden, errcode.AgentBlogInputFail)
	}

	blogID := l.svcCtx.Snowflake.GenerateSnowFlakeID()
	if blogID <= 0 {
		l.Errorw("输入知识库内容：生成BlogID失败",
			logx.Field("user-id", operator),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "生成知识库内容ID失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	report, err := l.svcCtx.AgentIndexer.InputBlogData(l.ctx, blogID, title, content)
	if err != nil {
		l.Errorw("输入知识库内容失败",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
			logx.Field("error-type", fmt.Sprintf("%T", err)),
			logx.Field("error", err),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}
	if report == nil {
		l.Errorw("输入知识库内容未返回处理结果",
			logx.Field("user-id", operator),
			logx.Field("blog-id", blogID),
		)
		return l.svcCtx.AgentResponse.FailInputBlogDataResponse(resp, "输入知识库内容失败！",
			errcode.InternalError, errcode.AgentBlogInputFail)
	}

	l.Infow("输入知识库内容成功",
		logx.Field("user-id", operator),
		logx.Field("role", role),
		logx.Field("blog-id", report.BlogID),
		logx.Field("chunk-count", report.ChunkCount),
		logx.Field("embedded-count", report.EmbeddedCount),
	)
	return l.svcCtx.AgentResponse.SuccessInputBlogDataResponse(resp, "知识库内容输入完成！",
		report.BlogID, report.ChunkCount, report.EmbeddedCount)
}
