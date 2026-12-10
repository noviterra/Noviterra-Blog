// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"Noviterra/server/pkg/api/response"
	"flag"

	"Noviterra/server/app/identity/identityapi/internal/config"
	"Noviterra/server/app/identity/identityapi/internal/handler"
	"Noviterra/server/app/identity/identityapi/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "server/app/identity/identityapi/etc/identityservice.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	response.RegisterHTTPErrorHandler()
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	logx.Infof("Starting server at %s:%d...", c.Host, c.Port)
	server.Start()
}
