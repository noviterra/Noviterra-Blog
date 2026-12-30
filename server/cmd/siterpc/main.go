package main

import (
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/site/config"
	"Noviterra/server/rpc/site/server"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"
)

func main() {
	c := config.Load()
	defer logging.Setup(c.Name)()
	var clients rpcclient.Connections
	defer clients.Close()
	ctx := svc.NewServiceContext(c, &clients)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	siterpc.RegisterSiteServiceServer(s, server.NewSiteServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
