// Package settings reads process environment shared by HTTP and gRPC services.
package settings

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

func String(key, fallback string) string {
	if value, ok := os.LookupEnv("NOVITERRA_" + key); ok {
		return value
	}

	return fallback
}

func Required(key string) string {
	value := String(key, "")
	if strings.TrimSpace(value) == "" {
		panic("missing NOVITERRA_" + key)
	}

	return value
}

func Int(key string, fallback int) int {
	v, err := strconv.Atoi(String(key, strconv.Itoa(fallback)))
	if err != nil {
		panic(fmt.Errorf("NOVITERRA_%s: %w", key, err))
	}

	return v
}

func Bool(key string, fallback bool) bool {
	v, err := strconv.ParseBool(String(key, strconv.FormatBool(fallback)))
	if err != nil {
		panic(fmt.Errorf("NOVITERRA_%s: %w", key, err))
	}

	return v
}

func Float(key string, fallback float64) float64 {
	v, err := strconv.ParseFloat(String(key, fmt.Sprint(fallback)), 64)
	if err != nil {
		panic(fmt.Errorf("NOVITERRA_%s: %w", key, err))
	}

	return v
}

type Tokens struct {
	ServiceToken string
	SkipToken    string
}

func ServiceTokens() Tokens {
	return Tokens{
		ServiceToken: Required("SERVICE_TOKEN"),
		SkipToken:    Required("SKIP_TOKEN"),
	}
}

type Endpoint struct {
	Name    string
	Address string
	Timeout time.Duration
}

func HTTP() Endpoint {
	return Endpoint{
		Name:    String("API_NAME", "Noviterra API"),
		Address: net.JoinHostPort(String("HTTP_HOST", "0.0.0.0"), strconv.Itoa(Int("API_PORT", 8000))),
		Timeout: time.Duration(Int("API_TIMEOUT", 0)) * time.Millisecond,
	}
}

func RPC(domain string, port int) Endpoint {
	return Endpoint{
		Name:    String(domain+"_RPC_NAME", domain+" RPC"),
		Address: String(domain+"_RPC_LISTEN", fmt.Sprintf("0.0.0.0:%d", port)),
		Timeout: time.Duration(Int(domain+"_RPC_TIMEOUT", 0)) * time.Millisecond,
	}
}

func Target(domain string, port int) string {
	return String(domain+"_RPC_ADDR", fmt.Sprintf("127.0.0.1:%d", port))
}
