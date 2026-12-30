package main

import (
	"Noviterra/server/api"
	"Noviterra/server/internal/gateway"
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/router"
)

func main() {
	cfg := settings.HTTP()
	closeLogger := logging.Setup(cfg.Name)
	defer closeLogger()

	var clients rpcclient.Connections
	defer clients.Close()

	handlers, auth := api.New(&clients)
	engine := router.New(cfg, handlers, auth)

	gateway.Serve(cfg, engine)
}
