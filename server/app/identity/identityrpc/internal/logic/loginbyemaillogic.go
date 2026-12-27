package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginByEmailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginByEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginByEmailLogic {
	return &LoginByEmailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 通过邮箱验证登录
func (l *LoginByEmailLogic) LoginByEmail(in *identityrpc.LoginByEmailRequest) (*identityrpc.LoginByEmailResponse, error) {
	resp := new(identityrpc.LoginByEmailResponse)

	// 验证码获取与校验
	verificationCode, err := l.svcCtx.NoticeCache.GetVerificationCode(l.ctx, in.Email, "login")
	if err != nil {
		l.Errorw("缓存操作失败：查询登录验证码失败",
			logx.Field("email", in.Email),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "获取验证码失败！",
			errcode.InvalidParam, errcode.GetAuthVerificationCodeFail)
	}
	if verificationCode == "" {
		l.Errorw("读取到的登录验证码为空",
			logx.Field("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "无效的验证码，请检查邮箱或验证码是否正确！",
			errcode.InvalidParam, errcode.VerificationCodeExpired)
	}
	if verificationCode != in.VerificationCode {
		l.Errorw("输入验证码与缓存验证码不同",
			logx.Field("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "验证码输入有误！",
			errcode.InvalidParam, errcode.VerificationCodeInvalid)
	}

	// 检验邮箱是否存在
	emailExist, err := l.svcCtx.IdentityRepository.CheckEmailExists(l.ctx, in.Email)
	if err != nil {
		l.Errorw("数据库操作失败：校验邮箱是否存在失败",
			logx.Field("email", in.Email),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if !emailExist {
		l.Errorw("用户邮箱不存在",
			logx.Field("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "邮箱输入有误！",
			errcode.InvalidParam, errcode.EmailNotFound)
	}

	// 获取用户ID
	id, err := l.svcCtx.IdentityRepository.GetUserIDByEmail(l.ctx, in.Email)
	if err != nil {
		l.Errorw("数据库操作失败：根据邮箱查询用户ID失败",
			logx.Field("email", in.Email),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "数据库操作异常！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}
	if id == "" {
		l.Errorw("根据邮箱查询到的用户ID为空",
			logx.Field("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailLoginByEmailResponse(resp, "账号信息异常，请联系管理员！",
			errcode.InvalidParam, errcode.AccountNotFound)
	}

	// 信息校验完成后删除验证码信息
	err = l.svcCtx.NoticeCache.DeleteVerificationCode(l.ctx, in.Email, "login")
	if err != nil { // 缓存删除失败但不反馈 仅日志记录
		l.Errorw("缓存操作失败：删除登录验证码失败",
			logx.Field("user-info", []string{id, in.Email}),
			logx.Field("error", err),
		)
	}

	l.Infow("用户通过邮箱验证登录成功",
		logx.Field("user-info", []string{id, in.Email}),
	)
	return l.svcCtx.IdentityResponse.SuccessLoginByEmailResponse(resp, id)
}
