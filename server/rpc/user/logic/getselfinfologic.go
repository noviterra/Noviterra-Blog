package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/thirdparty/types/thirdparty"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"

	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

type GetSelfInfoLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSelfInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSelfInfoLogic {
	return &GetSelfInfoLogic{
		Logger: zap.L(),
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
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "登陆后解锁完整功能！",
			errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 参数校验
	userID, err := validate.NewIdentityValidate().ValidateUserID(in.ID)
	if err != nil {
		l.Error("校验用户ID参数失败",
			zap.Any("validate", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "信息校验失败 ",
			errcode.InvalidParam, errcode.ValidateUserInfoFail)
	}

	// 天气服务失败时仍返回用户资料。
	if userID == id {
		defer l.loadWeather(resp, id, in.GetClientIp())
	}

	// 查看缓存中是否有用户数据
	cacheUser, err := l.svcCtx.UserCache.HGetUserInfo(l.ctx, userID)
	if err != nil {
		l.Error("缓存操作失败：查询用户缓存信息失败",
			zap.Any("user-info", []string{userID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserCacheFail)
	}
	// 缓存命中
	if cacheUser != nil {
		l.Info("缓存命中，获取用户信息成功",
			zap.Any("user-info", []string{userID}),
		)
		return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp,
			"用户信息加载完成！", cacheUser)
	}

	// 缓存未命中 查库
	userInfo, err := l.svcCtx.UserRepository.GetUserInfoByID(userID)
	if err != nil {
		l.Error("数据库操作失败：根据用户ID查询用户信息失败",
			zap.Any("user-info", []string{userID}),
			zap.Any("error", err),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if userInfo == nil {
		l.Error("根据用户ID查询到的用户信息为空，用户账号不存在",
			zap.Any("user-info", []string{userID}),
		)
		return l.svcCtx.UserResponse.FailGetSelfInfoResponse(resp, "无账号相关信息，请联系管理员！",
			errcode.NotFound, errcode.UserNotFound)
	}

	// 将用户信息写入缓存中
	err = l.svcCtx.UserCache.HSetUserInfo(l.ctx, userInfo)
	if err != nil {
		l.Error("缓存操作失败：用户信息写入缓存失败",
			zap.Any("user-info", []string{userID}),
			zap.Any("error", err),
		)
	}

	l.Info("检索到用户信息",
		zap.Any("user-info", []string{userID}),
	)
	return l.svcCtx.UserResponse.SuccessGetSelfInfoResponse(resp, "用户信息加载完成！", userInfo)
}

// 仅在成功查询本人资料后，使用登录者身份请求天气服务。
func (l *GetSelfInfoLogic) loadWeather(resp *userrpc.UserInfoResponse, id, ip string) {
	if resp.GetData().GetID() != id || resp.GetResp().GetCode() != errcode.Success || l.svcCtx.ThirdpartyModel == nil {
		return
	}
	ctx := metadata.AppendToOutgoingContext(l.ctx, "service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(), "user-id", id)
	weather, err := loadProfileExtra(ctx, weatherTimeout, func(ctx context.Context) (*thirdparty.GetWeatherInfoResponse, error) {
		return l.svcCtx.ThirdpartyModel.GetWeatherInfo(ctx, &thirdparty.GetWeatherInfoRequest{Ip: ip})
	})
	if err != nil {
		l.Error("天气服务暂不可用", zap.Error(err))
		return
	}
	resp.Province, resp.City = weather.GetProvince(), weather.GetCity()
	if weather.GetResp().GetStatus() == errcode.RequestSuccess && weather.GetResp().GetCode() == errcode.Success {
		resp.Weathers = weather.GetWeathers()
	}
}
