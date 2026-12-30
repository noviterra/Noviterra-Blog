package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"

	"go.uber.org/zap"
)

type ChangeSelfPasswordByEmailLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangeSelfPasswordByEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeSelfPasswordByEmailLogic {
	return &ChangeSelfPasswordByEmailLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeSelfPasswordByEmailLogic) ChangeSelfPasswordByEmail(in *userrpc.ChangePasswordByEmailRequest) (*userrpc.Response, error) {
	resp := new(userrpc.Response)
	// 用户信息校验
	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("从上下文中获取用户信息失败")
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 参数校验
	i := validate.InputChangePwdByEmail{
		ID:               in.ID,
		Email:            in.Email,
		VerificationCode: in.VerificationCode,
		NewPassword:      in.NewPassword,
	}
	userValidate := validate.NewUserValidate(validate.NewIdentityValidate())
	param, err := userValidate.ValidateChangePwdByEmail(i)
	if err != nil {
		l.Error("校验InputChangePwdByEmail参数失败",
			zap.Any("user-info", []string{id}),
			zap.Any("validate", i), zap.Any("error", err))
		return l.svcCtx.UserResponse.FailResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	if id != param.ID { // 账号非本人操作
		l.Error("请求发起者ID与被操作ID不同",
			zap.Any("user-id||operator-id", []string{id, param.ID}))
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	// 根据用户ID得到邮箱
	userEmail, err := l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, id)
	if err != nil {
		l.Error("数据库操作：根据用户ID查询用户邮箱操作失败",
			zap.Any("user-info", []string{id}),
			zap.Any("error", err))
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if userEmail != param.Email {
		l.Error("传参的邮箱与用户绑定的邮箱不同",
			zap.Any("user-info", []string{id, userEmail}),
			zap.Any("param-email", param.Email))
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.UserEmailMismatch)
	}

	// 验证码的获取与校验
	realVerificationCode, err := l.svcCtx.NoticeCache.GetVerificationCode(l.ctx, userEmail,
		"change_password")
	if err != nil {
		l.Error("缓存操作失败：查询验证码操作失败",
			zap.Any("user-info", []string{id, userEmail}),
			zap.Any("email-type", "change password"), zap.Any("error", err))
		return l.svcCtx.UserResponse.FailResponse(resp, "验证码获取失败！",
			errcode.InternalError, errcode.GetVerificationCodeFail)
	}
	if realVerificationCode == "" {
		l.Error("读取到的验证码为空",
			zap.Any("user-info", []string{id, userEmail}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "验证码不存在，请检查邮箱是否正确！",
			errcode.InvalidParam, errcode.VerificationCodeNotFound)
	}
	if realVerificationCode != param.VerificationCode {
		l.Error("输入验证码与邮件发送验证码不同",
			zap.Any("user-info", []string{id, userEmail}),
			zap.Any("input-verification", param.VerificationCode),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "验证码输入有误！",
			errcode.InvalidParam, errcode.ValidateVerificationCodeFail)
	}

	// 密码加密
	hashPwd, err := l.svcCtx.Crypt.HashPassword(in.NewPassword)
	if err != nil {
		l.Error("密码加密失败",
			zap.Any("user-info", []string{id, userEmail}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.HashPasswordFail)
	}

	// 更新数据库
	err = l.svcCtx.IdentityRepository.UpdateUsersAccount(l.ctx, model.UserAccount{
		ID:       in.ID,
		Password: hashPwd,
	})
	if err != nil {
		l.Error("数据库操作失败：用户密码更新失败",
			zap.Any("user-info", []string{id, userEmail}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.UserUpdatePasswordFail)
	}

	l.Info("用户通过邮箱辅助账号密码修改成功",
		zap.Any("user-info", []string{id, userEmail}),
	)
	return l.svcCtx.UserResponse.SuccessResponse(resp, "密码修改成功！")
}
