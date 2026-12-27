package logic

import (
	"context"
	"time"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGenerateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateTokenLogic {
	return &GenerateTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 生成用户Token
func (l *GenerateTokenLogic) GenerateToken(in *identityrpc.GenerateTokenRequest) (*identityrpc.GenerateTokenResponse, error) {
	resp := new(identityrpc.GenerateTokenResponse)

	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "用户ID校验失败！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if id != in.ID {
		l.Errorw("请求发起者ID与被操作ID不同",
			logx.Field("user-id||operator-id", []string{id, in.ID}),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "用户操作异常！",
			errcode.InvalidParam, errcode.IdentityOperationOutOfBounds)
	}

	accessToken, refreshToken, err := l.svcCtx.Authentication.GenerateDoubleToken(in.ID)
	if err != nil {
		l.Errorw("生成用户Token失败",
			logx.Field("user-info", id),
			logx.Field("error", err),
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
		l.Errorw("数据库操作失败：存储用户Token失败",
			logx.Field("user-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "Token存储失败！",
			errcode.InvalidParam, errcode.SaveTokenFail)
	}

	l.Infow("生成用户Token成功",
		logx.Field("user-info", id),
	)
	return l.svcCtx.IdentityResponse.SuccessGenerateTokenResponse(resp, accessToken, refreshToken)
}
