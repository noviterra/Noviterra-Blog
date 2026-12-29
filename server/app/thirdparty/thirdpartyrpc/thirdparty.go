package main

import (
	"flag"

	"Noviterra/server/app/thirdparty/thirdpartyrpc/internal/config"
	"Noviterra/server/app/thirdparty/thirdpartyrpc/internal/server"
	"Noviterra/server/app/thirdparty/thirdpartyrpc/internal/svc"
	"Noviterra/server/app/thirdparty/thirdpartyrpc/types/thirdparty"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "server/app/thirdparty/thirdpartyrpc/etc/thirdparty.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		thirdparty.RegisterThirdpartyServiceServer(grpcServer, server.NewThirdpartyServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	s.AddUnaryInterceptors(ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken))
	defer s.Stop()

	logx.Infof("Starting rpc server at %s...", c.ListenOn)
	s.Start()
}
