package main

import (
	"flag"
	"fmt"

	"Noviterra/server/app/file/filerpc/internal/config"
	"Noviterra/server/app/file/filerpc/internal/server"
	"Noviterra/server/app/file/filerpc/internal/svc"
	"Noviterra/server/app/file/filerpc/types/filerpc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "server/app/file/filerpc/etc/filerpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		filerpc.RegisterFileServiceServer(grpcServer, server.NewFileServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		c.Interceptor.ServiceToken,
		c.Interceptor.SkipToken,
	))

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
