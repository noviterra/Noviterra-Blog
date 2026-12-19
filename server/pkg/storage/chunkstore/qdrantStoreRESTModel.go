package chunkstore

// ==================================================== REST协议结构体 ============================================
// 用于不同HTTP请求和响应准备的数据格式

type qdrantVectorsParam struct {
	Size     int    `json:"size"`
	Distance string `json:"distance"`
}

type qdrantCreateCollection struct {
	Vectors       qdrantVectorsParam `json:"vectors"`
	OnDiskPayload bool               `json:"on_disk_payload,omitempty"`
}

type qdrantCollectionInfo struct {
	Result struct {
		PointsCount int64 `json:"points_count"`
		Config      struct {
			Params struct {
				Vectors struct {
					Size     int    `json:"size"`
					Distance string `json:"distance"`
				} `json:"vectors"`
			} `json:"params"`
		} `json:"config"`
	} `json:"result"`
}

type qdrantChunkPayload struct {
	ChunkID    int64  `json:"chunk_id"`
	SourceID   int64  `json:"source_id"`
	ChunkIndex int    `json:"chunk_index"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

type qdrantPoint struct {
	ID      int64              `json:"id"`
	Vector  []float32          `json:"vector"`
	Payload qdrantChunkPayload `json:"payload"`
}

type qdrantUpsertRequest struct {
	Points []qdrantPoint `json:"points"` // 一次写入的数据
}

type qdrantMatch struct {
	Value int64 `json:"value"` // 匹配的值
}

type qdrantCondition struct {
	Key   string      `json:"key"`   // 要匹配的键 如source_id chunk_id
	Match qdrantMatch `json:"match"` // 匹配的值
}
type qdrantFilter struct {
	Must []qdrantCondition `json:"must"` // 多个条件匹配
}

type qdrantDeleteRequest struct {
	Filter qdrantFilter `json:"filter"`
}

type qdrantQueryRequest struct {
	Query       []float32 `json:"query"`
	Limit       int       `json:"limit"`
	WithPayload bool      `json:"with_payload"`
}

type qdrantSearchRequest struct {
	Vector      []float32 `json:"vector"`
	Limit       int       `json:"limit"`
	WithPayload bool      `json:"with_payload"` // 是否返回正文
}

type qdrantCountRequest struct {
	Exact bool `json:"exact"` // 是否精确计算
}

type qdrantCountResponse struct {
	Result struct {
		Count int64 `json:"count"`
	} `json:"result"`
}

type qdrantScrollRequest struct {
	Limit       int      `json:"limit"`
	Offset      *int64   `json:"offset,omitempty"`
	WithPayload []string `json:"with_payload"`
	WithVector  bool     `json:"with_vector"`
}

type qdrantScrollPoint struct {
	Payload struct {
		SourceID int64 `json:"source_id"`
	} `json:"payload"`
}

type qdrantScrollResponse struct {
	Result struct {
		Points         []qdrantScrollPoint `json:"points"`
		NextPageOffset *int64              `json:"next_page_offset"`
	} `json:"result"`
}

type qdrantScorePoint struct {
	Score   float64            `json:"score"`
	Payload qdrantChunkPayload `json:"payload"`
}

type qdrantScorePoints []qdrantScorePoint // 多条搜索结果组成的列表

type qdrantSearchResponse struct {
	Result qdrantScorePoints `json:"result"`
}

type qdrantQueryResponse struct {
	Result struct {
		Points qdrantScorePoints `json:"points"`
	} `json:"result"`
}

func (points qdrantScorePoints) toHits() []Hit {
	if len(points) == 0 {
		return nil
	}
	hits := make([]Hit, 0, len(points))
	for _, point := range points {
		hits = append(hits, Hit{
			Entry: Entry{
				ID:         point.Payload.ChunkID,
				SourceID:   point.Payload.SourceID,
				ChunkIndex: point.Payload.ChunkIndex,
				Title:      point.Payload.Title,
				Content:    point.Payload.Content,
			},
			Score: point.Score,
		})
	}
	return hits
}
