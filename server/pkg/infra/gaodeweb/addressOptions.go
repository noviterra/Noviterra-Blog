package gaodeweb

import (
	"fmt"
	"net"

	"github.com/ixugo/amap"
)

func (g *GaodeClient) GetIPInfo(ip string) (*amap.IPResponse, error) {
	if ip == "" {
		resp, err := g.ipClient.GetCurrentIP()
		if err != nil {
			return nil, err
		}

		return resp, nil
	}

	parsed := net.ParseIP(ip)
	if parsed == nil {
		return nil, fmt.Errorf("invalid ip: %s", ip)
	}
	if parsed.IsLoopback() || parsed.IsPrivate() || parsed.IsLinkLocalUnicast() {
		return nil, fmt.Errorf("ip %s is private/loopback, skip amap lookup", ip)
	}

	return g.ipClient.IP(&amap.IPRequest{
		IP: ip,
	})
}
