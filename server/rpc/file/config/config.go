package config

import (
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/rpcconfig"
	"Noviterra/server/internal/settings"
)

type Config struct {
	settings.Endpoint

	Repo        repo.RepoConfig
	Interceptor settings.Tokens
}

func Load() Config {
	return Config{
		Endpoint:    settings.RPC("FILE", 9008),
		Interceptor: settings.ServiceTokens(),

		Repo: rpcconfig.MySQL(),
	}
}
