package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/blugelabs/bluge"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
	"github.com/odysseythink/Elastigo/internal/snapshot"
)

// RegisterSnapshotAPI registers the snapshot and repository endpoints.
func RegisterSnapshotAPI(router *server.Router, indices *index.IndicesService, repoSvc *snapshot.RepositoryService) {
	// PUT /_snapshot/{repo} — register a repository
	router.HandleFunc(http.MethodPut, "/_snapshot/{repo}", func(w http.ResponseWriter, r *http.Request) {
		repoName := server.RouteParam(r, "repo")

		var body struct {
			Type     string                 `json:"type"`
			Settings map[string]interface{} `json:"settings"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request: "+err.Error())
			return
		}

		if body.Settings == nil {
			body.Settings = make(map[string]interface{})
		}

		if err := repoSvc.Register(repoName, body.Type, body.Settings); err != nil {
			WriteError(w, http.StatusInternalServerError, "repository_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	})

	// GET /_snapshot/{repo} — get repository info
	router.HandleFunc(http.MethodGet, "/_snapshot/{repo}", func(w http.ResponseWriter, r *http.Request) {
		repoName := server.RouteParam(r, "repo")

		if repoName == "_all" || repoName == "" {
			repos := repoSvc.List()
			result := make(map[string]interface{}, len(repos))
			for name, repo := range repos {
				result[name] = map[string]interface{}{
					"type":     repo.Type,
					"settings": map[string]interface{}{"location": repo.Location},
				}
			}
			WriteJSON(w, http.StatusOK, result)
			return
		}

		repo, ok := repoSvc.Get(repoName)
		if !ok {
			WriteError(w, http.StatusNotFound, "repository_missing_exception", fmt.Sprintf("[%s] missing", repoName))
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			repoName: map[string]interface{}{
				"type":     repo.Type,
				"settings": map[string]interface{}{"location": repo.Location},
			},
		})
	})

	// DELETE /_snapshot/{repo} — delete a repository
	router.HandleFunc(http.MethodDelete, "/_snapshot/{repo}", func(w http.ResponseWriter, r *http.Request) {
		repoName := server.RouteParam(r, "repo")
		if !repoSvc.Delete(repoName) {
			WriteError(w, http.StatusNotFound, "repository_missing_exception", fmt.Sprintf("[%s] missing", repoName))
			return
		}
		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	})

	// PUT /_snapshot/{repo}/{snapshot} — create a snapshot
	router.HandleFunc(http.MethodPut, "/_snapshot/{repo}/{snapshot}", func(w http.ResponseWriter, r *http.Request) {
		repoName := server.RouteParam(r, "repo")
		snapshotName := server.RouteParam(r, "snapshot")

		repo, ok := repoSvc.Get(repoName)
		if !ok {
			WriteError(w, http.StatusNotFound, "repository_missing_exception", fmt.Sprintf("[%s] missing", repoName))
			return
		}

		// Parse optional body to get index list.
		var body struct {
			Indices []string `json:"indices"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		// If no indices specified, snapshot all.
		indexNames := body.Indices
		if len(indexNames) == 0 {
			indexNames = indices.List()
		}

		// Build a getDocsFn that iterates all shards and extracts _source.
		getDocsFn := func(indexName string) ([]map[string]interface{}, error) {
			engine, ok := indices.Get(indexName)
			if !ok {
				return nil, fmt.Errorf("index [%s] not found", indexName)
			}

			var docs []map[string]interface{}
			for _, shard := range engine.Shards() {
				reader, err := shard.Reader()
				if err != nil {
					return nil, fmt.Errorf("get reader for shard: %w", err)
				}

				req := bluge.NewTopNSearch(100000, bluge.NewMatchAllQuery())
				iter, err := reader.Search(context.Background(), req)
				if err != nil {
					_ = reader.Close()
					return nil, fmt.Errorf("search shard: %w", err)
				}

				match, err := iter.Next()
				for err == nil && match != nil {
					var source map[string]interface{}
					visitErr := reader.VisitStoredFields(match.Number, func(field string, value []byte) bool {
						if field == "_source" {
							_ = json.Unmarshal(value, &source)
						}
						return true
					})
					if visitErr == nil && source != nil {
						docs = append(docs, source)
					}
					match, err = iter.Next()
				}
				_ = reader.Close()
				if err != nil {
					return nil, fmt.Errorf("iterate shard: %w", err)
				}
			}
			return docs, nil
		}

		info, err := snapshot.CreateSnapshot(repo, snapshotName, indexNames, getDocsFn)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "snapshot_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"accepted": true,
			"snapshot": info,
		})
	})

	// GET /_snapshot/{repo}/{snapshot} — get snapshot info
	router.HandleFunc(http.MethodGet, "/_snapshot/{repo}/{snapshot}", func(w http.ResponseWriter, r *http.Request) {
		repoName := server.RouteParam(r, "repo")
		snapshotName := server.RouteParam(r, "snapshot")

		repo, ok := repoSvc.Get(repoName)
		if !ok {
			WriteError(w, http.StatusNotFound, "repository_missing_exception", fmt.Sprintf("[%s] missing", repoName))
			return
		}

		info, err := snapshot.GetSnapshot(repo, snapshotName)
		if err != nil {
			WriteError(w, http.StatusNotFound, "snapshot_missing_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"snapshots": []interface{}{info},
		})
	})
}
