package chunkstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ===================================================== 内部辅助函数 =====================================================

// do 统一负责发HTTP请求、接收回复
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
	return resp.StatusCode, nil
}

// collectionPath 拼出集合的路径 类似MySQL中的表名
func (qs *QdrantStore) collectionPath() string {
	return "/collections/" + url.PathEscape(qs.collection)
}

// pointsPath 拼出集合里的向量记录的路径
func (qs *QdrantStore) pointsPath() string {
	return qs.collectionPath() + "/points"
}

// create 去Qdrant中创建一个集合
func (qs *QdrantStore) create(ctx context.Context, dim int) error {
	body := qdrantCreateCollection{
		Vectors: qdrantVectorsParam{
			Size:     dim,
			Distance: qs.distance(),
		},
		OnDiskPayload: qs.cfg.OnDiskPayload,
	}
	// Qdrant建集合是PUT语义 用POST会被判405 Method Not Allowed
	if _, err := qs.do(ctx, http.MethodPut, qs.collectionPath(), body, nil); err != nil {
		return fmt.Errorf("创建Qdrant集合%s失败：%w", qs.collection, err)
	}
	qs.setDim(dim)
	return nil
}

// distance 把配置里的写法翻译成Qdrant请求用的名字
func (qs *QdrantStore) distance() string {
	switch strings.ToLower(strings.TrimSpace(qs.cfg.Distance)) {
	case "dot", "ip":
		return "Dot"
	case "euclid", "eiclidean", "l2":
		return "Euclid"
	case "manhattan", "l1":
		return "Manhattan"
	default:
		return "Cosine"
	}
}

// setDim 在Go对象里记住向量维度
func (qs *QdrantStore) setDim(dim int) {
	qs.mu.Lock()
	qs.dim = dim
	qs.mu.Unlock()
}
