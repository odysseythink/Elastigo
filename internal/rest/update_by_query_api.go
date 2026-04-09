package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/blugelabs/bluge"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/search"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterUpdateByQueryAPI registers the _update_by_query endpoint.
func RegisterUpdateByQueryAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodPost, "/{index}/_update_by_query", handleUpdateByQuery(indices))
}

// handleUpdateByQuery handles POST /{index}/_update_by_query.
func handleUpdateByQuery(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		indexName := server.RouteParam(r, "index")

		si, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		// Parse query.
		var q search.Query = &search.MatchAllQuery{}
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

		// Parse script params.
		params := make(map[string]interface{})
		if scriptRaw, ok := body["script"]; ok {
			if scriptMap, ok := scriptRaw.(map[string]interface{}); ok {
				if paramsRaw, ok := scriptMap["params"]; ok {
					if paramsMap, ok := paramsRaw.(map[string]interface{}); ok {
						params = paramsMap
					}
				}
			}
		}

		// Execute query to find matching doc IDs across all shards.
		blugeQuery, err := q.ToBluge()
		if err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		// Collect all matching doc IDs first (before any update that would change the index).
		var docIDs []string
		for _, shard := range si.Shards() {
			reader, err := shard.Reader()
			if err != nil {
				WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
				return
			}

			req := bluge.NewTopNSearch(10_000_000, blugeQuery).WithStandardAggregations()
			iter, err := reader.Search(context.Background(), req)
			if err != nil {
				reader.Close()
				WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
				return
			}

			shardErr := false
			for {
				match, err := iter.Next()
				if err != nil {
					reader.Close()
					WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
					shardErr = true
					break
				}
				if match == nil {
					break
				}
				doc, err := extractDocFromMatch(reader, match)
				if err != nil || doc == nil {
					continue
				}
				docIDs = append(docIDs, doc.ID)
			}
			reader.Close()
			if shardErr {
				return
			}
		}

		// Update each matching document.
		total := len(docIDs)
		updated := 0
		for _, id := range docIDs {
			if _, err := si.Update(id, params); err == nil {
				updated++
			}
		}

		took := time.Since(start).Milliseconds()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"took":    took,
			"total":   total,
			"updated": updated,
		})
	}
}
