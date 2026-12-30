package svc

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/infrastructure/gaodeweb"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/thirdparty/config"

	"github.com/ixugo/amap"
	"golang.org/x/sync/singleflight"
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
	WeatherQueries          *singleflight.Group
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
		WeatherQueries:     new(singleflight.Group),
		Gaode:              gaodeweb.NewGaodeClient(gaodeweb.GaodeClientConfig{Key: c.Gaode.APIKey}),
		ThirdpartyCache:    cache.NewThirdpartCache(c.Cache),
		ThirdpartyValidate: validate.NewThirdpartyValidate(),
		ThirdpartyResponse: response.NewThirdpartResponse(),
		ServiceTokenInterceptor: interceptor.NewServiceTokenInterceptor(cd, interceptor.ServiceTokenConfig{
			SecretToken: c.Interceptor.ServiceToken, SkipToken: c.Interceptor.SkipToken,
		}),
	}
}
