package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"go.uber.org/zap"
)

type revokeTokenLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func newRevokeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) revokeTokenLogic {
	return revokeTokenLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l revokeTokenLogic) revoke(token string, all bool) (*identityrpc.Response, error) {
	parse := l.svcCtx.Authentication.ParseRefreshToken
	if all {
		parse = l.svcCtx.Authentication.ParseAccessToken
	}
	claim, err := parse(token)
	if err != nil || claim == nil || claim.ID == "" {
		code := errcode.RefreshTokenInvalid
		if all {
			code = errcode.RevokeTokenFail
		}
		l.Debug("撤销令牌请求的凭证无效或已过期",
			zap.Any("all-sessions", all),
			zap.Any("code", code),
		)
		return l.svcCtx.IdentityResponse.FailResponse(nil, "身份凭证无效或已过期", errcode.Unauthorized, int64(code))
	}
	if all {
		err = l.svcCtx.IdentityRepository.RevokeAllUserTokens(l.ctx, claim.ID)
	} else {
		err = l.svcCtx.IdentityRepository.RevokeUserToken(l.ctx, claim.ID, token)
	}
	if err != nil {
		l.Error("撤销 Refresh Token 失败",
			zap.Any("user-id", claim.ID),
			zap.Any("all-sessions", all),
		)
		return l.svcCtx.IdentityResponse.FailResponse(nil, "退出失败，请重试", errcode.InternalError, errcode.RevokeTokenFail)
	}
	l.Info("撤销令牌成功",
		zap.Any("user-id", claim.ID),
		zap.Any("all-sessions", all),
	)
	return l.svcCtx.IdentityResponse.SuccessResponse(nil, "已退出，Refresh Token 已失效")
}
