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
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	identityrpc.RegisterIdentityServiceServer(s, server.NewIdentityServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
