package rest

import (
	"bufio"
	"encoding/json"
	"net/http"
	"time"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/scroll"
	"github.com/odysseythink/Elastigo/internal/search"
	"github.com/odysseythink/Elastigo/internal/search/agg"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterMSearchAPI registers the _msearch endpoints.
func RegisterMSearchAPI(router *server.Router, indices *index.IndicesService, scrollStore *scroll.Store) {
	router.HandleFunc(http.MethodPost, "/_msearch", handleMSearch(indices, "", scrollStore))
	router.HandleFunc(http.MethodPost, "/{index}/_msearch", handleMSearchWithIndex(indices, scrollStore))
	router.HandleFunc(http.MethodGet, "/_msearch", handleMSearch(indices, "", scrollStore))
	router.HandleFunc(http.MethodGet, "/{index}/_msearch", handleMSearchWithIndex(indices, scrollStore))
}

func handleMSearchWithIndex(indices *index.IndicesService, scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		handleMSearch(indices, indexName, scrollStore)(w, r)
	}
}

func handleMSearch(indices *index.IndicesService, defaultIndex string, scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Parse NDJSON: alternating header/body lines.
		type searchRequest struct {
			indexName string
			body      map[string]interface{}
		}

		var requests []searchRequest

		scanner := bufio.NewScanner(r.Body)
		isHeader := true
		var currentHeader map[string]interface{}

		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			var lineMap map[string]interface{}
			if err := json.Unmarshal([]byte(line), &lineMap); err != nil {
				WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse NDJSON line: "+err.Error())
				return
			}

			if isHeader {
				currentHeader = lineMap
				isHeader = false
			} else {
				// Determine index name from header or default.
				indexName := defaultIndex
				if v, ok := currentHeader["index"]; ok {
					if s, ok := v.(string); ok && s != "" {
						indexName = s
					}
				}
				requests = append(requests, searchRequest{
					indexName: indexName,
					body:      lineMap,
				})
				isHeader = true
				currentHeader = nil
			}
		}

		// Execute each search and collect responses.
		var responses []interface{}

		for _, req := range requests {
			result, statusCode, errResp := executeMSearchRequest(indices, req.indexName, req.body)
			if errResp != nil {
				responses = append(responses, errResp)
			} else {
				_ = statusCode
				responses = append(responses, result)
			}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"responses": responses,
		})
	}
}

// executeMSearchRequest runs a single search request from an _msearch batch.
// Returns the search result, HTTP status, or an error response object.
func executeMSearchRequest(indices *index.IndicesService, indexName string, body map[string]interface{}) (*search.SearchResult, int, map[string]interface{}) {
	start := time.Now()

	// Parse from/size.
	from := 0
	size := 10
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

	// Parse query.
	var q search.Query
	q = &search.MatchAllQuery{}
	if queryRaw, ok := body["query"]; ok {
		if queryMap, ok := queryRaw.(map[string]interface{}); ok {
			parsed, err := search.ParseQuery(queryMap)
			if err != nil {
				return nil, http.StatusBadRequest, map[string]interface{}{
					"error": map[string]interface{}{
						"type":   "parse_exception",
						"reason": err.Error(),
					},
					"status": http.StatusBadRequest,
				}
			}
			q = parsed
		}
	}

	// Parse aggregations.
	var aggregations []agg.NamedAgg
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
				return nil, http.StatusBadRequest, map[string]interface{}{
					"error": map[string]interface{}{
						"type":   "parse_exception",
						"reason": err.Error(),
					},
					"status": http.StatusBadRequest,
				}
			}
			aggregations = parsed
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
			return nil, http.StatusNotFound, map[string]interface{}{
				"error": map[string]interface{}{
					"type":   "index_not_found_exception",
					"reason": "no such index [" + indexName + "]",
				},
				"status": http.StatusNotFound,
			}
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

	// Execute search on each sharded index.
	var allHits []search.Hit
	var totalCount int64

	for _, target := range targetIndices {
		hits, total, err := searchShardedIndex(target.si, target.name, q, from, size, aggregations)
		if err != nil {
			return nil, http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]interface{}{
					"type":   "search_phase_execution_exception",
					"reason": err.Error(),
				},
				"status": http.StatusInternalServerError,
			}
		}
		allHits = append(allHits, hits...)
		totalCount += total
	}

	// Apply from/size across combined results.
	if from > len(allHits) {
		allHits = nil
	} else {
		allHits = allHits[from:]
	}
	if size < len(allHits) {
		allHits = allHits[:size]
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

	return result, http.StatusOK, nil
}
