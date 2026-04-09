package search

type SearchResult struct {
	Took         int64                  `json:"took"`
	TimedOut     bool                   `json:"timed_out"`
	Shards       ShardInfo              `json:"_shards"`
	Hits         HitsResult             `json:"hits"`
	Aggregations map[string]interface{} `json:"aggregations,omitempty"`
	ScrollID     string                 `json:"_scroll_id,omitempty"`
}

type ShardInfo struct {
	Total      int `json:"total"`
	Successful int `json:"successful"`
	Skipped    int `json:"skipped"`
	Failed     int `json:"failed"`
}

type HitsResult struct {
	Total    TotalHits `json:"total"`
	MaxScore *float64  `json:"max_score"`
	Hits     []Hit     `json:"hits"`
}

type TotalHits struct {
	Value    int64  `json:"value"`
	Relation string `json:"relation"`
}

type Hit struct {
	Index     string                 `json:"_index"`
	ID        string                 `json:"_id"`
	Score     *float64               `json:"_score"`
	Source    map[string]interface{} `json:"_source"`
	Highlight map[string][]string    `json:"highlight,omitempty"`
}

func NewSearchResult(took int64, hits []Hit, total int64) *SearchResult {
	var maxScore *float64
	if len(hits) > 0 && hits[0].Score != nil {
		maxScore = hits[0].Score
	}
	return &SearchResult{
		Took:     took,
		TimedOut: false,
		Shards:   ShardInfo{Total: 1, Successful: 1},
		Hits: HitsResult{
			Total:    TotalHits{Value: total, Relation: "eq"},
			MaxScore: maxScore,
			Hits:     hits,
		},
	}
}
