package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"go.uber.org/zap"
)

type LoginByEmailLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginByEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginByEmailLogic {
	return &LoginByEmailLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 通过邮箱验证登录
func (l *LoginByEmailLogic) LoginByEmail(in *identityrpc.LoginByEmailRequest) (*identityrpc.GenerateTokenResponse, error) {
	resp := new(identityrpc.GenerateTokenResponse)

	// 验证码获取与校验
	verificationCode, err := l.svcCtx.NoticeCache.GetVerificationCode(l.ctx, in.Email, "login")
	if err != nil {
		l.Error("缓存操作失败：查询登录验证码失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "获取验证码失败！",
			errcode.InvalidParam, errcode.GetAuthVerificationCodeFail)
	}
	if verificationCode == "" {
		l.Error("读取到的登录验证码为空",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "无效的验证码，请检查邮箱或验证码是否正确！",
			errcode.InvalidParam, errcode.VerificationCodeExpired)
	}
	if verificationCode != in.VerificationCode {
		l.Error("输入验证码与缓存验证码不同",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "验证码输入有误！",
			errcode.InvalidParam, errcode.VerificationCodeInvalid)
	}

	// 检验邮箱是否存在
	emailExist, err := l.svcCtx.IdentityRepository.CheckEmailExists(l.ctx, in.Email)
	if err != nil {
		l.Error("数据库操作失败：校验邮箱是否存在失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if !emailExist {
		l.Error("用户邮箱不存在",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "邮箱输入有误！",
			errcode.InvalidParam, errcode.EmailNotFound)
	}

	// 获取用户ID
	id, err := l.svcCtx.IdentityRepository.GetUserIDByEmail(l.ctx, in.Email)
	if err != nil {
		l.Error("数据库操作失败：根据邮箱查询用户ID失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if id == "" {
		l.Error("根据邮箱查询到的用户ID为空",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailGenerateTokenResponse(resp, "账号信息异常，请联系管理员！",
			errcode.InvalidParam, errcode.AccountNotFound)
	}

	// 信息校验完成后删除验证码信息
	err = l.svcCtx.NoticeCache.DeleteVerificationCode(l.ctx, in.Email, "login")
	if err != nil { // 缓存删除失败但不反馈 仅日志记录
		l.Error("缓存操作失败：删除登录验证码失败",
			zap.Any("user-info", []string{id, in.Email}),
			zap.Any("error", err),
		)
	}

	l.Info("用户通过邮箱验证登录成功",
		zap.Any("user-info", []string{id, in.Email}),
	)
	// 只有凭证验证通过后，才能为本次登录签发令牌。
	ctx := l.svcCtx.Ctxdata.StoreUserIDInContext(l.ctx, id)
	return NewGenerateTokenLogic(ctx, l.svcCtx).GenerateToken(&identityrpc.GenerateTokenRequest{ID: id})
}
