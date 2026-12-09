package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type revokeTokenClient interface {
	Logout(context.Context, *identityrpc.LogoutRequest, ...grpc.CallOption) (*identityrpc.Response, error)
	LogoutAll(context.Context, *identityrpc.LogoutAllRequest, ...grpc.CallOption) (*identityrpc.Response, error)
}

type revokeTokenLogic struct {
	logx.Logger
	ctx    context.Context
	client revokeTokenClient
	token  interface {
		GetServiceTokenInConf() string
		GetSkipTokenInConf() string
	}
}

func newRevokeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) revokeTokenLogic {
	return revokeTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		client: svcCtx.IdentityModel,
		token:  svcCtx.ServiceTokenInterceptor,
	}
}

func (l revokeTokenLogic) rpcContext() context.Context {
	return metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.token.GetServiceTokenInConf(),
		"skip-token", l.token.GetSkipTokenInConf(),
	)
}

func (l revokeTokenLogic) toResponse(rep *identityrpc.Response, err error) *types.Response {
	if err != nil || rep.GetStatus() == 0 {
		l.Errorw("撤销凭证 RPC 调用失败或响应不完整",
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return &types.Response{
			Status:  errcode.InternalError,
			Code:    errcode.RevokeTokenFail,
			Message: "退出失败，请重试",
		}
	}
	return &types.Response{
		Status:  int(rep.Status),
		Code:    int(rep.Code),
		Message: rep.Message,
	}
}

func (l revokeTokenLogic) logout(req *types.LogoutRequest) *types.Response {
	if Validate.Struct(req) != nil {
		return &types.Response{
			Status:  errcode.InvalidParam,
			Code:    errcode.RefreshTokenInvalid,
			Message: "Refresh Token 无效",
		}
	}
	rep, err := l.client.Logout(l.rpcContext(), &identityrpc.LogoutRequest{RefreshToken: req.RefreshToken})
	return l.toResponse(rep, err)
}

func (l revokeTokenLogic) logoutAll(req *types.LogoutAllRequest) *types.Response {
	parts := strings.Fields(req.Authorization)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) > 1024 {
		return &types.Response{
			Status:  errcode.Unauthorized,
			Code:    errcode.RevokeTokenFail,
			Message: "请提供有效的 Bearer Access Token",
		}
	}
	rep, err := l.client.LogoutAll(l.rpcContext(), &identityrpc.LogoutAllRequest{AccessToken: parts[1]})
	return l.toResponse(rep, err)
}
