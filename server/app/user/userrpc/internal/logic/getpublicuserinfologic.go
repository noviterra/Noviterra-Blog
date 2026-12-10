package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getPublicUserInfoUserCache interface {
		HGetUserInfo(ctx context.Context, id string) (*model.UserInfo, error)
		HSetUserInfo(ctx context.Context, userInfo *model.UserInfo) error
	}
	getPublicUserInfoUserRepository interface {
		GetUserInfoByID(id string) (*model.UserInfo, error)
	}
	getPublicUserInfoUserResponse interface {
		SuccessGetSelfInfoResponse(
			resp *userrpc.UserInfoResponse,
			msg string,
			data *model.UserInfo,
		) (*userrpc.UserInfoResponse, error)
		FailGetSelfInfoResponse(
			resp *userrpc.UserInfoResponse,
			msg string,
			status int32,
			code int64,
		) (*userrpc.UserInfoResponse, error)
	}
	getPublicUserInfoIdentityValidate interface {
		ValidateUserID(id string) (string, error)
	}
)

type GetPublicUserInfoLogic struct {
	ctx              context.Context
	userCache        getPublicUserInfoUserCache
	userRepository   getPublicUserInfoUserRepository
	userResponse     getPublicUserInfoUserResponse
	identityValidate getPublicUserInfoIdentityValidate
	logx.Logger
}

func NewGetPublicUserInfoLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPublicUserInfoLogic {
	return &GetPublicUserInfoLogic{
		ctx:              ctx,
		userCache:        svcCtx.UserCache,
		userRepository:   svcCtx.UserRepository,
		userResponse:     svcCtx.UserResponse,
		identityValidate: svcCtx.IdentityValidate,
		Logger:           logx.WithContext(ctx),
	}
}

// GetPublicUserInfo 返回社区可见的用户资料。
func (l *GetPublicUserInfoLogic) GetPublicUserInfo(
	in *userrpc.GetUserInfoRequest,
) (*userrpc.UserInfoResponse, error) {
	resp := new(userrpc.UserInfoResponse)
	userID, err := l.identityValidate.ValidateUserID(in.GetID())
	if err != nil {
		l.Debugw("获取公开用户资料：用户 ID 无效",
			logx.Field("user-id", in.GetID()),
		)
		return l.userResponse.FailGetSelfInfoResponse(
			resp,
			"用户 ID 无效",
			errcode.InvalidParam,
			errcode.ValidateUserInfoFail,
		)
	}

	user, err := l.userCache.HGetUserInfo(l.ctx, userID)
	if err != nil {
		l.Errorw("获取公开用户资料：读取缓存失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.userResponse.FailGetSelfInfoResponse(
			resp,
			"用户资料暂时不可用",
			errcode.InternalError,
			errcode.GetUserCacheFail,
		)
	}
	if user == nil {
		user, err = l.userRepository.GetUserInfoByID(userID)
		if err != nil {
			l.Errorw("获取公开用户资料：查询数据库失败",
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			return l.userResponse.FailGetSelfInfoResponse(
				resp,
				"用户资料暂时不可用",
				errcode.InternalError,
				errcode.GetUserInfoFail,
			)
		}
		if user == nil {
			l.Debugw("获取公开用户资料：用户不存在",
				logx.Field("user-id", userID),
			)
			return l.userResponse.FailGetSelfInfoResponse(
				resp,
				"用户不存在",
				errcode.NotFound,
				errcode.UserNotFound,
			)
		}
		if err := l.userCache.HSetUserInfo(l.ctx, user); err != nil {
			l.Errorw("获取公开用户资料：写入缓存失败",
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
		}
	}

	return l.userResponse.SuccessGetSelfInfoResponse(resp, "用户资料加载完成", user)
}
