package rest

import (
	"net/http"

	"github.com/odysseythink/Elastigo/internal/server"
)

// ackResponse is the common acknowledged=true stub response.
var ackResponse = map[string]interface{}{"acknowledged": true}

// stubAck writes {"acknowledged":true} with HTTP 200.
func stubAck(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, ackResponse)
}

// RegisterStubAPIs registers stub endpoints that return valid ES-compatible empty
// responses for ML, connector, inference, CCR, transform, enrich, rollup, security
// extras, tasks, cluster settings, index ops, and suggest APIs.
func RegisterStubAPIs(router *server.Router) {
	registerMLStubs(router)
	registerConnectorStubs(router)
	registerInferenceStubs(router)
	registerCCRStubs(router)
	registerTransformStubs(router)
	registerEnrichRollupStubs(router)
	registerSecurityExtraStubs(router)
	registerTasksStubs(router)
	registerClusterExtraStubs(router)
	registerIndexOpsStubs(router)
	registerSuggestStubs(router)
}

// ─── ML ──────────────────────────────────────────────────────────────────────

func registerMLStubs(router *server.Router) {
	emptyJobs := map[string]interface{}{"count": 0, "jobs": []interface{}{}}

	// Anomaly detectors list
	router.HandleFunc(http.MethodGet, "/_ml/anomaly_detectors", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, emptyJobs)
	})
	// Anomaly detector CRUD
	router.HandleFunc(http.MethodGet, "/_ml/anomaly_detectors/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id, "state": "stopped"})
	})
	router.HandleFunc(http.MethodPut, "/_ml/anomaly_detectors/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_ml/anomaly_detectors/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/anomaly_detectors/{id}/_open", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/anomaly_detectors/{id}/_close", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/anomaly_detectors/{id}/_flush", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/anomaly_detectors/{id}/_forecast", stubAck)

	// Datafeeds
	emptyDatafeeds := map[string]interface{}{"count": 0, "jobs": []interface{}{}}
	router.HandleFunc(http.MethodGet, "/_ml/datafeeds", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, emptyDatafeeds)
	})
	router.HandleFunc(http.MethodGet, "/_ml/datafeeds/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id, "state": "stopped"})
	})
	router.HandleFunc(http.MethodPut, "/_ml/datafeeds/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_ml/datafeeds/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/datafeeds/{id}/_start", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/datafeeds/{id}/_stop", stubAck)

	// Trained models
	emptyModels := map[string]interface{}{"count": 0, "jobs": []interface{}{}}
	router.HandleFunc(http.MethodGet, "/_ml/trained_models", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, emptyModels)
	})
	router.HandleFunc(http.MethodGet, "/_ml/trained_models/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id, "state": "stopped"})
	})
	router.HandleFunc(http.MethodPut, "/_ml/trained_models/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_ml/trained_models/{id}", stubAck)

	// Calendars
	emptyCalendars := map[string]interface{}{"count": 0, "jobs": []interface{}{}}
	router.HandleFunc(http.MethodGet, "/_ml/calendars", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, emptyCalendars)
	})
	router.HandleFunc(http.MethodGet, "/_ml/calendars/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id})
	})
	router.HandleFunc(http.MethodPut, "/_ml/calendars/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_ml/calendars/{id}", stubAck)

	// Data frame analytics
	emptyAnalytics := map[string]interface{}{"count": 0, "jobs": []interface{}{}}
	router.HandleFunc(http.MethodGet, "/_ml/data_frame/analytics", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, emptyAnalytics)
	})
	router.HandleFunc(http.MethodGet, "/_ml/data_frame/analytics/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id, "state": "stopped"})
	})
	router.HandleFunc(http.MethodPut, "/_ml/data_frame/analytics/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_ml/data_frame/analytics/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/data_frame/analytics/{id}/_start", stubAck)
	router.HandleFunc(http.MethodPost, "/_ml/data_frame/analytics/{id}/_stop", stubAck)

	// ML info / stats
	router.HandleFunc(http.MethodGet, "/_ml/info", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"limits": map[string]interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_ml/anomaly_detectors/{id}/_stats", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"count": 0, "jobs": []interface{}{}})
	})
}

// ─── Connector ───────────────────────────────────────────────────────────────

