package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getUsersInfoIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	getUsersInfoUserRepository interface {
		GetAllUsersInfo(size, page int) ([]model.UserInfo, int64, error)
	}
	getUsersInfoUserResponse interface {
		SuccessGetMoreUsersInfoResponse(resp *userrpc.GetMoreUsersInfoResponse,
			msg string, usersInfo []model.UserInfo, total int64) (*userrpc.GetMoreUsersInfoResponse, error)
		FailGetMoreUsersInfoResponse(resp *userrpc.GetMoreUsersInfoResponse,
			msg string, status int32, code int64) (*userrpc.GetMoreUsersInfoResponse, error)
		FailGetMoreUsersInfoResponseWithErr(resp *userrpc.GetMoreUsersInfoResponse,
			err error) (*userrpc.GetMoreUsersInfoResponse, error)
	}
	getUsersInfoArticleValidate interface {
		ValidatePage(page, pageSize int32) (int, int, error)
	}
	getUsersInfoCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
)

type GetMoreUsersInfoLogic struct {
	ctx            context.Context
	userRepository getUsersInfoUserRepository
	userResponse   getUsersInfoUserResponse
	logx.Logger
	articleValidate    getUsersInfoArticleValidate
	ctxdata            getUsersInfoCtxData
	identityRepository getUsersInfoIdentityRepository
}

func NewGetMoreUsersInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMoreUsersInfoLogic {
	return &GetMoreUsersInfoLogic{
		ctx:                ctx,
		userRepository:     svcCtx.UserRepository,
		userResponse:       svcCtx.UserResponse,
		Logger:             logx.WithContext(ctx),
		articleValidate:    svcCtx.ArticleValidate,
		ctxdata:            svcCtx.Ctxdata,
		identityRepository: svcCtx.IdentityRepository,
	}
}

func (l *GetMoreUsersInfoLogic) GetMoreUsersInfo(in *userrpc.GetMoreUsersInfoRequest) (*userrpc.GetMoreUsersInfoResponse, error) {
	resp := new(userrpc.GetMoreUsersInfoResponse)

	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "身份校验失败！",
			errcode.InvalidParam, errcode.GetContextUserIDFail)
	}

	// 校验用户身份权限 >=2 被允许操作
	userRole, err := l.identityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("数据库操作失败：获取操作用户的身份权限失败",
			logx.Field("user-info", id),
			logx.Field("error", err),
		)
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if userRole < 2 {
		l.Errorw("用户权限不足，无法进行批量获取用户信息操作",
			logx.Field("user-info", id),
			logx.Field("user-role", userRole),
		)
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "权限不足！",
			errcode.Forbidden, errcode.UserRoleInsufficient)
	}

	// 参数校验
	page, pageSize, err := l.articleValidate.ValidatePage(in.Page, in.Size)
	if err != nil {
		l.Errorw("请求参数校验未通过！",
			logx.Field("user-info", []string{id}),
			logx.Field("size", in.Size),
			logx.Field("page", in.Page),
			logx.Field("error", err),
		)
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	// 分页获取用户数据
	userList, total, err := l.userRepository.GetAllUsersInfo(pageSize, page)
	if err != nil {
		l.Errorw("数据库操作失败：分页获取用户信息失败",
			logx.Field("size", pageSize),
			logx.Field("page", page),
			logx.Field("error", err),
		)
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserListFail)
	}
	if len(userList) == 0 {
		l.Errorw("分页获取的用户信息为空",
			logx.Field("size", pageSize),
			logx.Field("page", page),
		)
		return l.userResponse.FailGetMoreUsersInfoResponse(resp, "用户信息为空，换一页试试！",
			errcode.NotFound, errcode.UserInfoEmpty)
	}

	l.Infow("分页获取用户信息成功",
		logx.Field("size", pageSize),
		logx.Field("page", page),
		logx.Field("user-count", len(userList)),
	)
	return l.userResponse.SuccessGetMoreUsersInfoResponse(resp, "获取用户信息成功！", userList, total)
}
