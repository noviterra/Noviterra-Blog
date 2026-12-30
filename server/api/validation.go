package api

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

var agentFields = map[string]string{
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

func validationMessage(err error) string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) && len(errs) > 0 {
		field := errs[0].Field()
		if name, ok := agentFields[field]; ok {
			return name + "格式错误！"
		}
		return field + "格式错误！"
	}
	return "参数校验失败：" + err.Error()
}

func logValidationFailure(logger *zap.Logger, message string, err error) {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) && len(errs) > 0 {
		logger.Debug(message,
			zap.Any("field", errs[0].Field()),
			zap.Any("rule", errs[0].Tag()),
		)
		return
	}
	logger.Debug(message)
}

var articleFields = map[string]string{
	"ArticleID":   "文章ID",
	"PublisherID": "发布者ID",
	"Page":        "页数",
	"PageSize":    "数量",
	"Title":       "文章标题",
	"Content":     "文章内容",
	"Cover":       "封面",
	"Tags":        "标签",
	"Information": "简介",
	"Query":       "检索关键词",
	"CreatedAt":   "创建时间",
	"UpdatedAt":   "更新时间",
	"Action":      "操作类型",
	"ActionTime":  "操作时间",
	"UserID":      "用户ID",
	"Fields":      "查询类型",
	"ArticleList": "归档文章列表",
	"Filename":    "正文图片文件名",
	"Category":    "文章类型",
}

var commentFields = map[string]string{
	// CommentArticleRequest
	"Comment":  "评论结构体信息",
	"Address":  "评论地点",
	"ParentID": "父评论ID",
	"Page":     "页码",
	"PageSize": "分页大小",
	"ID":       "评论ID",

	// ArticleComment（嵌套在 Comment 内）
	"Comment.Root":      "回复所在的首评论",
	"Comment.CommentID": "被回复的评论唯一标识",
	"Comment.SpeakerID": "评论者ID",
	"Comment.Content":   "评论内容",

	// LikeArticleRequest / CollectArticleRequest
	"ArticleID": "文章ID",
	"Action":    "操作类型",
}

var fileFields = map[string]string{
	"Field":      "图片上传领域",
	"OperatorID": "操作者ID",
}

var identityFields = map[string]string{
	"ID":               "用户ID",
	"Email":            "邮箱",
	"Type":             "邮箱作用",
	"Password":         "密码",
	"VerificationCode": "验证码",
	"NewPassword":      "新密码",
	"VerifPassword":    "确认新密码",
	"RefreshToken":     "身份凭证",
	"OldPassword":      "旧密码",
}

var noticeFields = map[string]string{
	"Email":   "邮箱",
	"Type":    "邮箱作用",
	"Title":   "公告标题",
	"Message": "公告正文",
	"ID":      "公告ID",
}

var siteFields = map[string]string{
	"Link":            "有效友链接",
	"LinkLogo":        "网页Logo",
	"LinkName":        "网页名称",
	"SelfInformation": "网页介绍",
	"Email":           "联系邮箱",
	"Field":           "关于内容分类",
}

var userFields = map[string]string{
	// 用户基础信息
	"ID":               "用户ID",
	"Role":             "用户角色",
	"Username":         "用户名",
	"Email":            "邮箱",
	"Avatar":           "头像",
	"Age":              "年龄",
	"Gender":           "性别",
	"SelfIntroduction": "个人简介",
	"SelfLink":         "个人链接列表",
	"LinkName":         "链接名称",
	"Link":             "链接地址",

	// 密码相关
	"OldPassword":      "旧密码",
	"NewPassword":      "新密码",
	"VerificationCode": "验证码",

	// 分页相关
	"Page": "页数",
	"Size": "页面展示用户数量",
}
