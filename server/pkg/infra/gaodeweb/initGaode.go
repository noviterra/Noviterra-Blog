package gaodeweb

import (
	"net/http"
	"os"
	"time"

	"github.com/ixugo/amap"
)

type GaodeClientConfig struct {
	Key string
}

func (g GaodeClientConfig) withDefaults() GaodeClientConfig {
	if g.Key == "" {
		g.Key = os.Getenv("gaode_key")
	}

	return g
}

type GaodeClient struct {
	cfg        GaodeClientConfig
	ipClient   *amap.Client
	httpClient *http.Client
}

func NewGaodeClient(c GaodeClientConfig) *GaodeClient {
	c = c.withDefaults()
	client := amap.NewClient(c.Key)
	client.SetTimeout(1200 * time.Millisecond)

	return &GaodeClient{
		cfg:        c,
		ipClient:   client,
		httpClient: client.HTTPClient,
	}
}
