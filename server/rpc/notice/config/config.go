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
	return Config{
		Endpoint:    settings.RPC("NOTICE", 9002),
		Interceptor: settings.ServiceTokens(),

		Repo:  rpcconfig.MySQL(),
		Cache: rpcconfig.Redis(),
		Smtp:  rpcconfig.SMTP("NOTICE"),
	}
}
