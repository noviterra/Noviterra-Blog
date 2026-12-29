package logic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"Noviterra/server/app/thirdparty/thirdpartyrpc/internal/svc"
	"Noviterra/server/app/thirdparty/thirdpartyrpc/types/thirdparty"
	"Noviterra/server/pkg/infra/gaodeweb"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/pkg/storage/cache"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWeatherInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWeatherInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWeatherInfoLogic {
	return &GetWeatherInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logging.Logger(ctx, "thirdpartyrpc", "GetWeatherInfo"),
	}
}

func (l *GetWeatherInfoLogic) GetWeatherInfo(in *thirdparty.GetWeatherInfoRequest) (*thirdparty.GetWeatherInfoResponse, error) {
	start := time.Now()
	response := l.svcCtx.ThirdpartyResponse
	userID := strings.TrimSpace(l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx))
	if userID == "" {
		l.Errorw("获取天气：身份校验失败")
		return response.FailGetWeatherInfoResponse("用户未登录！", errcode.Unauthorized, errcode.GetContextUserIDFail)
	}
	ip, err := l.svcCtx.ThirdpartyValidate.ValidateIP(in.GetIp())
	if err != nil {
		l.Debugw("获取天气：客户端 IP 不可用", logx.Field("user-id", userID))
		return response.FailGetWeatherInfoResponse(err.Error(), errcode.InvalidParam, errcode.InvalidRequest)
	}

	location, err := l.lookupLocation(ip)
	if err != nil {
		// 高德的网络错误可能携带完整 URL，日志和 RPC 响应均不输出原始请求。
		l.Errorw("获取天气：IP 定位失败", logx.Field("user-id", userID),
			logx.Field("error-type", fmt.Sprintf("%T", err)), logging.Duration(start))
		return response.FailGetWeatherInfoResponse("暂时无法定位所在城市", errcode.BadGateway, errcode.InterCallToolFail)
	}
	// 同一 IP 可对应多个账号，省市按登录用户分别保存。
	if err := l.svcCtx.ThirdpartyCache.SetUserLocation(l.ctx, userID, location); err != nil {
		l.Errorw("获取天气：保存用户省市失败", logx.Field("user-id", userID), logx.Field("error", err))
	}

	days, err := l.lookupForecast(location)
	if err != nil {
		l.Errorw("获取天气：查询预报失败", logx.Field("user-id", userID),
			logx.Field("error-type", fmt.Sprintf("%T", err)), logging.Duration(start))
		resp, _ := response.FailGetWeatherInfoResponse("天气预报暂时不可用", errcode.BadGateway, errcode.InterCallToolFail)
		resp.Province, resp.City = location.Province, location.City
		return resp, nil
	}
	l.Infow("获取天气成功", logx.Field("user-id", userID), logx.Field("days", len(days)), logging.Duration(start))
	return response.SuccessGetWeatherInfoResponse(location.Province, location.City, days)
}

func (l *GetWeatherInfoLogic) lookupLocation(ip string) (cache.IPLocation, error) {
	key := ip
	if key == "" {
		key = "current"
	}
	result, err := l.svcCtx.WeatherQueries.Do("ip:"+key, func() (any, error) {
		store := l.svcCtx.ThirdpartyCache
		location, err := store.GetIPInfo(l.ctx, key)
		if err != nil {
			l.Errorw("获取天气：读取 IP 缓存失败", logx.Field("error-type", fmt.Sprintf("%T", err)))
		} else if location.Province != "" || location.City != "" {
			l.Debugw("获取天气：命中 IP 缓存")
			return location, nil
		}
		info, err := l.svcCtx.Gaode.GetIPInfo(ip)
		if err != nil {
			return nil, err
		}
		if info == nil || (info.Province == "" && info.City == "") {
			return nil, errors.New("高德未返回有效的位置信息")
		}
		location = cache.IPLocation{Province: info.Province, City: info.City}
		if err := store.SetIPInfo(l.ctx, key, location.Province, location.City); err != nil {
			l.Errorw("获取天气：写入 IP 缓存失败", logx.Field("error-type", fmt.Sprintf("%T", err)))
		}
		return location, nil
	})
	if err != nil {
		return cache.IPLocation{}, err
	}
	return result.(cache.IPLocation), nil
}

func (l *GetWeatherInfoLogic) lookupForecast(location cache.IPLocation) ([]gaodeweb.WeatherForecast, error) {
	province, city := location.Province, location.City
	result, err := l.svcCtx.WeatherQueries.Do("weather:"+province+":"+city, func() (any, error) {
		store := l.svcCtx.ThirdpartyCache
		cached, err := store.GetWeatherInfo(l.ctx, province, city)
		if err != nil {
			l.Errorw("获取天气：读取预报缓存失败", logx.Field("error", err))
		} else if len(cached) > 0 {
			if days, err := gaodeweb.ForecastDays(cached, time.Now()); err == nil {
				l.Debugw("获取天气：命中预报缓存")
				return days, nil
			}
		}
		weather, err := l.svcCtx.Gaode.GetAddressWeather(province, city)
		if err != nil {
			return nil, err
		}
		days, err := gaodeweb.ForecastDays(weather.ForecastsForCity(), time.Now())
		if err != nil {
			return nil, err
		}
		if err := store.SetWeatherInfo(l.ctx, province, city, days); err != nil {
			l.Errorw("获取天气：写入预报缓存失败", logx.Field("error", err))
		}
		return days, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]gaodeweb.WeatherForecast), nil
}
