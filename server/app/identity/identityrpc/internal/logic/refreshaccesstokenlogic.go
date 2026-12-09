package logic

import (
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"time"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/app/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	refreshAccessTokenAuthentication interface {
		ParseRefreshToken(tokenStr string) (*jwtauth.UserClaims, error)
		GenerateDoubleToken(id string) (string, string, error)
		ReturnRefreshTokenExpire() int64
	}
	refreshAccessTokenIdentityRepository interface {
		GetUserAccountStatus(ctx context.Context, id string) (int, error)
		RotateUserToken(ctx context.Context, oldToken string, userToken model.UserRefreshToken) (bool, error)
	}
	refreshAccessTokenIdentityResponse interface {
		SuccessRefreshAccessTokenResponse(resp *identityrpc.RefreshAccessTokenResponse,
			accessToken, refreshToken string) (*identityrpc.RefreshAccessTokenResponse, error)
		FailRefreshAccessTokenResponse(resp *identityrpc.RefreshAccessTokenResponse,
			msg string, status int32, code int64) (*identityrpc.RefreshAccessTokenResponse, error)
		FailRefreshAccessTokenResponseWithErr(resp *identityrpc.RefreshAccessTokenResponse,
			err error) (*identityrpc.RefreshAccessTokenResponse, error)
	}
)

type RefreshAccessTokenLogic struct {
	ctx                context.Context
	identityRepository refreshAccessTokenIdentityRepository
	authentication     refreshAccessTokenAuthentication
	identityResponse   refreshAccessTokenIdentityResponse
	logx.Logger
}

func NewRefreshAccessTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshAccessTokenLogic {
	return &RefreshAccessTokenLogic{
		ctx:                ctx,
		identityRepository: svcCtx.IdentityRepository,
		authentication:     svcCtx.Authentication,
		identityResponse:   svcCtx.IdentityResponse,
		Logger:             logx.WithContext(ctx),
	}
}

// 刷新用户AccessToken
func (l *RefreshAccessTokenLogic) RefreshAccessToken(in *identityrpc.RefreshAccessTokenARequest) (*identityrpc.RefreshAccessTokenResponse, error) {
	resp := new(identityrpc.RefreshAccessTokenResponse)

	// 解析RefreshToken
	claim, err := l.authentication.ParseRefreshToken(in.GetRefreshToken())
	if err != nil {
		l.Errorw("解析RefreshToken失败",
			logx.Field("error", err),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(resp, "账号信息校验失败！",
			errcode.InvalidParam, errcode.RefreshTokenInvalid)
	}

	status, err := l.identityRepository.GetUserAccountStatus(l.ctx, claim.ID)
	if err != nil {
		l.Errorw("数据库操作失败：校验用户ID是否存在失败",
			logx.Field("user-info", claim.ID),
			logx.Field("error", err),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if status != 0 {
		l.Errorw("用户账号不存在",
			logx.Field("user-info", claim.ID),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(resp, "账号不可用，请重新登录",
			errcode.Unauthorized, errcode.RefreshTokenInvalid)
	}

	// 生成Token
	accessToken, refreshToken, err := l.authentication.GenerateDoubleToken(claim.ID)
	if err != nil {
		l.Errorw("刷新用户Token失败",
			logx.Field("user-info", claim.ID),
			logx.Field("error", err),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(resp, "Token刷新失败，请重新登录！",
			errcode.InvalidParam, errcode.GenerateTokenFail)
	}

	// Token存储
	now := time.Now()
	rotated, err := l.identityRepository.RotateUserToken(
		l.ctx,
		in.GetRefreshToken(),
		model.UserRefreshToken{
			ID:           claim.ID,
			RefreshToken: refreshToken,
			UpdatedAt:    now,
			ExpireAt:     now.Add(time.Duration(l.authentication.ReturnRefreshTokenExpire()) * time.Second),
		},
	)
	if err != nil {
		l.Errorw("数据库操作失败：更新用户Token失败",
			logx.Field("user-info", claim.ID),
			logx.Field("error", err),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.SaveTokenFail)
	}

	if !rotated {
		l.Debugw("刷新请求的 Refresh Token 已失效",
			logx.Field("user-id", claim.ID),
		)
		return l.identityResponse.FailRefreshAccessTokenResponse(
			resp,
			"Refresh Token 已失效，请重新登录",
			errcode.Unauthorized,
			errcode.RefreshTokenInvalid,
		)
	}

	l.Infow("刷新用户AccessToken成功",
		logx.Field("user-info", claim.ID),
	)
	return l.identityResponse.SuccessRefreshAccessTokenResponse(resp, accessToken, refreshToken)
}
