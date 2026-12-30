package chunkstore

import (
	"context"
	"errors"
)

// ErrDimMismatch 向量维度与已有集合不一致（通常是换了向量模型）
var ErrDimMismatch = errors.New("向量维度与已有集合不一致")

type Entry struct {
	ID         int64
	SourceID   int64
	ChunkIndex int
	Title      string
	Content    string
	Vector     []float32 // 内容的数字标签
}

type Hit struct {
	Entry
	Score float64 // 相似度
}

// VectorStore 向量存储抽象
// 存储对象需要实现的方法
type VectorStore interface {
	Name() string                                                          // 返回存储实现的名字
	Persistent() bool                                                      // 告诉调用方是否需要持久化
	EnsureCollection(ctx context.Context, dim int) error                   // 设置维度 维度变了才清旧数据
	Reset(ctx context.Context, dim int) error                              // 无条件清空内存库
	ReplaceAll(ctx context.Context, entries []Entry) error                 // 用新数据替换整个库
	Upsert(ctx context.Context, entries []Entry) error                     // 按照切片ID插入或覆盖
	DeleteBySource(ctx context.Context, sourceID int64) error              // 删除指定文章的全部切片
	ListSourceIDs(ctx context.Context) ([]int64, error)                    // 列出向量库中已有的全部来源ID
	Search(ctx context.Context, vector []float32, topK int) ([]Hit, error) // 按照向量相似度找前K条
	Count(ctx context.Context) (int64, error)                              // 统计库里的记录数
}
