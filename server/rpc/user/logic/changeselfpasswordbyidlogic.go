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

type ChangeSelfPasswordByIDLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangeSelfPasswordByIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeSelfPasswordByIDLogic {
	return &ChangeSelfPasswordByIDLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeSelfPasswordByIDLogic) ChangeSelfPasswordByID(in *userrpc.ChangePasswordRequest) (*userrpc.Response, error) {
	resp := new(userrpc.Response)
	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("上下文获取用户ID失败")
		return l.svcCtx.UserResponse.FailResponse(resp, "用户信息校验失败！",
			errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 参数校验
	i := validate.InputChangePwdByID{
		ID:          in.ID,
		NewPassword: in.NewPassword,
		OldPassword: in.OldPassword,
	}
	userValidate := validate.NewUserValidate(validate.NewIdentityValidate())
	param, err := userValidate.ValidateChangePwdByID(i)
	if err != nil {
		l.Error("请求参数校验未通过！",
			zap.Any("user-info", []string{id}),
			zap.Any("validate", i),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	if param.ID != id {
		l.Error("上下文存储的用户ID与传参的用户ID不同")
		return l.svcCtx.UserResponse.FailResponse(resp, "用户信息校验失败！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	// 根据用户ID返回Password 为空则表示账号不存在
	hashPwd, err := l.svcCtx.UserRepository.GetUserPassword(in.ID)
	if err != nil {
		l.Error("数据库操作失败：根据用户ID查询用户密码失败",
			zap.Any("user-info", []string{in.ID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if hashPwd == "" {
		l.Error("根据用户ID查询到的用户密码为空，用户账号不存在",
			zap.Any("user-info", []string{in.ID}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "用户ID不存在！",
			errcode.NotFound, errcode.UserNotFound)
	}

	// 校验密码输入是否正确
	samePwd, err := l.svcCtx.Crypt.CheckPasswords(param.OldPassword, hashPwd)
	if err != nil {
		l.Error("密码校验失败：原始密码校验操作失败",
			zap.Any("user-info", []string{in.ID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.CheckPasswordFail)
	}
	if !samePwd {
		l.Error("原始密码输入错误",
			zap.Any("user-info", []string{in.ID}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "原始密码输入错误！",
			errcode.InvalidParam, errcode.UserPasswordIncorrect)
	}

	// 密码加密
	hashPwd1, err := l.svcCtx.Crypt.HashPassword(param.NewPassword)
	if err != nil {
		l.Error("密码加密失败",
			zap.Any("user-info", []string{in.ID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.HashPasswordFail)
	}

	err = l.svcCtx.IdentityRepository.UpdateUsersAccount(l.ctx, model.UserAccount{
		ID:       param.ID,
		Password: hashPwd1,
	})
	if err != nil {
		l.Error("数据库操作失败：用户密码更新失败",
			zap.Any("user-info", []string{in.ID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.UserUpdatePasswordFail)
	}

	l.Info("用户通过ID校验修改账号密码成功",
		zap.Any("user-info", []string{in.ID}),
	)
	return l.svcCtx.UserResponse.SuccessResponse(resp, "密码修改成功！")
}
