package config

import (
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
)

type Config struct {
	settings.Endpoint
	Interceptor settings.Tokens

	Repo  repo.RepoConfig
	Cache cache.RedisConfig
}

func Load() Config {
	return Config{
		Endpoint:    settings.RPC("ARTICLE", 9004),
		Interceptor: settings.ServiceTokens(),

		Repo:  rpcconfig.MySQL(),
		Cache: rpcconfig.Redis(),
	}
}
