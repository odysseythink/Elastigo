package rest

import (
	"fmt"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/config"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterClusterAPI registers cluster-level and meta endpoints.
// These are registered with the full server config embedded via a closure
// that captures a cfg pointer so the server can call this before Start().
func RegisterClusterAPI(router *server.Router, indices *index.IndicesService) {
	// The cfg will be a zero-value config here; caller should use RegisterClusterAPIWithConfig.
	RegisterClusterAPIWithConfig(router, indices, config.Default())
}

// RegisterClusterAPIWithConfig registers cluster endpoints using the provided config.
func RegisterClusterAPIWithConfig(router *server.Router, indices *index.IndicesService, cfg config.Config) {
	// Root endpoint
	router.HandleFunc(http.MethodGet, "/", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"name":         cfg.NodeName,
			"cluster_name": cfg.ClusterName,
			"version": map[string]interface{}{
				"number":         "8.0.0",
				"build_flavor":   "default",
				"lucene_version": "9.0.0",
			},
			"tagline": "You Know, for Search",
		})
	})

	// Cluster health — uses real cluster state when available.
	router.HandleFunc(http.MethodGet, "/_cluster/health", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs != nil {
			h := cs.Health()
			WriteJSON(w, http.StatusOK, map[string]interface{}{
				"cluster_name":                    cs.ClusterName,
				"status":                          h.Status,
				"timed_out":                       false,
				"number_of_nodes":                 h.NumberOfNodes,
				"number_of_data_nodes":            h.NumberOfDataNodes,
				"active_primary_shards":           h.ActivePrimaryShards,
				"active_shards":                   h.ActiveShards,
				"relocating_shards":               0,
				"initializing_shards":             0,
				"unassigned_shards":               h.UnassignedShards,
				"delayed_unassigned_shards":       0,
				"number_of_pending_tasks":         0,
				"number_of_in_flight_fetch":       0,
				"task_max_waiting_in_queue_millis": 0,
				"active_shards_percent_as_number": 100.0,
			})
			return
		}
		// Fallback (should not happen in practice).
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"cluster_name":                    cfg.ClusterName,
			"status":                          "green",
			"timed_out":                       false,
			"number_of_nodes":                 1,
			"number_of_data_nodes":            1,
			"active_primary_shards":           len(indices.List()),
			"active_shards":                   len(indices.List()),
			"relocating_shards":               0,
			"initializing_shards":             0,
			"unassigned_shards":               0,
			"delayed_unassigned_shards":       0,
			"number_of_pending_tasks":         0,
			"number_of_in_flight_fetch":       0,
			"task_max_waiting_in_queue_millis": 0,
			"active_shards_percent_as_number": 100.0,
		})
	})

	// Nodes info — uses real cluster state when available.
	router.HandleFunc(http.MethodGet, "/_nodes", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs != nil {
			nodes := cs.Nodes()
			nodeMap := make(map[string]interface{}, len(nodes))
			for _, n := range nodes {
				roles := make([]string, len(n.Roles))
				for i, role := range n.Roles {
					roles[i] = string(role)
				}
				nodeMap[n.ID] = map[string]interface{}{
					"name":    n.Name,
					"host":    n.Host,
					"version": "8.0.0",
					"roles":   roles,
					"http": map[string]interface{}{
						"publish_address": n.HTTPAddr(),
					},
					"transport": map[string]interface{}{
						"publish_address": n.TransportAddr(),
					},
				}
			}
			WriteJSON(w, http.StatusOK, map[string]interface{}{
				"_nodes": map[string]interface{}{
					"total":      len(nodes),
					"successful": len(nodes),
					"failed":     0,
				},
				"cluster_name": cs.ClusterName,
				"nodes":        nodeMap,
			})
			return
		}
		// Fallback.
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"_nodes": map[string]interface{}{
				"total":      1,
				"successful": 1,
				"failed":     0,
			},
			"cluster_name": cfg.ClusterName,
			"nodes": map[string]interface{}{
				"node-1": map[string]interface{}{
					"name":    cfg.NodeName,
					"version": "8.0.0",
					"roles":   []string{"master", "data"},
				},
			},
		})
	})

	// Cluster state — full serialized state.
	router.HandleFunc(http.MethodGet, "/_cluster/state", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs == nil {
			WriteJSON(w, http.StatusOK, map[string]interface{}{
				"cluster_name": cfg.ClusterName,
			})
			return
		}
		nodes := cs.Nodes()
		nodeMap := make(map[string]interface{}, len(nodes))
		for _, n := range nodes {
			nodeMap[n.ID] = n
		}
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"cluster_name":   cs.ClusterName,
			"version":        cs.Version,
			"master_node_id": cs.MasterNodeID,
			"nodes":          nodeMap,
		})
	})

	// CAT health — plain text
	router.HandleFunc(http.MethodGet, "/_cat/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "epoch timestamp cluster status node.total node.data shards pri relo init unassign pending_tasks max_task_wait_time active_shards_percent\n")
		_, _ = fmt.Fprintf(w, "0 00:00:00 %s green 1 1 %d %d 0 0 0 0 - 100.0%%\n",
			cfg.ClusterName, len(indices.List()), len(indices.List()))
	})

	// CAT indices
	router.HandleFunc(http.MethodGet, "/_cat/indices", func(w http.ResponseWriter, r *http.Request) {
		accept := r.Header.Get("Accept")
		if accept == "application/json" {
			list := indices.List()
			result := make([]interface{}, 0, len(list))
			for _, name := range list {
				engine, ok := indices.Get(name)
				if !ok {
					continue
				}
				count, _ := engine.DocCount()
				result = append(result, map[string]interface{}{
					"index":        name,
					"health":       "green",
					"status":       "open",
					"docs.count":   count,
					"docs.deleted": 0,
				})
			}
			WriteJSON(w, http.StatusOK, result)
			return
		}

		// Default plain-text format.
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "health status index uuid pri rep docs.count docs.deleted store.size pri.store.size\n")
		for _, name := range indices.List() {
			engine, ok := indices.Get(name)
			if !ok {
				continue
			}
			count, _ := engine.DocCount()
			_, _ = fmt.Fprintf(w, "green open %s - 1 0 %d 0 - -\n", name, count)
		}
	})

	// XPack stub
	router.HandleFunc(http.MethodGet, "/_xpack", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"build":    map[string]interface{}{},
			"license":  map[string]interface{}{"status": "active", "type": "basic"},
			"features": map[string]interface{}{},
			"tagline":  "You know, for X",
		})
	})
}
