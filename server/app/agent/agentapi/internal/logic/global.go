package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"errors"

	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
)

var Validate = validator.New()

type class map[string]string

var TypeName = class{
	"Query":            "问题",
	"Model":            "问答服务商",
	"ModelName":        "问答模型名",
	"ModelAPIKey":      "问答密钥",
	"ModelBaseURL":     "问答服务地址",
	"EmbeddingModel":   "向量服务商",
	"EmbeddingName":    "向量模型名",
	"EmbeddingAPIKey":  "向量密钥",
	"EmbeddingBaseURL": "向量服务地址",
	"SessionID":        "会话ID",
	"User":             "用户",
	"Full":             "全量重建",
	"BlogID":           "知识库内容ID",
	"Title":            "标题",
	"Content":          "正文",
}

const (
	SSEEventSession = "session"
	SSEEventSources = "sources"
	SSEEventDelta   = "delta"
	SSEEventDone    = "done"
	SSEEventError   = "error"
)

func validationMessage(err error) string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) && len(errs) > 0 {
		field := errs[0].Field()
		if name, ok := TypeName[field]; ok {
			return name + "格式错误！"
		}
		return field + "格式错误！"
	}
	return "参数校验失败：" + err.Error()
}

func toSourceRefs(refs []*agentrpc.SourceRef) []types.SourceRef {
	if len(refs) == 0 {
		return nil
	}
	result := make([]types.SourceRef, 0, len(refs))
	for _, ref := range refs {
		result = append(result, types.SourceRef{
			ArticleID:  ref.ArticleID,
			Title:      ref.Title,
			Snippet:    ref.Snippet,
			Score:      ref.Score,
			ChunkIndex: int(ref.ChunkIndex),
		})
	}
	return result
}

func toSources(sources []*agentrpc.Source) []types.Source {
	result := make([]types.Source, 0, len(sources))
	for _, source := range sources {
		result = append(result, types.Source{
			ArticleID:  source.ArticleID,
			Title:      source.Title,
			Snippet:    source.Snippet,
			Score:      source.Score,
			ChunkIndex: source.ChunkIndex,
		})
	}
	return result
}

// 只记录校验字段和规则，不记录请求值。
func logValidationFailure(logger logx.Logger, message string, err error) {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) && len(errs) > 0 {
		logger.Debugw(message,
			logx.Field("field", errs[0].Field()),
			logx.Field("rule", errs[0].Tag()),
		)
		return
	}
	logger.Debugw(message)
}

func successResponse(resp *types.Response, msg string) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}
	resp.Status = errcode.RequestSuccess
	resp.Code = errcode.Success
	resp.Message = msg
	return resp, nil
}

func failResponse(resp *types.Response, msg string, status, code int) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}
	resp.Status = status
	resp.Code = code
	resp.Message = msg
	return resp, nil
}

func failResponseWithErr(resp *types.Response, err error, status, code int) (*types.Response, error) {
	return failResponse(resp, "服务错误："+err.Error(), status, code)
}
