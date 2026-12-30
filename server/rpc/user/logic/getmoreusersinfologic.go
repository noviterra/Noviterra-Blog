package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"

	"go.uber.org/zap"
)

type GetMoreUsersInfoLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMoreUsersInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMoreUsersInfoLogic {
	return &GetMoreUsersInfoLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMoreUsersInfoLogic) GetMoreUsersInfo(in *userrpc.GetMoreUsersInfoRequest) (*userrpc.GetMoreUsersInfoResponse, error) {
	resp := new(userrpc.GetMoreUsersInfoResponse)

	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "身份校验失败！",
			errcode.InvalidParam, errcode.GetContextUserIDFail)
	}

	// 校验用户身份权限 >=2 被允许操作
	userRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Error("数据库操作失败：获取操作用户的身份权限失败",
			zap.Any("user-info", id),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if userRole < 2 {
		l.Error("用户权限不足，无法进行批量获取用户信息操作",
			zap.Any("user-info", id),
			zap.Any("user-role", userRole),
		)
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "权限不足！",
			errcode.Forbidden, errcode.UserRoleInsufficient)
	}

	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	page, pageSize, err := articleValidate.ValidatePage(in.Page, in.Size)
	if err != nil {
		l.Error("请求参数校验未通过！",
			zap.Any("user-info", []string{id}),
			zap.Any("size", in.Size),
			zap.Any("page", in.Page),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	// 分页获取用户数据
	userList, total, err := l.svcCtx.UserRepository.GetAllUsersInfo(pageSize, page)
	if err != nil {
		l.Error("数据库操作失败：分页获取用户信息失败",
			zap.Any("size", pageSize),
			zap.Any("page", page),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserListFail)
	}
	if len(userList) == 0 {
		l.Error("分页获取的用户信息为空",
			zap.Any("size", pageSize),
			zap.Any("page", page),
		)
		return l.svcCtx.UserResponse.FailGetMoreUsersInfoResponse(resp, "用户信息为空，换一页试试！",
			errcode.NotFound, errcode.UserInfoEmpty)
	}

	l.Info("分页获取用户信息成功",
		zap.Any("size", pageSize),
		zap.Any("page", page),
		zap.Any("user-count", len(userList)),
	)
	return l.svcCtx.UserResponse.SuccessGetMoreUsersInfoResponse(resp, "获取用户信息成功！", userList, total)
}
