package logic

import (
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
)

type class map[string]string

var TypeName = class{
	"Link":            "有效友链接",
	"LinkLogo":        "网页Logo",
	"LinkName":        "网页名称",
	"SelfInformation": "网页介绍",
	"Email":           "联系邮箱",
	"Field":           "关于内容分类",
}

var Validate = validator.New()

// 基础响应体暴露于包内 供全部返回types.Response的logic使用 特殊结构体响应绑定在各自logic之下

func successResponse(resp *types.Response, msg string) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}

	resp.Message = msg
	resp.Status = errcode.RequestSuccess
	resp.Code = errcode.Success

	return resp, nil
}

func failResponse(resp *types.Response, msg string, status, code int) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}

	resp.Message = msg
	resp.Status = status
	resp.Code = code

	return resp, nil
}

func failResponseWithErr(resp *types.Response, err error, status, code int) (*types.Response, error) {
	return failResponse(resp, "服务失败："+err.Error(), status, code)
}
