package response

import (
	"net/http"

	"Noviterra/server/api/dto"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/gin-gonic/gin"
)

// write 是普通 HTTP 响应的唯一写入点。已开始的 SSE 流不能再追加 JSON。
func write(c *gin.Context, status int, body any) {
	if c.Writer.Written() {
		return
	}

	c.JSON(status, body)
}

func result(message string, status, code int) dto.Response {
	return dto.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func coded(message string, status, code int) dto.CodeResponse {
	return dto.CodeResponse{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func success(message string) dto.Response {
	return result(message, errcode.RequestSuccess, errcode.Success)
}

func codeSuccess(message string) dto.CodeResponse {
	return coded(message, errcode.RequestSuccess, errcode.Success)
}

// Success 和 Fail 用于通过响应体表达业务状态、HTTP 状态固定为 200 的接口。
func Success(c *gin.Context, message string) {
	write(c, http.StatusOK, success(message))
}

func Fail(c *gin.Context, message string, status, code int) {
	write(c, http.StatusOK, result(message, status, code))
}

// Status 同时设置 HTTP 状态和响应体里的 status。
func Status(c *gin.Context, message string, status, code int) {
	write(c, status, result(message, status, code))
}

// Code 用于文件与助手的基础响应。
func Code(c *gin.Context, message string, status, code int) {
	write(c, status, coded(message, status, code))
}
