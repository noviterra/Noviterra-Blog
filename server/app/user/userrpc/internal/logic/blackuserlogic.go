package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type BlackUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBlackUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BlackUserLogic {
	return &BlackUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 管理员对用户操作
func (l *BlackUserLogic) BlackUser(in *userrpc.BlackUserRequest) (*userrpc.Response, error) {
	resp := new(userrpc.Response)
	// 上下文中获取用户ID
	operatorID := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if operatorID == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.UserResponse.FailResponse(resp, "身份校验失败！",
			errcode.InvalidParam, errcode.GetContextUserIDFail)
	}

	// 参数校验
	i := validate.InputBlackUser{
		ID:         in.ID,
		OperatorID: in.Operator,
	}
	userValidate := validate.NewUserValidate(validate.NewIdentityValidate())
	param, err := userValidate.ValidateBlackUser(i)
	if err != nil {
		l.Errorw("校验InputBlack参数失败",
			logx.Field("validate", i),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	if param.OperatorID != operatorID {
		l.Errorw("上下文读取到的操作者ID与实际传参操作者ID不同",
			logx.Field("param-operatorID||ctxdata-operatorID", []string{
				param.OperatorID, operatorID,
			}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	// 校验操作者ID与用户ID的有效性
	operatorRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operatorID)
	if err != nil {
		l.Errorw("数据库操作失败：根据操作者ID查询用户身份权限等级失败",
			logx.Field("operator-info", operatorID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if operatorRole < 2 {
		l.Errorw("操作者权限不足",
			logx.Field("operator-info", operatorID),
			logx.Field("operator-role", operatorRole),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "权限不足！",
			errcode.Forbidden, errcode.UserRoleInsufficient)
	}

	// 不能对自己操作
	if param.ID == operatorID {
		l.Errorw("操作者预对自己账号进行操作",
			logx.Field("operator-info", operatorID),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "不能对自己账号操作！",
			errcode.Forbidden, errcode.UserSelfOperationForbidden)
	}

	idExist, err := l.svcCtx.IdentityRepository.CheckIDExists(l.ctx, param.ID)
	if err != nil {
		l.Errorw("数据库操作失败：查询预被封禁用户账号ID失败",
			logx.Field("black-user-id", param.ID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if !idExist {
		l.Errorw("要被封禁的用户账号不存在",
			logx.Field("black-user-id", param.ID),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "要封禁的账号不存在！",
			errcode.InternalError, errcode.UserNotFound)
	}

	// 同等级不能封禁
	blackUserRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, param.ID)
	if err != nil {
		l.Errorw("数据库操作失败：根据预被封禁用户ID查询用户身份权限等级失败",
			logx.Field("black-user-info", param.ID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if blackUserRole >= operatorRole {
		l.Errorw("要封禁的用户权限与操作者权限相同",
			logx.Field("operator-info", operatorID),
			logx.Field("operator-role", operatorRole),
			logx.Field("black-user-info", param.ID),
			logx.Field("black-user-role", blackUserRole),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "对方权限与你相同或更高！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	// 修改数据库字段
	err = l.svcCtx.IdentityRepository.UpdateUsersAccount(l.ctx, model.UserAccount{
		ID:     in.ID,
		Status: 1,
	})
	if err != nil {
		l.Errorw("数据库操作失败：软删除被拉黑用户账号失败",
			logx.Field("black-user-info", param.ID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "用户账号封禁失败！",
			errcode.InternalError, errcode.BlackUserFail)
	}

	l.Infow("封禁用户成功",
		logx.Field("operator-info", operatorID),
		logx.Field("operator-role", operatorRole),
		logx.Field("black-user-info", param.ID),
		logx.Field("black-user-role", blackUserRole),
	)
	return l.svcCtx.UserResponse.SuccessResponse(resp, "账号封禁成功！")
}
