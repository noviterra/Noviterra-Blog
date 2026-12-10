package chunkstore

import (
	"encoding/json"
	"testing"
)

func TestQdrantScorePointsDecodePayload(t *testing.T) {
	raw := []byte(`{
		"result": {
			"points": [{
				"score": 0.91,
				"payload": {
					"chunk_id": 101,
					"source_id": 202,
					"chunk_index": 3,
					"title": "标题",
					"content": "正文"
				}
			}]
		}
	}`)

	var response qdrantQueryResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	hits := response.Result.Points.toHits()
	if len(hits) != 1 {
		t.Fatalf("hits=%d, want 1", len(hits))
	}
	hit := hits[0]
	if hit.ID != 101 || hit.SourceID != 202 || hit.ChunkIndex != 3 ||
		hit.Title != "标题" || hit.Content != "正文" || hit.Score != 0.91 {
		t.Fatalf("unexpected hit: %+v", hit)
	}
}
