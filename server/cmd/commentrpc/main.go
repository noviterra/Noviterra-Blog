package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/comment/config"
	"Noviterra/server/rpc/comment/server"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"
)

func main() {
	cfg := config.Load()
	closeLogger := logging.Setup(cfg.Name)
	defer closeLogger()

	svcCtx := svc.NewServiceContext(cfg)
	defer svcCtx.LikeSyncWorker.Stop()
	defer svcCtx.CollectSyncWorker.Stop()
	defer svcCtx.ViewSyncWorker.Stop()

	auth := svcCtx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		cfg.Interceptor.ServiceToken,
		cfg.Interceptor.SkipToken,
	)

	grpcServer := rpcserver.New(cfg.Endpoint, auth)
	service := server.NewCommentServiceServer(svcCtx)
	commentrpc.RegisterCommentServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
