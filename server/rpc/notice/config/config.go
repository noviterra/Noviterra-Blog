package config

import (
	"Noviterra/server/infrastructure/email"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
)

type Config struct {
	settings.Endpoint

	Repo        repo.RepoConfig
	Cache       cache.RedisConfig
	Smtp        email.EmailConfig
	Interceptor settings.Tokens
}

func Load() Config {
	var c Config
	c.Endpoint = settings.RPC("NOTICE", 9002)
	c.Interceptor = settings.ServiceTokens()
	c.Repo = rpcconfig.MySQL()
	c.Cache = rpcconfig.Redis()
	c.Smtp = rpcconfig.SMTP("NOTICE")
	return c
}
