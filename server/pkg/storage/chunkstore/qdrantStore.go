package chunkstore

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
)

func (qs *QdrantStore) Name() string {
	return "qdrant"
}

func (qs *QdrantStore) Persistent() bool {
	return true
}

// Ping 健康检查
func (qs *QdrantStore) Ping(ctx context.Context) error {
	_, err := qs.do(ctx, http.MethodGet, "/collections", nil, nil)
	return err
}

func (qs *QdrantStore) EnsureCollection(ctx context.Context, dim int) error {
	if dim <= 0 {
		return errors.New("向量维度无效")
	}

	var info qdrantCollectionInfo
	status, err := qs.do(ctx, http.MethodGet, qs.collectionPath(), nil, &info)
	if status == http.StatusNotFound {
		return qs.create(ctx, dim)
	}
	if err != nil {
		return err
	}

	existing := info.Result.Config.Params.Vectors.Size
	if existing > 0 && existing != dim {
		return fmt.Errorf("%w：集合%s现有维度%d，当前模型维度%d",
			ErrDimMismatch, qs.collection, existing, dim)
	}

	qs.setDim(dim)
	return nil
}

func (qs *QdrantStore) Reset(ctx context.Context, dim int) error {
	if dim <= 0 {
		return errors.New("向量维度无效！")
	}
	status, err := qs.do(ctx, http.MethodDelete, qs.collectionPath(), nil, nil)
	if err != nil && status != http.StatusNotFound {
		return fmt.Errorf("删除Qdrant集合失败：%w", err)
	}
	return qs.create(ctx, dim)
}

func (qs *QdrantStore) Upsert(ctx context.Context, entries []Entry) error {
	if len(entries) <= 0 {
		return nil
	}

	points := make([]qdrantPoint, 0, len(entries))
	for _, entry := range entries {
		if len(entry.Vector) == 0 {
			continue
		}
		points = append(points, qdrantPoint{
			ID:     entry.ID,
			Vector: entry.Vector,
			Payload: qdrantChunkPayload{
				ChunkID:    entry.ID,
				SourceID:   entry.SourceID,
				ChunkIndex: entry.ChunkIndex,
				Title:      entry.Title,
				Content:    entry.Content,
			},
		})
	}
	if len(points) == 0 {
		return nil
	}

	for start := 0; start < len(points); start += qs.cfg.BatchSize {
		end := start + qs.cfg.BatchSize
		if end > len(points) {
			end = len(points)
		}
		path := qs.pointsPath() + "?wait=true"
		// Qdrant写入向量是PUT语义 POST会被判400/405
		if _, err := qs.do(
			ctx,
			http.MethodPut,
			path,
			qdrantUpsertRequest{
				Points: points[start:end],
			},
			nil); err != nil {
			return fmt.Errorf("向量批次[%d %d]写入Qdrant失败：%w", start, end, err)
		}
	}
	return nil
}

func (qs *QdrantStore) ReplaceAll(ctx context.Context, entries []Entry) error {
	dim := 0
	for _, entry := range entries {
		if len(entry.Vector) > 0 {
			dim = len(entry.Vector)
			break
		}
	}
	if dim == 0 {
		return errors.New("没有任何带向量的切片，无法重建集合！")
	}
	if err := qs.Reset(ctx, dim); err != nil {
		return err
	}
	return qs.Upsert(ctx, entries)
}

func (qs *QdrantStore) DeleteBySource(ctx context.Context, sourceID int64) error {
	body := qdrantDeleteRequest{
		Filter: qdrantFilter{
			Must: []qdrantCondition{
				{
					Key: "source_id",
					Match: qdrantMatch{
						Value: sourceID,
					},
				},
			},
		},
	}
	path := qs.pointsPath() + "/delete?wait=true"
	status, err := qs.do(ctx, http.MethodPost, path, body, nil)
	if err != nil && status != http.StatusNotFound {
		return fmt.Errorf("删除Qdrant中来源%d的切片失败：%w", sourceID, err)
	}
	return nil
}

// ListSourceIDs 分页读取全部向量的 source_id，用于和 MySQL 中的有效来源做对账。
func (qs *QdrantStore) ListSourceIDs(ctx context.Context) ([]int64, error) {
	seen := make(map[int64]struct{})
	var offset *int64

	for {
		var resp qdrantScrollResponse
		status, err := qs.do(
			ctx,
			http.MethodPost,
			qs.pointsPath()+"/scroll",
			qdrantScrollRequest{
				Limit:       512,
				Offset:      offset,
				WithPayload: []string{"source_id"},
				WithVector:  false,
			},
			&resp,
		)
		if status == http.StatusNotFound {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("分页读取Qdrant来源失败：%w", err)
		}
		for _, point := range resp.Result.Points {
			if point.Payload.SourceID > 0 {
				seen[point.Payload.SourceID] = struct{}{}
			}
		}
		next := resp.Result.NextPageOffset
		if next == nil || (offset != nil && *next == *offset) {
			break
		}
		offset = next
	}

	ids := make([]int64, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})
	return ids, nil
}

func (qs *QdrantStore) Search(ctx context.Context, vector []float32, topK int) ([]Hit, error) {
	if len(vector) <= 0 {
		return nil, nil
	}

	var queryResp qdrantQueryResponse
	status, err := qs.do(ctx, http.MethodPost, qs.pointsPath()+"/query",
		qdrantQueryRequest{
			Query:       vector,
			Limit:       topK,
			WithPayload: true,
		}, &queryResp)
	if err == nil {
		return queryResp.Result.Points.toHits(), nil
	}
	if status != http.StatusNotFound {
		return nil, err
	}

	var searchResp qdrantSearchResponse
	if _, err := qs.do(ctx, http.MethodPost, qs.pointsPath()+"/search",
		qdrantSearchRequest{
			Vector:      vector,
			Limit:       topK,
			WithPayload: true,
		}, &searchResp); err != nil {
		return nil, err
	}
	return searchResp.Result.toHits(), nil
}

func (qs *QdrantStore) Count(ctx context.Context) (int64, error) {
	var resp qdrantCountResponse
	if _, err := qs.do(ctx, http.MethodPost, qs.pointsPath()+"/count",
		qdrantCountRequest{
			Exact: true,
		}, &resp); err != nil {
		return 0, err
	}
	return resp.Result.Count, nil
}
