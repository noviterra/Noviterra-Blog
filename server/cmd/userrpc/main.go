package main

import (
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/user/config"
	"Noviterra/server/rpc/user/server"
	"Noviterra/server/rpc/user/svc"
	"Noviterra/server/rpc/user/types/userrpc"
)

func main() {
	cfg := config.Load()
	closeLogger := logging.Setup(cfg.Name)
	defer closeLogger()

	var clients rpcclient.Connections
	defer clients.Close()

	svcCtx := svc.NewServiceContext(cfg, &clients)

	auth := svcCtx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		cfg.Interceptor.ServiceToken,
		cfg.Interceptor.SkipToken,
	)

	grpcServer := rpcserver.New(cfg.Endpoint, auth)
	service := server.NewUserServiceServer(svcCtx)
	userrpc.RegisterUserServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
