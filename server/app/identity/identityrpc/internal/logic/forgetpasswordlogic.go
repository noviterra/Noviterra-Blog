package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type ForgetPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewForgetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ForgetPasswordLogic {
	return &ForgetPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 忘记密码请求
func (l *ForgetPasswordLogic) ForgetPassword(in *identityrpc.ForgetPasswordRequest) (*identityrpc.Response, error) {
	resp := new(identityrpc.Response)

	// 校验数据
	// 用户ID校验
	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.IdentityResponse.FailResponse(resp, "用户信息校验失败！",
			errcode.InvalidParam, errcode.GetAuthInfoFail)
	}

	// 需要保证操作用户与被操作用户是同一个
	if id != in.ID {
		l.Errorw("请求发起者ID与被操作ID不同",
			logx.Field("user-id||operator-id", []string{id, in.ID}),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "无法操作他人账号！",
			errcode.InvalidParam, errcode.IdentityOperationOutOfBounds)
	}

	// 密码校验
	_, err := validate.NewIdentityValidate().ValidatePasswordFormat(in.NewPassword)
	if err != nil {
		l.Errorw("校验密码格式失败",
			logx.Field("user-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "密码格式有误，需要同时出现大小写字母、特殊字符、数字！",
			errcode.InvalidParam, errcode.PasswordInvalidFormat)
	}
	if in.NewPassword != in.VerifPassword {
		l.Errorw("两次输入的密码不一致",
			logx.Field("user-info", id),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "两次密码输入不一致，请确认后重新输入！",
			errcode.InvalidParam, errcode.PasswordNotMatch)
	}

	// 验证码获取与校验
	realVerification, err := l.svcCtx.NoticeCache.GetVerificationCode(l.ctx, in.Email, "forget_password")
	if err != nil {
		l.Errorw("缓存操作失败：查询验证码失败",
			logx.Field("user-info", []string{id, in.Email}),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "缓存操作异常！",
			errcode.InvalidParam, errcode.GetAuthVerificationCodeFail)
	}
	if realVerification == "" {
		l.Errorw("读取到的验证码为空",
			logx.Field("user-info", []string{id, in.Email}),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "验证码已失效！",
			errcode.InvalidParam, errcode.VerificationCodeExpired)
	}

	if in.VerificationCode != realVerification {
		l.Errorw("输入验证码与缓存验证码不同",
			logx.Field("user-info", []string{id, in.Email}),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "验证码错误！",
			errcode.InvalidParam, errcode.VerificationCodeInvalid)
	}

	// 最后再进行仓库操作
	// 根据用户ID得到对应的邮箱  邮箱与ID强绑定并且唯一
	email, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, in.ID)
	if err != nil {
		l.Errorw("数据库操作失败：根据用户ID查询用户邮箱失败",
			logx.Field("user-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetAuthInfoFail)
	}
	if email == "" {
		l.Errorw("根据用户ID查询到的用户邮箱为空",
			logx.Field("user-info", id),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "输入的账号不存在！ ",
			errcode.InvalidParam, errcode.AccountNotFound)
	}

	if email != in.Email {
		l.Errorw("传参邮箱与用户绑定邮箱不同",
			logx.Field("user-info", []string{id, email}),
			logx.Field("param-email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "邮箱非该账号的绑定邮箱，请检查自己的账号与邮箱信息！",
			errcode.InternalError, errcode.EmailMismatch)
	}

	hashPwd, err := l.svcCtx.Crypt.HashPassword(in.NewPassword)
	if err != nil {
		l.Errorw("密码加密失败",
			logx.Field("user-info", []string{id, email}),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "密码加密失败！",
			errcode.InternalError, errcode.PasswordHashFail)
	}

	// 更新账号信息
	err = l.svcCtx.IdentityRepository.UpdateUsersAccount(l.ctx, model.UserAccount{
		ID:       in.ID,
		Email:    in.Email,
		Password: hashPwd,
	})
	if err != nil {
		l.Errorw("数据库操作失败：用户密码更新失败",
			logx.Field("user-info", []string{id, email}),
			logx.Field("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.UpdatePasswordFail)
	}

	// 操作完成后删除缓存
	err = l.svcCtx.NoticeCache.DeleteVerificationCode(l.ctx, in.Email, "forget_password")
	if err != nil { // 缓存清除失败不给用户返回
		l.Errorw("缓存操作失败：删除验证码失败",
			logx.Field("user-info", []string{id, email}),
			logx.Field("error", err),
		)
	}

	l.Infow("用户通过邮箱验证重置密码成功",
		logx.Field("user-info", []string{id, email}),
	)
	return l.svcCtx.IdentityResponse.SuccessResponse(resp, "密码重置成功！")
}
