package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/agent/config"
	"Noviterra/server/rpc/agent/server"
	"Noviterra/server/rpc/agent/svc"
	"Noviterra/server/rpc/agent/types/agentrpc"
)

func main() {
	cfg := config.Load()
	closeLogger := logging.Setup(cfg.Name)
	defer closeLogger()

	svcCtx := svc.NewServiceContext(cfg)
	defer svcCtx.AgentSessionSyncWorker.Stop()

	auth := svcCtx.ServiceTokenInterceptor.ServiceTokenInterceptor(
		cfg.Interceptor.ServiceToken,
		cfg.Interceptor.SkipToken,
	)

	grpcServer := rpcserver.New(cfg.Endpoint, auth)
	service := server.NewAgentServiceServer(svcCtx)
	agentrpc.RegisterAgentServiceServer(grpcServer, service)

	rpcserver.Serve(cfg.Endpoint, grpcServer)
}
