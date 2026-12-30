package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/identity/config"
	"Noviterra/server/rpc/identity/server"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"
)

func main() {
	cfg := config.Load()
	closeLogger := logging.Setup(cfg.Name)
	defer closeLogger()

	svcCtx := svc.NewServiceContext(cfg)

	auth := svcCtx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		cfg.Interceptor.ServiceToken,
		cfg.Interceptor.SkipToken,
	)

	grpcServer := rpcserver.New(cfg.Endpoint, auth)
	service := server.NewIdentityServiceServer(svcCtx)
	identityrpc.RegisterIdentityServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