func registerConnectorStubs(router *server.Router) {
	router.HandleFunc(http.MethodGet, "/_connector", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_connector/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"id": id})
	})
	router.HandleFunc(http.MethodPut, "/_connector/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_connector/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_connector/{id}", stubAck)
}

// ─── Inference ────────────────────────────────────────────────────────────────

func registerInferenceStubs(router *server.Router) {
	router.HandleFunc(http.MethodGet, "/_inference", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"endpoints": []interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_inference/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"inference_id": id})
	})
	router.HandleFunc(http.MethodPut, "/_inference/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_inference/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_inference/{id}", stubAck)
}

// ─── CCR ─────────────────────────────────────────────────────────────────────

func registerCCRStubs(router *server.Router) {
	router.HandleFunc(http.MethodGet, "/_ccr/stats", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"auto_follow_stats": map[string]interface{}{},
			"follow_stats":      map[string]interface{}{"indices": []interface{}{}},
		})
	})
	router.HandleFunc(http.MethodGet, "/_ccr/auto_follow", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"patterns": []interface{}{}})
	})
	router.HandleFunc(http.MethodPut, "/{index}/_ccr/follow", stubAck)
	router.HandleFunc(http.MethodPost, "/{index}/_ccr/pause_follow", stubAck)
	router.HandleFunc(http.MethodPost, "/{index}/_ccr/resume_follow", stubAck)
	router.HandleFunc(http.MethodPost, "/{index}/_ccr/unfollow", stubAck)
	router.HandleFunc(http.MethodPost, "/{index}/_ccr/forget_follower", stubAck)
}

// ─── Transform ────────────────────────────────────────────────────────────────

func registerTransformStubs(router *server.Router) {
	router.HandleFunc(http.MethodGet, "/_transform", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"count": 0, "transforms": []interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_transform/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"count": 1, "transforms": []interface{}{
			map[string]interface{}{"id": id, "state": "stopped"},
		}})
	})
	router.HandleFunc(http.MethodPut, "/_transform/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_transform/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_transform/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_transform/{id}/_start", stubAck)
	router.HandleFunc(http.MethodPost, "/_transform/{id}/_stop", stubAck)
	router.HandleFunc(http.MethodPost, "/_transform/{id}/_update", stubAck)
	router.HandleFunc(http.MethodGet, "/_transform/{id}/_stats", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"count": 0, "transforms": []interface{}{}})
	})
}

// ─── Enrich / Rollup ─────────────────────────────────────────────────────────

func registerEnrichRollupStubs(router *server.Router) {
	// Enrich
	router.HandleFunc(http.MethodGet, "/_enrich/policy", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"policies": []interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_enrich/policy/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"policies": []interface{}{
			map[string]interface{}{"config": map[string]interface{}{"match": map[string]interface{}{"name": id}}},
		}})
	})
	router.HandleFunc(http.MethodPut, "/_enrich/policy/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_enrich/policy/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_enrich/policy/{id}/_execute", stubAck)

	// Rollup
	router.HandleFunc(http.MethodGet, "/_rollup/job", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"jobs": []interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_rollup/job/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := server.RouteParam(r, "id")
		WriteJSON(w, http.StatusOK, map[string]interface{}{"jobs": []interface{}{
			map[string]interface{}{"config": map[string]interface{}{"id": id}, "status": map[string]interface{}{"job_state": "stopped"}},
		}})
	})
	router.HandleFunc(http.MethodPut, "/_rollup/job/{id}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_rollup/job/{id}", stubAck)
	router.HandleFunc(http.MethodPost, "/_rollup/job/{id}/_start", stubAck)
	router.HandleFunc(http.MethodPost, "/_rollup/job/{id}/_stop", stubAck)
}

// ─── Security extras ─────────────────────────────────────────────────────────

