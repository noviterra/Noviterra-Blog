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
	var c Config
	c.Endpoint = settings.RPC("SITE", 9006)
	c.Interceptor = settings.ServiceTokens()
	c.Repo = rpcconfig.MySQL()
	return c
}
