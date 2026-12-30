package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/file/config"
	"Noviterra/server/rpc/file/server"
	"Noviterra/server/rpc/file/svc"
	"Noviterra/server/rpc/file/types/filerpc"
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
	service := server.NewFileServiceServer(svcCtx)
	filerpc.RegisterFileServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
