package rest

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/blugelabs/bluge"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/search"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterCountAPI registers _count endpoints.
func RegisterCountAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodGet, "/_count", handleCount(indices, ""))
	router.HandleFunc(http.MethodPost, "/_count", handleCount(indices, ""))
	router.HandleFunc(http.MethodGet, "/{index}/_count", handleCountWithIndex(indices))
	router.HandleFunc(http.MethodPost, "/{index}/_count", handleCountWithIndex(indices))
}

func handleCountWithIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		handleCount(indices, indexName)(w, r)
	}
}

func handleCount(indices *index.IndicesService, indexName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Parse request body for optional query.
		var body map[string]interface{}
		if r.ContentLength != 0 || r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}

		// Parse query (default match_all).
		var q search.Query
		q = &search.MatchAllQuery{}
		if body != nil {
			if queryRaw, ok := body["query"]; ok {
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

		// Collect target sharded indices.
		var targetIndices []*index.ShardedIndex

		if indexName != "" {
			si, ok := indices.Get(indexName)
			if !ok {
				WriteError(w, http.StatusNotFound, "index_not_found_exception",
					"no such index ["+indexName+"]")
				return
			}
			targetIndices = append(targetIndices, si)
		} else {
			for _, name := range indices.List() {
				si, ok := indices.Get(name)
				if !ok {
					continue
				}
				targetIndices = append(targetIndices, si)
			}
		}

		// Count across all sharded indices.
		var totalCount uint64
		for _, si := range targetIndices {
			for _, shard := range si.Shards() {
				cnt, err := countEngine(shard, q)
				if err != nil {
					WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
					return
				}
				totalCount += cnt
			}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"count": totalCount,
			"_shards": map[string]interface{}{
				"total":      1,
				"successful": 1,
				"skipped":    0,
				"failed":     0,
			},
		})
	}
}

// countEngine counts matching documents in a single BlugeEngine.
func countEngine(engine *index.BlugeEngine, q search.Query) (uint64, error) {
	blugeQuery, err := q.ToBluge()
	if err != nil {
		return 0, err
	}

	reader, err := engine.Reader()
	if err != nil {
		return 0, err
	}
	defer reader.Close()

	req := bluge.NewTopNSearch(0, blugeQuery).WithStandardAggregations()
	iter, err := reader.Search(context.Background(), req)
	if err != nil {
		return 0, err
	}

	// Drain iterator so aggregations are fully computed.
	for {
		match, err := iter.Next()
		if err != nil {
			return 0, err
		}
		if match == nil {
			break
		}
	}

	return iter.Aggregations().Count(), nil
}
