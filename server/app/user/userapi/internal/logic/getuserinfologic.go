// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"strings"
	"time"

	"Noviterra/server/app/thirdparty/thirdpartyrpc/thirdpartyservice"
	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func apiSelfLinks(links []*userrpc.SelfLink) []types.SelfLink {
	result := make([]types.SelfLink, 0, len(links))
	for _, item := range links {
		result = append(result, types.SelfLink{LinkName: item.GetLinkName(), Link: item.GetLink()})
	}
	return result
}

type GetUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserInfoLogic) GetUserInfo(ip string) (resp *types.UserInfoResponse, err error) {
	resp = new(types.UserInfoResponse)

	userID := strings.TrimSpace(l.svcCtx.CtxData.GetUserIDFromContext(l.ctx))
	if userID == "" {
		l.Errorw("获取个人信息：身份校验失败")
		return l.failUserInfoResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 注入服务凭证
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	rep, err := l.svcCtx.UserModel.GetSelfInfo(ctx, &userrpc.GetUserInfoRequest{
		ID: userID,
	})
	if err != nil {
		l.Errorw("获取个人信息：RPC 调用失败",
			logx.Field("rpc", "GetSelfInfo"),
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.failUserInfoResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil || (rep.GetResp().GetCode() == errcode.Success && rep.GetData().GetID() != userID) {
		l.Errorw("获取个人信息：RPC 返回用户信息异常", logx.Field("user-id", userID))
		return l.failUserInfoResponse(resp, "用户资料暂时不可用", errcode.BadGateway, errcode.GetUserInfoFail)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("获取个人信息：RPC 返回业务失败",
			logx.Field("rpc", "GetSelfInfo"),
			logx.Field("user-id", userID),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failUserInfoResponse(resp, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
	}

	l.loadWeather(ctx, userID, ip, &resp.Info)
	l.Infow("获取个人信息成功",
		logx.Field("user-id", userID),
	)
	return l.SuccessUserInfoResponse(resp, rep)
}

// 天气是个人资料的附加信息，第三方服务异常时仍返回用户资料。
func (l *GetUserInfoLogic) loadWeather(ctx context.Context, userID, ip string, info *types.UserInfo) {
	start := time.Now()
	client := l.svcCtx.ThirdpartyModel
	if client == nil {
		l.Errorw("获取个人信息：天气服务未初始化", logx.Field("user-id", userID))
		return
	}
	weather, err := loadProfileExtra(ctx, weatherTimeout, func(ctx context.Context) (*thirdpartyservice.GetWeatherInfoResponse, error) {
		return client.GetWeatherInfo(ctx, &thirdpartyservice.GetWeatherInfoRequest{Ip: ip})
	})
	if err != nil {
		code := status.Code(err)
		if err == context.DeadlineExceeded || err == context.Canceled {
			code = status.FromContextError(err).Code()
		}
		l.Errorw("获取个人信息：定位或天气 RPC 调用失败", logx.Field("rpc", "GetWeatherInfo"),
			logx.Field("user-id", userID), logx.Field("grpc-code", code.String()), logging.Duration(start))
		return
	}
	info.Province, info.City = weather.GetProvince(), weather.GetCity()
	if weather.GetResp().GetStatus() != errcode.RequestSuccess ||
		weather.GetResp().GetCode() != errcode.Success || len(weather.GetWeathers()) == 0 {
		l.Errorw("获取个人信息：定位或天气暂不可用", logx.Field("user-id", userID),
			logx.Field("has-location", info.Province != "" || info.City != ""), logging.Duration(start),
			logx.Field("status", weather.GetResp().GetStatus()), logx.Field("code", weather.GetResp().GetCode()))
		return
	}
	for _, day := range weather.GetWeathers() {
		info.Weathers = append(info.Weathers, types.WeatherInfo{
			Date:         day.GetDate(),
			Week:         day.GetWeek(),
			Dayweather:   day.GetDayweather(),
			Daytemp:      day.GetDaytemp(),
			Daywind:      day.GetDaywind(),
			Daypower:     day.GetDaypower(),
			Nightweather: day.GetNightweather(),
			Nighttemp:    day.GetNighttemp(),
			Nightwind:    day.GetNightwind(),
			Nightpower:   day.GetNightpower(),
		})
	}
}

func (l *GetUserInfoLogic) failUserInfoResponse(resp *types.UserInfoResponse, msg string, status, code int) (*types.UserInfoResponse, error) {
	if resp == nil {
		resp = new(types.UserInfoResponse)
	}

	resp.Info = types.UserInfo{}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *GetUserInfoLogic) failUserInfoResponseWithErr(resp *types.UserInfoResponse, err error, status, code int) (*types.UserInfoResponse, error) {
	if resp == nil {
		resp = new(types.UserInfoResponse)
	}

	resp.Info = types.UserInfo{}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务失败：" + err.Error(),
	}

	return resp, nil
}

func (l *GetUserInfoLogic) SuccessUserInfoResponse(resp *types.UserInfoResponse, rep *userrpc.UserInfoResponse) (*types.UserInfoResponse, error) {
	if resp == nil {
		resp = new(types.UserInfoResponse)
	}

	resp.Info.ID = rep.Data.ID
	resp.Info.Age = int(rep.Data.Age)
	resp.Info.Email = rep.Data.Email
	resp.Info.Avatar = rep.Data.Avatar
	resp.Info.Gender = int(rep.Data.Gender)
	resp.Info.SelfIntroduction = rep.Data.SelfIntroduction
	resp.Info.SelfLink = apiSelfLinks(rep.Data.SelfLink)
	resp.Info.Role = int(rep.Data.Role)
	resp.Info.Username = rep.Data.UserName

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "个人信息加载完成！",
	}

	return resp, nil
}
