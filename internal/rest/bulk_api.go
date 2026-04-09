package rest

import (
	"net/http"
	"time"

	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/ingest"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterBulkAPI registers bulk ingest endpoints.
func RegisterBulkAPI(router *server.Router, indices *index.IndicesService, ingestSvc *ingest.Service) {
	router.HandleFunc(http.MethodPost, "/_bulk", handleBulk(indices, "", ingestSvc))
	router.HandleFunc(http.MethodPost, "/{index}/_bulk", handleBulkWithIndex(indices, ingestSvc))
}

func handleBulkWithIndex(indices *index.IndicesService, ingestSvc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defaultIndex := server.RouteParam(r, "index")
		handleBulk(indices, defaultIndex, ingestSvc)(w, r)
	}
}

// handleBulk processes a bulk request with the given default index name.
func handleBulk(indices *index.IndicesService, defaultIndex string, ingestSvc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Resolve pipeline from query param once for all actions.
		var pipeline *ingest.Pipeline
		if pipelineID := r.URL.Query().Get("pipeline"); pipelineID != "" && ingestSvc != nil {
			pipeline, _ = ingestSvc.Get(pipelineID)
		}

		actions, err := document.ParseBulkRequest(r.Body, defaultIndex)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse bulk request: "+err.Error())
			return
		}

		hasErrors := false
		items := make([]interface{}, 0, len(actions))

		for _, action := range actions {
			// Apply pipeline to index/create actions (which have a source doc).
			if pipeline != nil && (action.Action == "index" || action.Action == "create") {
				if err := pipeline.Execute(action.Source); err != nil {
					item := bulkErrorItem(action.Action, action.Index, action.ID, "ingest_processor_exception", err.Error())
					items = append(items, item)
					hasErrors = true
					continue
				}
			}

			item := processBulkAction(indices, action)
			items = append(items, item)

			// Check if the item has an error field.
			if m, ok := item.(map[string]interface{}); ok {
				for _, v := range m {
					if inner, ok := v.(map[string]interface{}); ok {
						if _, hasErr := inner["error"]; hasErr {
							hasErrors = true
						}
					}
				}
			}
		}

		took := time.Since(start).Milliseconds()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"took":   took,
			"errors": hasErrors,
			"items":  items,
		})
	}
}

// processBulkAction executes a single bulk action and returns its response item.
func processBulkAction(indices *index.IndicesService, action document.BulkAction) interface{} {
	indexName := action.Index

	switch action.Action {
	case "index", "create":
		if err := ensureIndex(indices, indexName); err != nil {
			return bulkErrorItem(action.Action, indexName, action.ID, "internal_error", err.Error())
		}

		engine, _ := indices.Get(indexName)
		doc := document.New(action.ID, indexName, action.Source)
		result, err := engine.Index(doc)
		if err != nil {
			return bulkErrorItem(action.Action, indexName, action.ID, "internal_error", err.Error())
		}
		return map[string]interface{}{
			action.Action: map[string]interface{}{
				"_index":  indexName,
				"_id":     result.ID,
				"_version": result.Version,
				"result":  result.Result,
				"status":  201,
			},
		}

	case "update":
		engine, ok := indices.Get(indexName)
		if !ok {
			return bulkErrorItem("update", indexName, action.ID, "index_not_found_exception",
				"no such index ["+indexName+"]")
		}
		result, err := engine.Update(action.ID, action.Source)
		if err != nil {
			return bulkErrorItem("update", indexName, action.ID, "document_missing_exception", err.Error())
		}
		return map[string]interface{}{
			"update": map[string]interface{}{
				"_index":   indexName,
				"_id":      result.ID,
				"_version": result.Version,
				"result":   result.Result,
				"status":   200,
			},
		}

	case "delete":
		engine, ok := indices.Get(indexName)
		if !ok {
			// If index does not exist, try creating it (or just report not found).
			_ = indices.Create(indexName, mapping.NewIndexMapping())
			engine, _ = indices.Get(indexName)
		}
		result, err := engine.Delete(action.ID)
		if err != nil {
			return bulkErrorItem("delete", indexName, action.ID, "internal_error", err.Error())
		}
		status := 200
		resultStr := "deleted"
		if !result.Found {
			status = 404
			resultStr = "not_found"
		}
		return map[string]interface{}{
			"delete": map[string]interface{}{
				"_index": indexName,
				"_id":    result.ID,
				"result": resultStr,
				"status": status,
			},
		}

	default:
		return bulkErrorItem(action.Action, indexName, action.ID, "action_request_validation_exception",
			"unknown action: "+action.Action)
	}
}

func bulkErrorItem(action, indexName, id, errType, reason string) interface{} {
	return map[string]interface{}{
		action: map[string]interface{}{
			"_index": indexName,
			"_id":    id,
			"status": 500,
			"error": map[string]interface{}{
				"type":   errType,
				"reason": reason,
			},
		},
	}
}
