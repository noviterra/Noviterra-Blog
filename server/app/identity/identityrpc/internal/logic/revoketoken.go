package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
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
		l.Debugw("撤销令牌请求的凭证无效或已过期",
			logx.Field("all-sessions", all),
			logx.Field("code", code),
		)
		return l.svcCtx.IdentityResponse.FailResponse(nil, "身份凭证无效或已过期", errcode.Unauthorized, int64(code))
	}
	if all {
		err = l.svcCtx.IdentityRepository.RevokeAllUserTokens(l.ctx, claim.ID)
	} else {
		err = l.svcCtx.IdentityRepository.RevokeUserToken(l.ctx, claim.ID, token)
	}
	if err != nil {
		l.Errorw("撤销 Refresh Token 失败",
			logx.Field("user-id", claim.ID),
			logx.Field("all-sessions", all),
		)
		return l.svcCtx.IdentityResponse.FailResponse(nil, "退出失败，请重试", errcode.InternalError, errcode.RevokeTokenFail)
	}
	l.Infow("撤销令牌成功",
		logx.Field("user-id", claim.ID),
		logx.Field("all-sessions", all),
	)
	return l.svcCtx.IdentityResponse.SuccessResponse(nil, "已退出，Refresh Token 已失效")
}
