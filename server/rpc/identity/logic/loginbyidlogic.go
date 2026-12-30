package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"go.uber.org/zap"
)

type LoginByIDLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginByIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginByIDLogic {
	return &LoginByIDLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 通过账号登录
func (l *LoginByIDLogic) LoginByID(in *identityrpc.LoginByIDRequest) (*identityrpc.GenerateTokenResponse, error) {
	// todo: 后期增加布隆过滤器
	resp := new(identityrpc.GenerateTokenResponse)

	// 密码格式判断
	_, err := validate.NewIdentityValidate().ValidatePasswordFormat(in.Password)
	if err != nil {
		l.Error("校验密码格式失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "密码格式输入有误！",
			errcode.InvalidParam, errcode.PasswordInvalidFormat)
	}

	// 根据账号返回密码
	hashPwd, err := l.svcCtx.IdentityRepository.GetUserPasswordByID(l.ctx, in.ID)
	if err != nil {
		l.Error("数据库操作失败：根据用户ID查询用户密码失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if hashPwd == "" {
		l.Error("根据用户ID查询到的用户密码为空，用户账号不存在",
			zap.Any("user-info", in.ID),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "账号输入有误！",
			errcode.InvalidParam, errcode.AccountNotFound)
	}

	// 密码对比
	ok, err := l.svcCtx.Crypt.CheckPasswords(in.Password, hashPwd)
	if err != nil {
		l.Error("密码校验失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "密码加密失败！",
			errcode.InvalidParam, errcode.PasswordCheckFail)
	}
	if !ok {
		l.Error("密码输入错误",
			zap.Any("user-info", in.ID),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "密码输入有误！",
			errcode.InvalidParam, errcode.PasswordIncorrect)
	}

	l.Info("用户账号密码登录成功",
		zap.Any("user-info", in.ID),
	)
	// 只有凭证验证通过后，才能为本次登录签发令牌。
	ctx := l.svcCtx.Ctxdata.StoreUserIDInContext(l.ctx, in.ID)
	return NewGenerateTokenLogic(ctx, l.svcCtx).GenerateToken(&identityrpc.GenerateTokenRequest{ID: in.ID})
}
