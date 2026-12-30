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
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	noticerpc.RegisterNoticeServiceServer(s, server.NewNoticeServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
