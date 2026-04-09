package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/blugelabs/bluge"
	bluge_search "github.com/blugelabs/bluge/search"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/scroll"
	"github.com/odysseythink/Elastigo/internal/search"
	"github.com/odysseythink/Elastigo/internal/search/agg"
	"github.com/odysseythink/Elastigo/internal/server"
	"github.com/odysseythink/Elastigo/internal/vector"
)

// RegisterSearchAPI registers search endpoints.
func RegisterSearchAPI(router *server.Router, indices *index.IndicesService, scrollStore *scroll.Store) {
	router.HandleFunc(http.MethodGet, "/_search", handleSearch(indices, "", scrollStore))
	router.HandleFunc(http.MethodPost, "/_search", handleSearch(indices, "", scrollStore))
	router.HandleFunc(http.MethodGet, "/{index}/_search", handleSearchWithIndex(indices, scrollStore))
	router.HandleFunc(http.MethodPost, "/{index}/_search", handleSearchWithIndex(indices, scrollStore))
}

func handleSearchWithIndex(indices *index.IndicesService, scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		handleSearch(indices, indexName, scrollStore)(w, r)
	}
}

func handleSearch(indices *index.IndicesService, indexName string, scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Parse request body.
		var body map[string]interface{}
		if r.ContentLength != 0 || r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}

		// Determine from/size.
		from := 0
		size := 10
		if body != nil {
			if v, ok := body["from"]; ok {
				if f, ok := toInt(v); ok {
					from = f
				}
			}
			if v, ok := body["size"]; ok {
				if s, ok := toInt(v); ok {
					size = s
				}
			}
		}
		if qFrom := r.URL.Query().Get("from"); qFrom != "" {
			if f, err := strconv.Atoi(qFrom); err == nil {
				from = f
			}
		}
		if qSize := r.URL.Query().Get("size"); qSize != "" {
			if s, err := strconv.Atoi(qSize); err == nil {
				size = s
			}
		}

		// Check for scroll parameter.
		scrollParam := r.URL.Query().Get("scroll")
		if scrollParam == "" && body != nil {
			if v, ok := body["scroll"]; ok {
				if s, ok := v.(string); ok {
					scrollParam = s
				}
			}
		}

		// Parse query.
		var q search.Query
		q = &search.MatchAllQuery{}
		hasExplicitQuery := false
		var queryRawForHL interface{}
		if body != nil {
			if queryRaw, ok := body["query"]; ok {
				hasExplicitQuery = true
				queryRawForHL = queryRaw
				if queryMap, ok := queryRaw.(map[string]interface{}); ok {
					parsed, err := search.ParseQuery(queryMap)
					if err != nil {
						WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
						return
					}
					q = parsed
				}
			}
		}

		// Parse top-level knn section (separate from query DSL).
		var knnCfg *search.KnnConfig
		if body != nil {
			if knnRaw, ok := body["knn"]; ok {
				if knnMap, ok := knnRaw.(map[string]interface{}); ok {
					cfg, err := search.ParseKnnConfig(knnMap)
					if err != nil {
						WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
						return
					}
					knnCfg = cfg
				}
			}
		}
		_ = hasExplicitQuery

		// Parse highlight config.
		var hlConfig *search.HighlightConfig
		var hlQueryTerms []string
		if body != nil {
			if hlRaw, ok := body["highlight"]; ok {
				if hlMap, ok := hlRaw.(map[string]interface{}); ok {
					hlConfig = search.ParseHighlight(hlMap)
					if hlConfig != nil {
						hlQueryTerms = search.ExtractQueryTerms(queryRawForHL)
					}
				}
			}
		}

		// Parse aggregations.
		var aggregations []agg.NamedAgg
		if body != nil {
			var aggsRaw interface{}
			var found bool
			if v, ok := body["aggs"]; ok {
				aggsRaw = v
				found = true
			} else if v, ok := body["aggregations"]; ok {
				aggsRaw = v
				found = true
			}
			if found {
				if aggsMap, ok := aggsRaw.(map[string]interface{}); ok {
					parsed, err := agg.ParseAggregations(aggsMap)
					if err != nil {
						WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
						return
					}
					aggregations = parsed
				}
			}
		}

		// Parse _source filtering.
		includeSource := true
		if body != nil {
			if srcRaw, ok := body["_source"]; ok {
				if srcBool, ok := srcRaw.(bool); ok && !srcBool {
					includeSource = false
				}
			}
		}

		// Collect target indices.
		var targetIndices []struct {
			name string
			si   *index.ShardedIndex
		}

		if indexName != "" {
			si, ok := indices.Get(indexName)
			if !ok {
				WriteError(w, http.StatusNotFound, "index_not_found_exception",
					"no such index ["+indexName+"]")
				return
			}
			targetIndices = append(targetIndices, struct {
				name string
				si   *index.ShardedIndex
			}{indexName, si})
		} else {
			for _, name := range indices.List() {
				si, ok := indices.Get(name)
				if !ok {
					continue
				}
				targetIndices = append(targetIndices, struct {
					name string
					si   *index.ShardedIndex
				}{name, si})
			}
		}

		// When scroll mode is requested we need ALL hits, not just top N.
		fetchSize := size
		fetchFrom := from
		if scrollParam != "" {
			fetchSize = 10_000_000
			fetchFrom = 0
		}

		// Execute search on each sharded index.
		var allHits []search.Hit
		var totalCount int64

		// Determine whether to run a text query search.
		// If only knn is present (no explicit query), skip the Bluge search.
		runTextSearch := knnCfg == nil || hasExplicitQuery
		if runTextSearch {
			for _, target := range targetIndices {
				hits, total, err := searchShardedIndex(target.si, target.name, q, fetchFrom, fetchSize, aggregations)
				if err != nil {
					WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
					return
				}
				allHits = append(allHits, hits...)
				totalCount += total
			}
		}

		// Execute kNN search if requested.
		if knnCfg != nil {
			var knnHits []search.Hit
			for _, target := range targetIndices {
				results := target.si.SearchKNN(knnCfg.Field, knnCfg.QueryVector, knnCfg.K)
				for _, res := range results {
					doc, err := target.si.Get(res.DocID)
					var src map[string]interface{}
					if err == nil && doc != nil {
						src = doc.Source
					}
					score := float64(res.Score)
					knnHits = append(knnHits, search.Hit{
						Index:  target.name,
						ID:     res.DocID,
						Score:  &score,
						Source: src,
					})
				}
			}
			if hasExplicitQuery {
				// Merge text + vector hits, interleave by score descending.
				allHits = mergeHitsByScore(allHits, knnHits)
				totalCount = int64(len(allHits))
			} else {
				allHits = knnHits
				totalCount = int64(len(allHits))
			}
		}

		// Handle scroll mode: create context and return first batch.
		if scrollParam != "" && scrollStore != nil {
			ttl, err := parseScrollDuration(scrollParam)
			if err != nil || ttl == 0 {
				ttl = time.Minute
			}

			// Apply _source filtering to all hits.
			if !includeSource {
				for i := range allHits {
					allHits[i].Source = nil
				}
			}

			scrollID := scrollStore.Create(allHits, size, ttl)
			ctx, _ := scrollStore.Get(scrollID)

			var firstBatch []search.Hit
			if ctx != nil {
				firstBatch = ctx.NextBatch()
			}

			took := time.Since(start).Milliseconds()
			result := search.NewSearchResult(took, firstBatch, totalCount)
			result.ScrollID = scrollID

			if len(aggregations) > 0 {
				aggResults := make(map[string]interface{}, len(aggregations))
				for _, namedAgg := range aggregations {
					aggResults[namedAgg.Name] = namedAgg.Result()
				}
				result.Aggregations = aggResults
			}

			WriteJSON(w, http.StatusOK, result)
			return
		}

		// Apply from/size across combined results (non-scroll path).
		if from > len(allHits) {
			allHits = nil
		} else {
			allHits = allHits[from:]
		}
		if size < len(allHits) {
			allHits = allHits[:size]
		}

		// Apply highlights before source filtering (need source to generate highlights).
		if hlConfig != nil {
			for i := range allHits {
				hl := search.GenerateHighlights(allHits[i].Source, hlQueryTerms, hlConfig)
				if hl != nil {
					allHits[i].Highlight = hl
				}
			}
		}

		// Apply _source filtering.
		if !includeSource {
			for i := range allHits {
				allHits[i].Source = nil
			}
		}

		took := time.Since(start).Milliseconds()
		result := search.NewSearchResult(took, allHits, totalCount)

		// Collect aggregation results.
		if len(aggregations) > 0 {
			aggResults := make(map[string]interface{}, len(aggregations))
			for _, namedAgg := range aggregations {
				aggResults[namedAgg.Name] = namedAgg.Result()
			}
			result.Aggregations = aggResults
		}

		WriteJSON(w, http.StatusOK, result)
	}
}

