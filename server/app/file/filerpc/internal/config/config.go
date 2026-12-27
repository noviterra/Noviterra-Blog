package config

import (
	"Noviterra/server/pkg/storage/repo"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Repo        repo.RepoConfig
	Interceptor struct {
		ServiceToken string
		SkipToken    string
	}
}
