package main

import (
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/thirdparty/config"
	"Noviterra/server/rpc/thirdparty/server"
	"Noviterra/server/rpc/thirdparty/svc"
	"Noviterra/server/rpc/thirdparty/types/thirdparty"
)

func main() {
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	thirdparty.RegisterThirdpartyServiceServer(s, server.NewThirdpartyServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
