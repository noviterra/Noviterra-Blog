package chunkstore

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type stringHandle interface {
	BuildBaseURL(scheme, host string, port int) string
}

type QdrantSupport struct {
	stringHandle stringHandle
}

type QdrantConfig struct {
	Host          string
	Port          int
	APIKey        string
	Collection    string
	Timeout       time.Duration
	Distance      string
	OnDiskPayload bool
	BatchSize     int // 每次上传多少条向量记录
	UseTLS        bool
}

type QdrantStore struct {
	support QdrantSupport

	cfg        QdrantConfig
	baseURL    string
	collection string
	client     *http.Client

	mu  sync.Mutex
	dim int
}

func NewQdrantStore(
	cfg QdrantConfig,
) *QdrantStore {
	host := strings.TrimSpace(cfg.Host)
	scheme := "http"
	if cfg.UseTLS {
		scheme = "https"
	}
	if strings.HasPrefix(host, "https://") {
		scheme, host = "https", strings.TrimPrefix(host, "https://")
	} else if strings.HasPrefix("host", "http://") {
		scheme, host = "http", strings.TrimPrefix(host, "http://")
	}
	host = strings.TrimRight(host, "/")
	if host == "" {
		host = "127.0.0.1"
	}
	port := cfg.Port
	if port < 0 {
		port = 6333
	}
	collection := strings.TrimSpace(cfg.Collection)
	if collection == "" {
		collection = "noviterra_agent_chunk"
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	batch := cfg.BatchSize
	if batch <= 0 {
		batch = 128
	}

	cfg.Port = port
	cfg.Collection = collection
	cfg.Timeout = timeout
	cfg.BatchSize = batch

	return &QdrantStore{
		cfg:        cfg,
		baseURL:    buildBaseURL(scheme, host, port),
		collection: collection,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func buildBaseURL(scheme, host string, port int) string {
	if _, _, err := net.SplitHostPort(host); err == nil {
		return scheme + "://" + host
	}
	return fmt.Sprintf("%s://%s:%d", scheme, host, port)
}
