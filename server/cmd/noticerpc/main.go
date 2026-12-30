package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/notice/config"
	"Noviterra/server/rpc/notice/server"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"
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
	service := server.NewNoticeServiceServer(svcCtx)
	noticerpc.RegisterNoticeServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
