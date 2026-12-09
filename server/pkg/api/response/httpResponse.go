package response

import (
	"context"
	"errors"
	"net/http"

	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type httpErrorResponse struct {
	Status  int    `json:"status"`
	Code    int    `json:"errcode"`
	Message string `json:"message"`
}

// RegisterHTTPErrorHandler 为 goctl 生成的 handler 提供统一错误响应，不把底层错误原文返回给客户端。
func RegisterHTTPErrorHandler() {
	httpx.SetErrorHandlerCtx(httpError)
}

func httpError(ctx context.Context, err error) (int, any) {
	body := httpErrorResponse{
		Status:  errcode.InternalError,
		Code:    errcode.ServerFailure,
		Message: "服务暂不可用",
	}
	var inputErr *requestError
	switch {
	case errors.As(err, &inputErr):
		body = httpErrorResponse{
			Status:  errcode.InvalidParam,
			Code:    errcode.InvalidRequest,
			Message: "请求格式无效",
		}
	case errors.Is(err, context.DeadlineExceeded):
		body.Status = errcode.GatewayTimeout
	case err != nil:
		switch status.Code(err) {
		case codes.InvalidArgument:
			body = httpErrorResponse{
				Status:  errcode.InvalidParam,
				Code:    errcode.InvalidRequest,
				Message: "请求参数无效",
			}
		case codes.DeadlineExceeded:
			body.Status = errcode.GatewayTimeout
		case codes.Unavailable:
			body.Status = errcode.ServiceUnavail
		}
	}
	if body.Code == errcode.ServerFailure {
		logx.WithContext(ctx).Errorw("处理 HTTP 请求失败", logx.Field("grpc-code", status.Code(err).String()))
	}
	return body.Status, body
}

type requestError struct{ err error }

func (e *requestError) Error() string { return e.err.Error() }
func (e *requestError) Unwrap() error { return e.err }

// InvalidHTTPRequest 区分解析请求失败和 handler 执行失败。
func InvalidHTTPRequest(err error) error { return &requestError{err: err} }

func WriteHTTPError(ctx context.Context, w http.ResponseWriter, status, code int, message string) {
	httpx.WriteJsonCtx(ctx, w, status, httpErrorResponse{
		Status:  status,
		Code:    code,
		Message: message,
	})
}
