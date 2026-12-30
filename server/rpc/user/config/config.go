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
	return Config{
		Endpoint:    settings.RPC("USER", 9003),
		Interceptor: settings.ServiceTokens(),

		Smtp:  rpcconfig.SMTP("USER"),
		Cache: rpcconfig.Redis(),
		Repo:  rpcconfig.MySQL(),
		JWT:   rpcconfig.JWT(),
	}
}
