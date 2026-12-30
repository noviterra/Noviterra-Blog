package chunkstore

import (
	"context"
	"math"
	"sort"
	"sync"
)

type MemoryVectorStore struct {
	mu      sync.RWMutex
	entries map[int64]Entry
	dim     int // 向量长度
}

func NewMemoryVectorStore() *MemoryVectorStore {
	return &MemoryVectorStore{
		entries: make(map[int64]Entry),
	}
}

func (ms *MemoryVectorStore) Name() string {
	return "memory"
}

func (ms *MemoryVectorStore) Persistent() bool {
	return false
}

func (ms *MemoryVectorStore) EnsureCollection(ctx context.Context, dim int) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if ms.dim != 0 && dim > 0 && ms.dim != dim {
		ms.entries = make(map[int64]Entry)
	}
	if dim > 0 {
		ms.dim = dim
	}
	return nil
}

func (ms *MemoryVectorStore) Reset(ctx context.Context, dim int) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.entries = make(map[int64]Entry)
	if dim > 0 {
		ms.dim = dim
	}
	return nil
}

func (ms *MemoryVectorStore) ReplaceAll(ctx context.Context, entries []Entry) error {
	next := make(map[int64]Entry, len(entries))
	for _, entry := range entries {
		next[entry.ID] = entry
	}
	ms.mu.Lock()
	ms.entries = next
	if len(entries) > 0 && len(entries[0].Vector) > 0 {
		ms.dim = len(entries[0].Vector)
	}
	ms.mu.Unlock()
	return nil
}

func (ms *MemoryVectorStore) Upsert(ctx context.Context, entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for _, entry := range entries {
		ms.entries[entry.ID] = entry
		if len(entry.Vector) > 0 && ms.dim == 0 {
			ms.dim = len(entry.Vector)
		}
	}
	return nil
}

func (ms *MemoryVectorStore) DeleteBySource(ctx context.Context, sourceID int64) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for id, entry := range ms.entries {
		if entry.SourceID == sourceID {
			delete(ms.entries, id)
		}
	}
	return nil
}

func (ms *MemoryVectorStore) ListSourceIDs(ctx context.Context) ([]int64, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	seen := make(map[int64]struct{})
	for _, entry := range ms.entries {
		if entry.SourceID > 0 {
			seen[entry.SourceID] = struct{}{}
		}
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

func (ms *MemoryVectorStore) Search(ctx context.Context, vector []float32, topK int) ([]Hit, error) {
	if len(vector) == 0 || topK <= 0 {
		return nil, nil
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()

	hits := make([]Hit, 0, len(ms.entries))
	for _, entry := range ms.entries {
		if len(entry.Vector) != len(vector) {
			continue
		}
		score := ms.cosine(vector, entry.Vector)
		if score <= 0 {
			continue
		}
		hits = append(hits, Hit{
			Entry: entry,
			Score: score,
		})
	}

	sort.SliceStable(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits, nil
}

// Count 统计库里的记录数
func (ms *MemoryVectorStore) Count(ctx context.Context) (int64, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	return int64(len(ms.entries)), nil
}

// Size 用int类型返回记录数
func (ms *MemoryVectorStore) Size() int {
	count, _ := ms.Count(context.Background())
	return int(count)
}

// cosine 计算两个向量的余弦相似度
func (ms *MemoryVectorStore) cosine(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
