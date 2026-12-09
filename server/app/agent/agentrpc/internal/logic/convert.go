package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
)

func toProtoSources(refs []model.SourceRef) []*agentrpc.Source {
	if len(refs) == 0 {
		return nil
	}
	sources := make([]*agentrpc.Source, 0, len(refs))
	for _, ref := range refs {
		sources = append(sources, &agentrpc.Source{
			ArticleID:  ref.ArticleID,
			Title:      ref.Title,
			Snippet:    ref.Snippet,
			Score:      ref.Score,
			ChunkIndex: int32(ref.ChunkIndex),
		})
	}
	return sources
}
