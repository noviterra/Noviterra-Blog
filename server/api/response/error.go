package response

import (
	"context"
	"errors"

	"Noviterra/server/pkg/shared/errcode"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func BadRequest(c *gin.Context) {
	Abort(c, errcode.InvalidParam, errcode.InvalidRequest, "请求格式无效")
}

func Abort(c *gin.Context, status, code int, message string) {
	c.Abort()
	Status(c, message, status, code)
}

func Error(c *gin.Context, err error) {
	switch {
	case errors.Is(err, context.DeadlineExceeded), status.Code(err) == codes.DeadlineExceeded:
		Abort(c, errcode.GatewayTimeout, errcode.ServerFailure, "服务暂不可用")
	case status.Code(err) == codes.InvalidArgument:
		Abort(c, errcode.InvalidParam, errcode.InvalidRequest, "请求参数无效")
	case status.Code(err) == codes.Unavailable:
		Abort(c, errcode.ServiceUnavail, errcode.ServerFailure, "服务暂不可用")
	default:
		zap.L().Error("处理 HTTP 请求失败", zap.String("grpc-code", status.Code(err).String()))
		Abort(c, errcode.InternalError, errcode.ServerFailure, "服务暂不可用")
	}
}
