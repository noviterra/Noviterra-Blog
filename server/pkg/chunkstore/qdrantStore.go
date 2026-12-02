package chunkstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (qs *QdrantStore) Name() string {
	return "qdrant"
}

func (qs *QdrantStore) Persistent() bool {
	return true
}

func (qs *QdrantStore) Ping(ctx context.Context) error {

}

// ===================================================== 仅内部使用函数 =====================================================
func (qs *QdrantStore) do(ctx context.Context, method, path string, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return 0, fmt.Errorf("序列化请求失败：%w", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		qs.baseURL+path,
		body,
	)
	if err != nil {
		return 0, fmt.Errorf("请求体构造失败：%w", err)
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if key := strings.TrimSpace(qs.cfg.APIKey); key != "" {
		req.Header.Set("api-key", key)
	}

	resp, err := qs.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("访问Qdrant失败(%s)：%w", qs.baseURL, err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 512 {
			msg = msg[:512]
		}
		if msg == "" {
			return resp.StatusCode, fmt.Errorf("请求Qdrant返回状态码%d", resp.StatusCode)
		}
		return resp.StatusCode, fmt.Errorf("请求Qdrant返回状态码%d：%s", resp.StatusCode, msg)
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, fmt.Errorf("解析Qdrant相应失败：%w", err)
		}
	}
}
