package logic

import (
	"context"

	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSelfInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSelfInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSelfInfoLogic {
	return &GetSelfInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 用户个人操作
func (l *GetSelfInfoLogic) GetSelfInfo(in *userrpc.GetUserInfoRequest) (*userrpc.UserInfoResponse, error) {
	resp := new(userrpc.UserInfoResponse)

	// 只有登录后才可以查看其他人或个人信息
	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "登陆后解锁完整功能！",
			errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 参数校验
	userID, err := validate.NewIdentityValidate().ValidateUserID(in.ID)
	if err != nil {
		l.Errorw("校验用户ID参数失败",
			logx.Field("validate", in.ID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "信息校验失败 ",
			errcode.InvalidParam, errcode.ValidateUserInfoFail)
	}

	// 查看缓存中是否有用户数据
	cacheUser, err := l.svcCtx.UserCache.HGetUserInfo(l.ctx, userID)
	if err != nil {
		l.Errorw("缓存操作失败：查询用户缓存信息失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserCacheFail)
	}
	// 缓存命中
	if cacheUser != nil {
		l.Infow("缓存命中，获取用户信息成功",
			logx.Field("user-info", []string{userID}),
		)
		return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp,
			"用户信息加载完成！", cacheUser)
	}

	// 缓存未命中 查库
	userInfo, err := l.svcCtx.UserRepository.GetUserInfoByID(userID)
	if err != nil {
		l.Errorw("数据库操作失败：根据用户ID查询用户信息失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if userInfo == nil {
		l.Errorw("根据用户ID查询到的用户信息为空，用户账号不存在",
			logx.Field("user-info", []string{userID}),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "无账号相关信息，请联系管理员！",
			errcode.NotFound, errcode.UserNotFound)
	}

	// 将用户信息写入缓存中
	err = l.svcCtx.UserCache.HSetUserInfo(l.ctx, userInfo)
	if err != nil {
		l.Errorw("缓存操作失败：用户信息写入缓存失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
	}

	l.Infow("检索到用户信息",
		logx.Field("user-info", []string{userID}),
	)
	return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp, "用户信息加载完成！", userInfo)
}
