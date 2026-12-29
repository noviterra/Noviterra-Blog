package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Gaode struct{ APIKey string }
	Cache struct {
		Addr     string
		Password string
		DB       int
	}
	Interceptor struct {
		ServiceToken string
		SkipToken    string
	}
}
