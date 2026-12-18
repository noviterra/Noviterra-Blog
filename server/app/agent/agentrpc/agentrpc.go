package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"Noviterra/server/app/agent/agentrpc/internal/config"
	"Noviterra/server/app/agent/agentrpc/internal/server"
	"Noviterra/server/app/agent/agentrpc/internal/svc"
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "server/app/agent/agentrpc/etc/agentrpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		agentrpc.RegisterAgentServiceServer(grpcServer, server.NewAgentServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	// 只对unary生效 流式RPC在logic内单独校验服务令牌
	s.AddUnaryInterceptors(ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		c.Interceptor.ServiceToken, c.Interceptor.SkipToken))

	defer s.Stop()

	// 监听进程退出信号 停止会话同步 Worker 时执行最后一次落库
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	logx.Infof("Starting rpc server at %s...", c.ListenOn)
	s.Start()

	<-quit
	ctx.AgentSessionSyncWorker.Stop()
}
