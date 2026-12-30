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
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	defer ctx.AgentSessionSyncWorker.Stop()
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	agentrpc.RegisterAgentServiceServer(s, server.NewAgentServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
