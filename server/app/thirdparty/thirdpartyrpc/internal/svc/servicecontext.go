package svc

import (
	"context"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/thirdparty/thirdpartyrpc/internal/config"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/infra/gaodeweb"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/storage/cache"

	"github.com/ixugo/amap"
	"github.com/zeromicro/go-zero/core/syncx"
)

type WeatherProvider interface {
	GetIPInfo(string) (*amap.IPResponse, error)
	GetAddressWeather(string, string) (gaodeweb.AmapWeatherResp, error)
}

type ThirdpartyCache interface {
	SetUserLocation(context.Context, string, cache.IPLocation) error
	GetIPInfo(context.Context, string) (cache.IPLocation, error)
	SetIPInfo(context.Context, string, string, string) error
	GetWeatherInfo(context.Context, string, string) ([]gaodeweb.WeatherForecast, error)
	SetWeatherInfo(context.Context, string, string, []gaodeweb.WeatherForecast) error
}

type ServiceContext struct {
	WeatherQueries          syncx.SingleFlight
	Config                  config.Config
	Ctxdata                 *ctxdata.CtxData
	Gaode                   WeatherProvider
	ThirdpartyCache         ThirdpartyCache
	ThirdpartyValidate      *validate.ThirdpartyValidate
	ThirdpartyResponse      *response.ThirdpartResponse
	ServiceTokenInterceptor *interceptor.ServiceTokenInterceptor
}

func NewServiceContext(c config.Config) *ServiceContext {
	cd := ctxdata.NewCtxData()
	return &ServiceContext{
		Config:             c,
		Ctxdata:            cd,
		WeatherQueries:     syncx.NewSingleFlight(),
		Gaode:              gaodeweb.NewGaodeClient(gaodeweb.GaodeClientConfig{Key: c.Gaode.APIKey}),
		ThirdpartyCache:    cache.NewThirdpartCache(cache.RedisConfig{Addr: c.Cache.Addr, Password: c.Cache.Password, DB: c.Cache.DB}),
		ThirdpartyValidate: validate.NewThirdpartyValidate(),
		ThirdpartyResponse: response.NewThirdpartResponse(),
		ServiceTokenInterceptor: interceptor.NewServiceTokenInterceptor(cd, interceptor.ServiceTokenConfig{
			SecretToken: c.Interceptor.ServiceToken, SkipToken: c.Interceptor.SkipToken,
		}),
	}
}
