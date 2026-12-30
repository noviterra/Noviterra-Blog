package config

import (
	"os"

	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
)

type Config struct {
	settings.Endpoint

	Gaode struct {
		APIKey string
	}
	Cache       cache.RedisConfig
	Interceptor settings.Tokens
}

func Load() Config {
	var c Config
	c.Endpoint = settings.RPC("THIRDPARTY", 9009)
	c.Interceptor = settings.ServiceTokens()

	c.Gaode.APIKey = os.Getenv("GAODE_WEB_APIKEY")
	c.Cache = rpcconfig.Redis()

	return c
}
