package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"

	"go.uber.org/zap"
)

type UnBlackUserLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUnBlackUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnBlackUserLogic {
	return &UnBlackUserLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UnBlackUserLogic) UnBlackUser(in *userrpc.UnBlackUserRequest) (*userrpc.Response, error) {
	resp := new(userrpc.Response)

	operatorID := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if operatorID == "" {
		l.Error("上下文获取操作用户ID失败")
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
		l.Error("校验InputBlack参数失败",
			zap.Any("validate", i),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}
	if param.OperatorID != operatorID {
		l.Error("上下文读取到的操作者ID与实际传参操作者ID不同",
			zap.Any("param-operatorID||ctxdata-operatorID", []string{
				param.OperatorID, operatorID,
			}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	operatorRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, param.OperatorID)
	if err != nil {
		l.Error("数据库操作失败：根据操作者ID查询用户身份权限等级失败",
			zap.Any("operator-info", in.Operator),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if operatorRole < 2 {
		l.Error("操作者权限不足",
			zap.Any("operator-info", in.Operator),
			zap.Any("operator-role", operatorRole),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "操作者权限不足！",
			errcode.Forbidden, errcode.UserRoleInsufficient)
	}

	// 不能对自己操作
	if param.ID == operatorID {
		l.Error("操作者预对自己账号进行操作",
			zap.Any("operator-info", operatorID),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "不能对自己账号操作！",
			errcode.Forbidden, errcode.UserSelfOperationForbidden)
	}

	idExist, err := l.svcCtx.IdentityRepository.CheckIDExists(l.ctx, in.ID)
	if err != nil {
		l.Error("数据库操作失败：查询预被解封用户账号ID失败",
			zap.Any("unblack-user-id", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if !idExist {
		l.Error("要被解封的用户账号不存在",
			zap.Any("unblack-user-id", in.ID),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "要解封的用户ID不存在！",
			errcode.InternalError, errcode.UserNotFound)
	}

	// 修改数据库字段
	err = l.svcCtx.IdentityRepository.UpdateUsersStatus(l.ctx, map[string]int{
		param.ID: 0,
	})
	if err != nil {
		l.Error("数据库操作失败：解封用户账号失败",
			zap.Any("unblack-user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "用户账号解封失败！",
			errcode.InternalError, errcode.UnBlackUserFail)
	}

	l.Info("解封用户成功",
		zap.Any("operator-info", in.Operator),
		zap.Any("operator-role", operatorRole),
		zap.Any("unblack-user-info", in.ID),
	)
	return l.svcCtx.UserResponse.SuccessResponse(resp, "用户账号解封完成！")
}
