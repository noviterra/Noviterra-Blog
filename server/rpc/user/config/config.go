package config

import (
	"Noviterra/server/infrastructure/email"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/security/jwtauth"
)

type Config struct {
	settings.Endpoint

	Smtp        email.EmailConfig
	Cache       cache.RedisConfig
	Repo        repo.RepoConfig
	JWT         jwtauth.AuthenticationConfig
	Interceptor settings.Tokens
}

func Load() Config {
	var c Config
	c.Endpoint = settings.RPC("USER", 9003)
	c.Interceptor = settings.ServiceTokens()
	c.Smtp = rpcconfig.SMTP("USER")
	c.Cache = rpcconfig.Redis()
	c.Repo = rpcconfig.MySQL()
	c.JWT = rpcconfig.JWT()
	return c
}
