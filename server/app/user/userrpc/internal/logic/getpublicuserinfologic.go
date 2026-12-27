package logic

import (
	"context"

	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPublicUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPublicUserInfoLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPublicUserInfoLogic {
	return &GetPublicUserInfoLogic{
		Logger: logx.WithContext(ctx),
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
		l.Debugw("获取公开用户资料：用户 ID 无效",
			logx.Field("user-id", in.GetID()),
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
		l.Errorw("获取公开用户资料：读取缓存失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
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
			l.Errorw("获取公开用户资料：查询数据库失败",
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
			return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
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
			return l.svcCtx.UserResponse.FailGetSelfInfoResponse(
				resp,
				"用户不存在",
				errcode.NotFound,
				errcode.UserNotFound,
			)
		}
		if err := l.svcCtx.UserCache.HSetUserInfo(l.ctx, user); err != nil {
			l.Errorw("获取公开用户资料：写入缓存失败",
				logx.Field("user-id", userID),
				logx.Field("error", err),
			)
		}
	}

	return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp, "用户资料加载完成", user)
}
