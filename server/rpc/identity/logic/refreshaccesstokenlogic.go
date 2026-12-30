package logic

import (
	"context"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"go.uber.org/zap"
)

type RefreshAccessTokenLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefreshAccessTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshAccessTokenLogic {
	return &RefreshAccessTokenLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 刷新用户AccessToken
func (l *RefreshAccessTokenLogic) RefreshAccessToken(in *identityrpc.RefreshAccessTokenARequest) (*identityrpc.RefreshAccessTokenResponse, error) {
	resp := new(identityrpc.RefreshAccessTokenResponse)

	// 解析RefreshToken
	claim, err := l.svcCtx.Authentication.ParseRefreshToken(in.GetRefreshToken())
	if err != nil {
		l.Error("解析RefreshToken失败",
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(resp, "账号信息校验失败！",
			errcode.InvalidParam, errcode.RefreshTokenInvalid)
	}

	status, err := l.svcCtx.IdentityRepository.GetUserAccountStatus(l.ctx, claim.ID)
	if err != nil {
		l.Error("数据库操作失败：校验用户ID是否存在失败",
			zap.Any("user-info", claim.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if status != 0 {
		l.Error("用户账号不存在",
			zap.Any("user-info", claim.ID),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(resp, "账号不可用，请重新登录",
			errcode.Unauthorized, errcode.RefreshTokenInvalid)
	}

	// 生成Token
	accessToken, refreshToken, err := l.svcCtx.Authentication.GenerateDoubleToken(claim.ID)
	if err != nil {
		l.Error("刷新用户Token失败",
			zap.Any("user-info", claim.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(resp, "Token刷新失败，请重新登录！",
			errcode.InvalidParam, errcode.GenerateTokenFail)
	}

	// Token存储
	now := time.Now()
	rotated, err := l.svcCtx.IdentityRepository.RotateUserToken(
		l.ctx,
		in.GetRefreshToken(),
		model.UserRefreshToken{
			ID:           claim.ID,
			RefreshToken: refreshToken,
			UpdatedAt:    now,
			ExpireAt:     now.Add(time.Duration(l.svcCtx.Authentication.ReturnRefreshTokenExpire()) * time.Second),
		},
	)
	if err != nil {
		l.Error("数据库操作失败：更新用户Token失败",
			zap.Any("user-info", claim.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.SaveTokenFail)
	}

	if !rotated {
		l.Debug("刷新请求的 Refresh Token 已失效",
			zap.Any("user-id", claim.ID),
		)
		return l.svcCtx.IdentityResponse.FailRefreshAccessTokenResponse(
			resp,
			"Refresh Token 已失效，请重新登录",
			errcode.Unauthorized,
			errcode.RefreshTokenInvalid,
		)
	}

	l.Info("刷新用户AccessToken成功",
		zap.Any("user-info", claim.ID),
	)
	return l.svcCtx.IdentityResponse.SuccessRefreshAccessTokenResponse(resp, accessToken, refreshToken)
}
