package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/server"
	"github.com/odysseythink/Elastigo/internal/watcher"
)

// RegisterWatcherAPI registers the _watcher endpoints.
func RegisterWatcherAPI(router *server.Router, svc *watcher.Service) {
	// PUT /_watcher/watch/{id}
	router.HandleFunc(http.MethodPut, "/_watcher/watch/{id}", handlePutWatch(svc))
	// GET /_watcher/watch/{id}
	router.HandleFunc(http.MethodGet, "/_watcher/watch/{id}", handleGetWatch(svc))
	// DELETE /_watcher/watch/{id}
	router.HandleFunc(http.MethodDelete, "/_watcher/watch/{id}", handleDeleteWatch(svc))
	// PUT /_watcher/watch/{id}/_activate
	router.HandleFunc(http.MethodPut, "/_watcher/watch/{id}/_activate", handleActivateWatch(svc, true))
	// PUT /_watcher/watch/{id}/_deactivate
	router.HandleFunc(http.MethodPut, "/_watcher/watch/{id}/_deactivate", handleActivateWatch(svc, false))
	// GET /_watcher/stats
	router.HandleFunc(http.MethodGet, "/_watcher/stats", handleWatcherStats(svc))
}

func handlePutWatch(svc *watcher.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		var raw map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		watch, err := svc.Put(id, raw)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"_id":     watch.ID,
			"created": true,
		})
	}
}

func handleGetWatch(svc *watcher.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		watch, ok := svc.Get(id)
		if !ok {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception",
				"watch ["+id+"] is missing")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"_id":    watch.ID,
			"found":  true,
			"status": map[string]interface{}{"state": map[string]interface{}{"active": watch.Active}},
			"watch": map[string]interface{}{
				"trigger": watch.Trigger,
				"input":   watch.Input,
				"actions": watch.Actions,
			},
		})
	}
}

func handleDeleteWatch(svc *watcher.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		if !svc.Delete(id) {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception",
				"watch ["+id+"] is missing")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"_id":   id,
			"found": true,
		})
	}
}

func handleActivateWatch(svc *watcher.Service, active bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")

		watch, err := svc.Activate(id, active)
		if err != nil {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"status": map[string]interface{}{
				"state": map[string]interface{}{"active": watch.Active},
			},
		})
	}
}

func handleWatcherStats(svc *watcher.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		watches := svc.List()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"watcher_state":        "started",
			"watch_count":          len(watches),
			"execution_thread_pool": map[string]interface{}{"size": 0, "max_size": 0},
		})
	}
}
