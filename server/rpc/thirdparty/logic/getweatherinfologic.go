package logic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"Noviterra/server/infrastructure/gaodeweb"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/thirdparty/svc"
	"Noviterra/server/rpc/thirdparty/types/thirdparty"

	"go.uber.org/zap"
)

type GetWeatherInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	*zap.Logger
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
		l.Error("获取天气：身份校验失败")
		return response.FailGetWeatherInfoResponse("用户未登录！", errcode.Unauthorized, errcode.GetContextUserIDFail)
	}
	ip, err := l.svcCtx.ThirdpartyValidate.ValidateIP(in.GetIp())
	if err != nil {
		l.Debug("获取天气：客户端 IP 不可用", zap.Any("user-id", userID))
		return response.FailGetWeatherInfoResponse(err.Error(), errcode.InvalidParam, errcode.InvalidRequest)
	}

	location, err := l.lookupLocation(ip)
	if err != nil {
		// 高德的网络错误可能携带完整 URL，日志和 RPC 响应均不输出原始请求。
		l.Error("获取天气：IP 定位失败", zap.Any("user-id", userID),
			zap.Any("error-type", fmt.Sprintf("%T", err)), logging.Duration(start))
		return response.FailGetWeatherInfoResponse("暂时无法定位所在城市", errcode.BadGateway, errcode.InterCallToolFail)
	}
	// 同一 IP 可对应多个账号，省市按登录用户分别保存。
	if err := l.svcCtx.ThirdpartyCache.SetUserLocation(l.ctx, userID, location); err != nil {
		l.Error("获取天气：保存用户省市失败", zap.Any("user-id", userID), zap.Any("error", err))
	}

	days, err := l.lookupForecast(location)
	if err != nil {
		l.Error("获取天气：查询预报失败", zap.Any("user-id", userID),
			zap.Any("error-type", fmt.Sprintf("%T", err)), logging.Duration(start))
		resp, _ := response.FailGetWeatherInfoResponse("天气预报暂时不可用", errcode.BadGateway, errcode.InterCallToolFail)
		resp.Province, resp.City = location.Province, location.City
		return resp, nil
	}
	l.Info("获取天气成功", zap.Any("user-id", userID), zap.Any("days", len(days)), logging.Duration(start))
	return response.SuccessGetWeatherInfoResponse(location.Province, location.City, days)
}

func (l *GetWeatherInfoLogic) lookupLocation(ip string) (cache.IPLocation, error) {
	key := ip
	if key == "" {
		key = "current"
	}
	result, err, _ := l.svcCtx.WeatherQueries.Do("ip:"+key, func() (any, error) {
		store := l.svcCtx.ThirdpartyCache
		location, err := store.GetIPInfo(l.ctx, key)
		if err != nil {
			l.Error("获取天气：读取 IP 缓存失败", zap.Any("error-type", fmt.Sprintf("%T", err)))
		} else if location.Province != "" || location.City != "" {
			l.Debug("获取天气：命中 IP 缓存")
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
			l.Error("获取天气：写入 IP 缓存失败", zap.Any("error-type", fmt.Sprintf("%T", err)))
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
	result, err, _ := l.svcCtx.WeatherQueries.Do("weather:"+province+":"+city, func() (any, error) {
		store := l.svcCtx.ThirdpartyCache
		cached, err := store.GetWeatherInfo(l.ctx, province, city)
		if err != nil {
			l.Error("获取天气：读取预报缓存失败", zap.Any("error", err))
		} else if len(cached) > 0 {
			if days, err := gaodeweb.ForecastDays(cached, time.Now()); err == nil {
				l.Debug("获取天气：命中预报缓存")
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
			l.Error("获取天气：写入预报缓存失败", zap.Any("error", err))
		}
		return days, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]gaodeweb.WeatherForecast), nil
}
