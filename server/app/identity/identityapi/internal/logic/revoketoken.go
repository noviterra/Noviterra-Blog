package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type revokeTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func newRevokeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) revokeTokenLogic {
	return revokeTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l revokeTokenLogic) rpcContext() context.Context {
	return metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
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
	rep, err := l.svcCtx.IdentityModel.Logout(l.rpcContext(), &identityrpc.LogoutRequest{RefreshToken: req.RefreshToken})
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
	rep, err := l.svcCtx.IdentityModel.LogoutAll(l.rpcContext(), &identityrpc.LogoutAllRequest{AccessToken: parts[1]})
	return l.toResponse(rep, err)
}
