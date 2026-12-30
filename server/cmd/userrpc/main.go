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
	c := config.Load()
	defer logging.Setup(c.Name)()
	var clients rpcclient.Connections
	defer clients.Close()
	ctx := svc.NewServiceContext(c, &clients)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	userrpc.RegisterUserServiceServer(s, server.NewUserServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
