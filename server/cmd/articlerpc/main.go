package main

import (
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/article/config"
	"Noviterra/server/rpc/article/server"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"
)

func main() {
	c := config.Load()
	defer logging.Setup(c.Name)()
	var clients rpcclient.Connections
	defer clients.Close()
	ctx := svc.NewServiceContext(c, &clients)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	articlerpc.RegisterArticleServiceServer(s, server.NewArticleServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
