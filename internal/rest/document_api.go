package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/ingest"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterDocumentAPI registers document CRUD endpoints.
// Route order matters: more specific patterns must come before less specific ones.
func RegisterDocumentAPI(router *server.Router, indices *index.IndicesService, ingestSvc *ingest.Service) {
	// PUT /{index}/_doc/{id}
	router.HandleFunc(http.MethodPut, "/{index}/_doc/{id}", handleIndexDocWithID(indices, ingestSvc))
	// POST /{index}/_doc — auto-ID
	router.HandleFunc(http.MethodPost, "/{index}/_doc", handleIndexDoc(indices, ingestSvc))
	// GET /{index}/_doc/{id}
	router.HandleFunc(http.MethodGet, "/{index}/_doc/{id}", handleGetDoc(indices))
	// DELETE /{index}/_doc/{id}
	router.HandleFunc(http.MethodDelete, "/{index}/_doc/{id}", handleDeleteDoc(indices))
}

// ensureIndex auto-creates an index with dynamic mapping if it doesn't exist.
func ensureIndex(indices *index.IndicesService, indexName string) error {
	if indices.Exists(indexName) {
		return nil
	}
	return indices.Create(indexName, mapping.NewIndexMapping())
}

// handleIndexDocWithID handles PUT /{index}/_doc/{id}.
func handleIndexDocWithID(indices *index.IndicesService, ingestSvc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		id := server.RouteParam(r, "id")

		var source map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&source); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		if pipelineID := r.URL.Query().Get("pipeline"); pipelineID != "" && ingestSvc != nil {
			if p, ok := ingestSvc.Get(pipelineID); ok {
				if err := p.Execute(source); err != nil {
					WriteError(w, http.StatusInternalServerError, "ingest_processor_exception", err.Error())
					return
				}
			}
		}

		if err := ensureIndex(indices, indexName); err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		engine, _ := indices.Get(indexName)
		doc := document.New(id, indexName, source)
		result, err := engine.Index(doc)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		status := http.StatusCreated
		if result.Result == "updated" {
			status = http.StatusOK
		}
		WriteJSON(w, status, map[string]interface{}{
			"_index":   indexName,
			"_id":      result.ID,
			"_version": result.Version,
			"result":   result.Result,
		})
	}
}

// handleIndexDoc handles POST /{index}/_doc (auto-generated ID).
func handleIndexDoc(indices *index.IndicesService, ingestSvc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		var source map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&source); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		if pipelineID := r.URL.Query().Get("pipeline"); pipelineID != "" && ingestSvc != nil {
			if p, ok := ingestSvc.Get(pipelineID); ok {
				if err := p.Execute(source); err != nil {
					WriteError(w, http.StatusInternalServerError, "ingest_processor_exception", err.Error())
					return
				}
			}
		}

		if err := ensureIndex(indices, indexName); err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		engine, _ := indices.Get(indexName)
		doc := document.New("", indexName, source)
		result, err := engine.Index(doc)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		WriteJSON(w, http.StatusCreated, map[string]interface{}{
			"_index":   indexName,
			"_id":      result.ID,
			"_version": result.Version,
			"result":   result.Result,
		})
	}
}

// handleGetDoc handles GET /{index}/_doc/{id}.
func handleGetDoc(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		id := server.RouteParam(r, "id")

		engine, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		doc, err := engine.Get(id)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		if doc == nil {
			WriteJSON(w, http.StatusNotFound, map[string]interface{}{
				"_index": indexName,
				"_id":    id,
				"found":  false,
			})
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"_index":   indexName,
			"_id":      doc.ID,
			"_version": doc.Version,
			"found":    true,
			"_source":  doc.Source,
		})
	}
}

// handleDeleteDoc handles DELETE /{index}/_doc/{id}.
func handleDeleteDoc(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		id := server.RouteParam(r, "id")

		engine, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		result, err := engine.Delete(id)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		status := http.StatusOK
		resultStr := "deleted"
		if !result.Found {
			status = http.StatusNotFound
			resultStr = "not_found"
		}

		WriteJSON(w, status, map[string]interface{}{
			"_index":  indexName,
			"_id":     id,
			"result":  resultStr,
			"_shards": map[string]interface{}{"total": 1, "successful": 1, "failed": 0},
		})
	}
}
