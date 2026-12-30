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
	Repo        repo.RepoConfig
	Cache       cache.RedisConfig
}

func Load() Config {
	var c Config
	c.Endpoint = settings.RPC("COMMENT", 9005)
	c.Interceptor = settings.ServiceTokens()
	c.Repo = rpcconfig.MySQL()
	c.Cache = rpcconfig.Redis()
	return c
}
