package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/ingest"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterIngestAPI registers the _ingest/pipeline CRUD endpoints.
func RegisterIngestAPI(router *server.Router, svc *ingest.Service) {
	// PUT /_ingest/pipeline/{id}
	router.HandleFunc(http.MethodPut, "/_ingest/pipeline/{id}", handlePutPipeline(svc))
	// GET /_ingest/pipeline/{id}
	router.HandleFunc(http.MethodGet, "/_ingest/pipeline/{id}", handleGetPipeline(svc))
	// DELETE /_ingest/pipeline/{id}
	router.HandleFunc(http.MethodDelete, "/_ingest/pipeline/{id}", handleDeletePipeline(svc))
	// GET /_ingest/pipeline  — list all
	router.HandleFunc(http.MethodGet, "/_ingest/pipeline", handleListPipelines(svc))
}

func handlePutPipeline(svc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		var raw map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		if err := svc.Put(id, raw); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}

func handleGetPipeline(svc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		p, ok := svc.Get(id)
		if !ok {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception",
				"pipeline ["+id+"] is missing")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			id: pipelineInfo(p),
		})
	}
}

func handleDeletePipeline(svc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		if !svc.Delete(id) {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception",
				"pipeline ["+id+"] is missing")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}

func handleListPipelines(svc *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		all := svc.List()
		result := make(map[string]interface{}, len(all))
		for id, p := range all {
			result[id] = pipelineInfo(p)
		}
		WriteJSON(w, http.StatusOK, result)
	}
}

// pipelineInfo converts a Pipeline to a JSON-serialisable representation.
func pipelineInfo(p *ingest.Pipeline) map[string]interface{} {
	return map[string]interface{}{
		"description": p.Description,
	}
}