func registerSecurityExtraStubs(router *server.Router) {
	// Roles
	router.HandleFunc(http.MethodGet, "/_security/role", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{})
	})
	router.HandleFunc(http.MethodGet, "/_security/role/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			name: map[string]interface{}{"cluster": []interface{}{}, "indices": []interface{}{}, "applications": []interface{}{}},
		})
	})
	router.HandleFunc(http.MethodPut, "/_security/role/{name}", stubAck)
	router.HandleFunc(http.MethodPost, "/_security/role/{name}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_security/role/{name}", stubAck)

	// API keys
	router.HandleFunc(http.MethodPost, "/_security/api_key", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"id":         "stub-api-key-id",
			"name":       "stub",
			"api_key":    "stub-key",
			"encoded":    "c3R1Yi1hcGkta2V5LWlkOnN0dWIta2V5",
		})
	})
	router.HandleFunc(http.MethodGet, "/_security/api_key", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"api_keys": []interface{}{}})
	})
	router.HandleFunc(http.MethodDelete, "/_security/api_key", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"invalidated_api_keys": []interface{}{}, "previously_invalidated_api_keys": []interface{}{}, "error_count": 0})
	})

	// Role mappings
	router.HandleFunc(http.MethodGet, "/_security/role_mapping", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{})
	})
	router.HandleFunc(http.MethodGet, "/_security/role_mapping/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")
		WriteJSON(w, http.StatusOK, map[string]interface{}{name: map[string]interface{}{"enabled": true, "roles": []interface{}{}}})
	})
	router.HandleFunc(http.MethodPut, "/_security/role_mapping/{name}", stubAck)
	router.HandleFunc(http.MethodDelete, "/_security/role_mapping/{name}", stubAck)

	// Privileges
	router.HandleFunc(http.MethodGet, "/_security/privilege", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{})
	})
	router.HandleFunc(http.MethodPut, "/_security/privilege", stubAck)
}

// ─── Tasks ───────────────────────────────────────────────────────────────────

func registerTasksStubs(router *server.Router) {
	router.HandleFunc(http.MethodGet, "/_tasks", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"nodes": map[string]interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"completed": true, "task": map[string]interface{}{}})
	})
	router.HandleFunc(http.MethodPost, "/_tasks/{id}/_cancel", stubAck)
}

// ─── Cluster extras ──────────────────────────────────────────────────────────

func registerClusterExtraStubs(router *server.Router) {
	clusterSettings := map[string]interface{}{
		"persistent": map[string]interface{}{},
		"transient":  map[string]interface{}{},
		"defaults":   map[string]interface{}{},
	}

	router.HandleFunc(http.MethodGet, "/_cluster/settings", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, clusterSettings)
	})
	router.HandleFunc(http.MethodPut, "/_cluster/settings", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, clusterSettings)
	})
	router.HandleFunc(http.MethodPost, "/_cluster/reroute", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"acknowledged": true,
			"state":        map[string]interface{}{},
		})
	})
	router.HandleFunc(http.MethodGet, "/_cluster/allocation/explain", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"shard_state_fetch_pending": false,
			"note":                     "shard allocation explain not implemented; stub response",
		})
	})
	router.HandleFunc(http.MethodPost, "/_cluster/allocation/explain", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"shard_state_fetch_pending": false,
			"note":                     "shard allocation explain not implemented; stub response",
		})
	})

	// Node stats / info stubs
	router.HandleFunc(http.MethodGet, "/_nodes/stats", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"nodes": map[string]interface{}{}})
	})
	router.HandleFunc(http.MethodGet, "/_nodes/{nodeId}/stats", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{"nodes": map[string]interface{}{}})
	})
}

// ─── Index ops ───────────────────────────────────────────────────────────────

func registerIndexOpsStubs(router *server.Router) {
	for _, op := range []string{"_flush", "_refresh", "_forcemerge", "_cache/clear", "_close", "_open"} {
		op := op // capture loop var
		router.HandleFunc(http.MethodPost, "/{index}/"+op, stubAck)
		router.HandleFunc(http.MethodGet, "/{index}/"+op, stubAck)
	}

	// Also register global (non-index-scoped) flush/refresh/forcemerge
	router.HandleFunc(http.MethodPost, "/_flush", stubAck)
	router.HandleFunc(http.MethodPost, "/_refresh", stubAck)
	router.HandleFunc(http.MethodPost, "/_forcemerge", stubAck)
	router.HandleFunc(http.MethodPost, "/_cache/clear", stubAck)
}

// ─── Suggest ─────────────────────────────────────────────────────────────────

func registerSuggestStubs(router *server.Router) {
	router.HandleFunc(http.MethodPost, "/_suggest", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{})
	})
	router.HandleFunc(http.MethodGet, "/_suggest", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{})
	})
}
