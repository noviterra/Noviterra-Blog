package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"

	"go.uber.org/zap"
)

type GetPublicUserInfoLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPublicUserInfoLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPublicUserInfoLogic {
	return &GetPublicUserInfoLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetPublicUserInfo 返回社区可见的用户资料。
func (l *GetPublicUserInfoLogic) GetPublicUserInfo(
	in *userrpc.GetUserInfoRequest,
) (*userrpc.UserInfoResponse, error) {
	resp := new(userrpc.UserInfoResponse)
	userID, err := validate.NewIdentityValidate().ValidateUserID(in.GetID())
	if err != nil {
		l.Debug("获取公开用户资料：用户 ID 无效",
			zap.Any("user-id", in.GetID()),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
			resp,
			"用户 ID 无效",
			errcode.InvalidParam,
			errcode.ValidateUserInfoFail,
		)
	}

	user, err := l.svcCtx.UserCache.HGetUserInfo(l.ctx, userID)
	if err != nil {
		l.Error("获取公开用户资料：读取缓存失败",
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
			resp,
			"用户资料暂时不可用",
			errcode.InternalError,
			errcode.GetUserCacheFail,
		)
	}
	if user == nil {
		user, err = l.svcCtx.UserRepository.GetUserInfoByID(userID)
		if err != nil {
			l.Error("获取公开用户资料：查询数据库失败",
				zap.Any("user-id", userID),
				zap.Any("error", err),
			)
			return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
				resp,
				"用户资料暂时不可用",
				errcode.InternalError,
				errcode.GetUserInfoFail,
			)
		}
		if user == nil {
			l.Debug("获取公开用户资料：用户不存在",
				zap.Any("user-id", userID),
			)
			return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
				resp,
				"用户不存在",
				errcode.NotFound,
				errcode.UserNotFound,
			)
		}
		if err := l.svcCtx.UserCache.HSetUserInfo(l.ctx, user); err != nil {
			l.Error("获取公开用户资料：写入缓存失败",
				zap.Any("user-id", userID),
				zap.Any("error", err),
			)
		}
	}

	// 公开资料只读作者本人的省市缓存，不对访问者进行定位。
	if store := l.svcCtx.LocationCache; store != nil {
		location, err := loadProfileExtra(l.ctx, locationTimeout, func(ctx context.Context) (cache.IPLocation, error) {
			return store.GetUserLocation(ctx, userID)
		})
		if err != nil {
			l.Error("读取省市失败", zap.Error(err))
		} else {
			resp.Province, resp.City = location.Province, location.City
		}
	}
	return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp, "用户资料加载完成", user)
}
