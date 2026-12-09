package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type revokeTokenRepository interface {
	RevokeUserToken(ctx context.Context, id, token string) error
	RevokeAllUserTokens(ctx context.Context, id string) error
}

type revokeTokenAuthentication interface {
	ParseRefreshToken(string) (*jwtauth.UserClaims, error)
	ParseAccessToken(string) (*jwtauth.UserClaims, error)
}

type revokeTokenResponse interface {
	SuccessResponse(resp *identityrpc.Response, msg string) (*identityrpc.Response, error)
	FailResponse(resp *identityrpc.Response, msg string, status int32, code int64) (*identityrpc.Response, error)
}

type revokeTokenLogic struct {
	logx.Logger
	ctx      context.Context
	repo     revokeTokenRepository
	auth     revokeTokenAuthentication
	response revokeTokenResponse
}

func newRevokeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) revokeTokenLogic {
	return revokeTokenLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		repo:     svcCtx.IdentityRepository,
		auth:     svcCtx.Authentication,
		response: svcCtx.IdentityResponse,
	}
}

func (l revokeTokenLogic) revoke(token string, all bool) (*identityrpc.Response, error) {
	parse := l.auth.ParseRefreshToken
	if all {
		parse = l.auth.ParseAccessToken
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
		return l.response.FailResponse(nil, "身份凭证无效或已过期", errcode.Unauthorized, int64(code))
	}
	if all {
		err = l.repo.RevokeAllUserTokens(l.ctx, claim.ID)
	} else {
		err = l.repo.RevokeUserToken(l.ctx, claim.ID, token)
	}
	if err != nil {
		l.Errorw("撤销 Refresh Token 失败",
			logx.Field("user-id", claim.ID),
			logx.Field("all-sessions", all),
		)
		return l.response.FailResponse(nil, "退出失败，请重试", errcode.InternalError, errcode.RevokeTokenFail)
	}
	l.Infow("撤销令牌成功",
		logx.Field("user-id", claim.ID),
		logx.Field("all-sessions", all),
	)
	return l.response.SuccessResponse(nil, "已退出，Refresh Token 已失效")
}
