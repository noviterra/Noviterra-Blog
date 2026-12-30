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

type GenerateTokenLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGenerateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateTokenLogic {
	return &GenerateTokenLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 生成用户Token
func (l *GenerateTokenLogic) GenerateToken(in *identityrpc.GenerateTokenRequest) (*identityrpc.GenerateTokenResponse, error) {
	resp := new(identityrpc.GenerateTokenResponse)

	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "用户ID校验失败！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if id != in.ID {
		l.Error("请求发起者ID与被操作ID不同",
			zap.Any("user-id||operator-id", []string{id, in.ID}),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "用户操作异常！",
			errcode.InvalidParam, errcode.IdentityOperationOutOfBounds)
	}

	accessToken, refreshToken, err := l.svcCtx.Authentication.GenerateDoubleToken(in.ID)
	if err != nil {
		l.Error("生成用户Token失败",
			zap.Any("user-info", id),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "Token生成失败！",
			errcode.InvalidParam, errcode.GenerateTokenFail)
	}

	err = l.svcCtx.IdentityRepository.InsertUserToken(l.ctx, model.UserRefreshToken{
		ID:           in.ID,
		RefreshToken: refreshToken,
		CreateAt:     time.Now(),
		UpdatedAt:    time.Now(),
		ExpireAt:     time.Now().Add(time.Duration(l.svcCtx.Authentication.ReturnRefreshTokenExpire()) * time.Second),
	})
	if err != nil {
		l.Error("数据库操作失败：存储用户Token失败",
			zap.Any("user-info", id),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "Token存储失败！",
			errcode.InvalidParam, errcode.SaveTokenFail)
	}

	l.Info("生成用户Token成功",
		zap.Any("user-info", id),
	)
	return l.svcCtx.IdentityResponse.SuccessGenerateTokenResponse(resp, accessToken, refreshToken)
}
