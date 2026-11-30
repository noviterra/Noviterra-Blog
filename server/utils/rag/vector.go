package rag

import (
	"context"
	"sync"
)

/*
向量存储与检索模块
*/

// Entry 一个知识块及向量
type Entry struct {
	ID         int64 // Chunk唯一ID
	SourceID   int64 // 来源文档ID
	ChunkIndex int
	Title      string
	Content    string
	Vector     []float32
}

// Hit 搜索结果 包含命中的Chunk以及匹配度
type Hit struct {
	Entry
	Score float64
}

// VectorStore 向量存储抽象
// memory 进程暴力检查（开发/降级兜底）
// qrdant：外部向量库（HSW索引+payload过滤）
// MySQL的agent_knowledge_chunk是唯一真源 向量库是可随时重建的派生索引
type VectorStore interface {
	Name() string
	Persistent() bool
	EnsureCollection(ctx context.Context, dim int) error
	Reset(ctx context.Context, dim int) error
	ReplaceAll(ctx context.Context, entries []Entry) error
	DeleteBySource(ctx context.Context, sourceID int64) error
	Search(ctx context.Context, vector []float32, topK int) ([]Hit, error)
	Count(ctx context.Context) (int64, error)
}

type MemoryVectorStore struct {
	mu      sync.RWMutex
	entries map[int64]Entry
	dim     int
}

func NewMemoryVectorStore() *MemoryVectorStore {
	return &MemoryVectorStore{
		entries: make(map[int64]Entry),
	}
}

// Name 返回当前名字 提供可观测性和降级提示
func (mvs *MemoryVectorStore) Name() string {
	return "memory"
}

// Persistent 返回当前是否实现可持久化
func (mvs *MemoryVectorStore) Persistent() bool {
	return false
}

// EnsureCollection 确保当前集合使用指定维度
func (mvs *MemoryVectorStore) EnsureCollection(ctx context.Context, dim int) error {
	mvs.mu.Lock()
	defer mvs.mu.Unlock()
	if mvs.dim != 0 && dim > 0 && mvs.dim != dim {
		mvs.entries = make(map[int64]Entry)
	}
	if dim > 0 {
		mvs.dim = dim
	}
	return nil
}
