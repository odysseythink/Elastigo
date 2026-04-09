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

// RegisterDeleteByQueryAPI registers the _delete_by_query endpoint.
func RegisterDeleteByQueryAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodPost, "/{index}/_delete_by_query", handleDeleteByQuery(indices))
}

// handleDeleteByQuery handles POST /{index}/_delete_by_query.
func handleDeleteByQuery(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		indexName := server.RouteParam(r, "index")

		si, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		// Parse optional body for query.
		var q search.Query = &search.MatchAllQuery{}
		if r.ContentLength != 0 || r.Method == http.MethodPost {
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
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
		}

		blugeQuery, err := q.ToBluge()
		if err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		// Collect all matching doc IDs first (before any delete that would change the index).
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

		// Delete each matching document.
		total := len(docIDs)
		deleted := 0
		for _, id := range docIDs {
			if result, err := si.Delete(id); err == nil && result.Found {
				deleted++
			}
		}

		took := time.Since(start).Milliseconds()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"took":    took,
			"total":   total,
			"deleted": deleted,
		})
	}
}
