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
	c := config.Load()
	defer logging.Setup(c.Name)()
	ctx := svc.NewServiceContext(c)
	defer ctx.LikeSyncWorker.Stop()
	defer ctx.CollectSyncWorker.Stop()
	defer ctx.ViewSyncWorker.Stop()
	auth := ctx.ServiceTokenInterceptor.ServiceTokenInterceptor(c.Interceptor.ServiceToken, c.Interceptor.SkipToken)
	s := rpcserver.New(c.Endpoint, auth)
	commentrpc.RegisterCommentServiceServer(s, server.NewCommentServiceServer(ctx))
	rpcserver.Serve(c.Endpoint, s)
}
