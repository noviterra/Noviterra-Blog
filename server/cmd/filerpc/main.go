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
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	filerpc.RegisterFileServiceServer(s, server.NewFileServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