// searchShardedIndex executes a query against all shards of a ShardedIndex and returns hits.
// When aggregations are provided, all matching documents are processed for aggregation computation.
func searchShardedIndex(si *index.ShardedIndex, indexName string, q search.Query, from, size int, aggregations []agg.NamedAgg) ([]search.Hit, int64, error) {
	var allHits []search.Hit
	var totalCount int64

	for _, shard := range si.Shards() {
		hits, total, err := searchShard(shard, indexName, q, from, size, aggregations)
		if err != nil {
			return nil, 0, err
		}
		allHits = append(allHits, hits...)
		totalCount += total
	}

	return allHits, totalCount, nil
}

// searchShard executes a query against a single BlugeEngine shard and returns hits.
func searchShard(engine *index.BlugeEngine, indexName string, q search.Query, from, size int, aggregations []agg.NamedAgg) ([]search.Hit, int64, error) {
	blugeQuery, err := q.ToBluge()
	if err != nil {
		return nil, 0, err
	}

	reader, err := engine.Reader()
	if err != nil {
		return nil, 0, err
	}
	defer reader.Close()

	// When aggregations are present we need all matching docs, not just top N.
	limit := from + size
	if len(aggregations) > 0 {
		limit = 10_000_000
	}
	req := bluge.NewTopNSearch(limit, blugeQuery).WithStandardAggregations()
	iter, err := reader.Search(context.Background(), req)
	if err != nil {
		return nil, 0, err
	}

	// Drain all results so aggregations are fully computed.
	var matches []*bluge_search.DocumentMatch
	for {
		match, err := iter.Next()
		if err != nil {
			return nil, 0, err
		}
		if match == nil {
			break
		}
		matches = append(matches, match)
	}

	total := int64(iter.Aggregations().Count())

	var hits []search.Hit
	for _, match := range matches {
		var sourceBytes []byte
		var docID string

		err := reader.VisitStoredFields(match.Number, func(field string, value []byte) bool {
			switch field {
			case "_source":
				sourceBytes = make([]byte, len(value))
				copy(sourceBytes, value)
			case "_id":
				docID = string(value)
			}
			return true
		})
		if err != nil {
			continue
		}

		var source map[string]interface{}
		if sourceBytes != nil {
			_ = json.Unmarshal(sourceBytes, &source)
		}

		// Feed each document into the aggregations.
		if source != nil {
			for i := range aggregations {
				aggregations[i].Process(source)
			}
		}

		score := match.Score
		hits = append(hits, search.Hit{
			Index:  indexName,
			ID:     docID,
			Score:  &score,
			Source: source,
		})
	}

	return hits, total, nil
}

// mergeHitsByScore merges two slices of hits and sorts them by descending score.
func mergeHitsByScore(a, b []search.Hit) []search.Hit {
	merged := make([]search.Hit, 0, len(a)+len(b))
	merged = append(merged, a...)
	merged = append(merged, b...)
	sort.Slice(merged, func(i, j int) bool {
		si := 0.0
		sj := 0.0
		if merged[i].Score != nil {
			si = *merged[i].Score
		}
		if merged[j].Score != nil {
			sj = *merged[j].Score
		}
		return si > sj
	})
	return merged
}

// toInt converts a JSON-decoded numeric value to int.
func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}

// vectorResultsToHits is kept for the unused import guard.
var _ = vector.SearchResult{}
