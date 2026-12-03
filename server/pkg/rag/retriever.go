package rag

import (
	"Noviterra/server/pkg/chunkstore"
	"Noviterra/server/pkg/repo"
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetrieverConfig struct {
	TopK              int
	VectorCandidates  int     // 向量检索取的候选切片个数
	LexicalCandidates int     // 关键词检索取的候选切片个数
	MinScore          float64 // 最终分数的最低要求
	MaxPerArticle     int     // 同一篇文章最多贡献的切片数量
	SnippetRunes      int     //预览文本最多截取的rune个数
}

// withDefaults 给配置补默认值
func (c RetrieverConfig) withDefaults() RetrieverConfig {
	if c.TopK <= 0 {
		c.TopK = 4
	}
	if c.VectorCandidates <= 0 {
		c.VectorCandidates = c.TopK * 6
	}
	if c.LexicalCandidates <= 0 {
		c.LexicalCandidates = 40
	}
	if c.MaxPerArticle <= 0 {
		c.MaxPerArticle = 2
	}
	if c.MinScore <= 0 {
		c.MinScore = 0.15
	}
	if c.SnippetRunes <= 0 {
		c.SnippetRunes = 160
	}
	return c
}

type Source struct {
	ArticleID  int64
	Title      string
	Content    string
	Snippet    string
	Score      float64
	ChunkIndex int
}

// Retriever 混合检索：向量召回（Qdrant） + 关键词召回（MySQL）+ 词面重排
// 任何一侧故障自动降级 不中断问答链路
type Retriever struct {
	agentRepository *repo.AgentRepository
	chunkStore      chunkstore.VectorStore // 注入接口
	embedder        Embedder
	chunker         Chunker
	score           Score
	cfg             RetrieverConfig
}

func NewRetriever(
	agentRepository *repo.AgentRepository,
	chunkStore chunkstore.VectorStore,
	embedder Embedder,
	chunker Chunker,
	score Score,
	cfg RetrieverConfig,
) *Retriever {
	return &Retriever{
		agentRepository: agentRepository,
		chunkStore:      chunkStore,
		embedder:        embedder,
		chunker:         chunker,
		score:           score,
		cfg:             cfg.withDefaults(),
	}
}

// Retrieve 根据问题检索资料
func (r *Retriever) Retrieve(ctx context.Context, query string) ([]Source, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	cfg := r.cfg

	candidates := make(map[int64]*Source)

	// 向量召回 把问题向量化之后再内存索引里做余弦检查
	if r.embedder != nil && r.chunkStore != nil {
		vectors, err := r.embedder.Embed(ctx, []string{query})
		switch {
		case err != nil:
			logx.WithContext(ctx).Errorf("问题向量化失败，降级为关键词检索：%w", err)
		case len(vectors) == 1 && len(vectors[0]) > 0:
			hits, err := r.chunkStore.Search(ctx, vectors[0], cfg.TopK)
			if err != nil {
				logx.WithContext(ctx).Errorf("向量库检索失败，降级为关键词检索：%w", err)
			}
			for _, hit := range hits {
				candidates[hit.ID] = &Source{
					ArticleID:  hit.SourceID,
					Title:      hit.Title,
					Content:    hit.Content,
					Snippet:    r.chunker.Snippet(hit.Content, cfg.SnippetRunes),
					Score:      hit.Score,
					ChunkIndex: hit.ChunkIndex,
				}
			}
		}
	}

	// 关键词召回
	keywords := r.score.KeyWords(query, 6)
	if len(keywords) > 0 {
		rows, err := r.agentRepository.SearchChunksLexical(ctx, keywords, cfg.LexicalCandidates)
		if err != nil {
			logx.WithContext(ctx).Errorf("知识库关键词召回失败：%w", err)
		}
		for _, row := range rows {
			if _, ok := candidates[row.ID]; ok {
				continue
			}
			candidates[row.ID] = &Source{
				ArticleID:  row.SourceID,
				Title:      row.Title,
				Content:    row.Content,
				Snippet:    r.chunker.Snippet(row.Content, cfg.SnippetRunes),
				Score:      0,
				ChunkIndex: row.ChunkIndex,
			}
		}
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// 混合进行打分
	queryTokens := r.score.tokenize(query)
	ranked := make([]Source, 0, len(candidates))
	for _, source := range candidates {
		lexical := r.score.overlap(queryTokens, r.score.tokenize(source.Title+""+source.Content))
		var score float64
		switch {
		case source.Score > 0 && lexical > 0:
			score = source.Score*0.75 + lexical*0.25
		case source.Score > 0:
			score = source.Score
		default:
			score = lexical * 0.6
		}
		if score < cfg.MinScore {
			continue
		}
		item := *source
		item.Score = score
		ranked = append(ranked, item)
	}

	if len(ranked) == 0 {
		return nil, nil
	}

	// 排序+去重  去重后续适配在dataDeduplication.go中
	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].Score > ranked[j].Score
	})
	perArticle := make(map[int64]int, cfg.TopK)
	results := make([]Source, 0, cfg.TopK)
	seen := make(map[string]struct{}, cfg.TopK)
	for _, item := range ranked {
		if len(results) >= cfg.TopK {
			break
		}
		if perArticle[item.ArticleID] >= cfg.MaxPerArticle {
			continue
		}
		fingerprint := fmt.Sprintf("%d:%s", item.ArticleID, r.chunker.Snippet(item.Content, 60))
		if _, ok := seen[fingerprint]; ok {
			continue
		}
		seen[fingerprint] = struct{}{}
		perArticle[item.ArticleID]++
		results = append(results, item)
	}

	return results, nil
}
