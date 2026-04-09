package rest

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// wantsJSON returns true when the request prefers a JSON response, either via
// the Accept header or the ?format=json query parameter.
func wantsJSON(r *http.Request) bool {
	if r.URL.Query().Get("format") == "json" {
		return true
	}
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "application/json")
}

// priRep converts a shard primary flag to the Elasticsearch "p" / "r" notation.
func priRep(primary bool) string {
	if primary {
		return "p"
	}
	return "r"
}

// RegisterCatAPI registers the expanded _cat endpoints.
// _cat/health and _cat/indices already live in cluster_api.go.
func RegisterCatAPI(router *server.Router, indices *index.IndicesService) {
	// GET /_cat/nodes
	router.HandleFunc(http.MethodGet, "/_cat/nodes", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs == nil {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			return
		}
		nodes := cs.Nodes()

		if wantsJSON(r) {
			result := make([]map[string]interface{}, 0, len(nodes))
			for _, n := range nodes {
				roles := make([]string, len(n.Roles))
				for i, role := range n.Roles {
					roles[i] = string(role)
				}
				master := "-"
				if cs.IsMaster(n.ID) {
					master = "*"
				}
				result = append(result, map[string]interface{}{
					"ip":     n.Host,
					"name":   n.Name,
					"master": master,
					"roles":  strings.Join(roles, ","),
				})
			}
			WriteJSON(w, http.StatusOK, result)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "ip name master roles\n")
		for _, n := range nodes {
			roles := make([]string, len(n.Roles))
			for i, role := range n.Roles {
				roles[i] = string(role)
			}
			master := "-"
			if cs.IsMaster(n.ID) {
				master = "*"
			}
			_, _ = fmt.Fprintf(w, "%s %s %s %s\n", n.Host, n.Name, master, strings.Join(roles, ","))
		}
	})

	// GET /_cat/shards
	router.HandleFunc(http.MethodGet, "/_cat/shards", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs == nil {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			return
		}

		type shardRow struct {
			Index  string `json:"index"`
			Shard  int    `json:"shard"`
			PriRep string `json:"prirep"`
			State  string `json:"state"`
			Node   string `json:"node"`
		}

		var rows []shardRow
		for _, name := range indices.List() {
			shards := cs.ShardsForIndex(name)
			for _, s := range shards {
				rows = append(rows, shardRow{
					Index:  s.Index,
					Shard:  s.ShardID,
					PriRep: priRep(s.Primary),
					State:  string(s.State),
					Node:   s.NodeID,
				})
			}
		}

		if wantsJSON(r) {
			if rows == nil {
				rows = []shardRow{}
			}
			WriteJSON(w, http.StatusOK, rows)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "index shard prirep state node\n")
		for _, row := range rows {
			_, _ = fmt.Fprintf(w, "%s %d %s %s %s\n", row.Index, row.Shard, row.PriRep, row.State, row.Node)
		}
	})

	// GET /_cat/count — total doc count across all indices
	router.HandleFunc(http.MethodGet, "/_cat/count", func(w http.ResponseWriter, r *http.Request) {
		var total uint64
		for _, name := range indices.List() {
			engine, ok := indices.Get(name)
			if !ok {
				continue
			}
			count, _ := engine.DocCount()
			total += count
		}

		if wantsJSON(r) {
			WriteJSON(w, http.StatusOK, []map[string]interface{}{
				{"epoch": "0", "timestamp": "00:00:00", "count": total},
			})
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "epoch timestamp count\n")
		_, _ = fmt.Fprintf(w, "0 00:00:00 %d\n", total)
	})

	// GET /_cat/count/{index} — doc count for specific index
	router.HandleFunc(http.MethodGet, "/_cat/count/{index}", func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		engine, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception", "no such index ["+indexName+"]")
			return
		}
		count, _ := engine.DocCount()

		if wantsJSON(r) {
			WriteJSON(w, http.StatusOK, []map[string]interface{}{
				{"epoch": "0", "timestamp": "00:00:00", "count": count},
			})
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "epoch timestamp count\n")
		_, _ = fmt.Fprintf(w, "0 00:00:00 %d\n", count)
	})

	// GET /_cat/aliases — list all aliases
	router.HandleFunc(http.MethodGet, "/_cat/aliases", func(w http.ResponseWriter, r *http.Request) {
		type aliasRow struct {
			Alias string `json:"alias"`
			Index string `json:"index"`
		}

		var rows []aliasRow
		for _, name := range indices.List() {
			for _, alias := range indices.GetAliases(name) {
				rows = append(rows, aliasRow{Alias: alias, Index: name})
			}
		}

		if wantsJSON(r) {
			if rows == nil {
				rows = []aliasRow{}
			}
			WriteJSON(w, http.StatusOK, rows)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "alias index\n")
		for _, row := range rows {
			_, _ = fmt.Fprintf(w, "%s %s\n", row.Alias, row.Index)
		}
	})

	// GET /_cat/templates — list all templates
	router.HandleFunc(http.MethodGet, "/_cat/templates", func(w http.ResponseWriter, r *http.Request) {
		type tmplRow struct {
			Name     string `json:"name"`
			Patterns string `json:"index_patterns"`
			Order    int    `json:"order"`
		}

		templates := indices.ListTemplates()
		rows := make([]tmplRow, 0, len(templates))
		for name, tmpl := range templates {
			rows = append(rows, tmplRow{
				Name:     name,
				Patterns: strings.Join(tmpl.IndexPatterns, ","),
				Order:    tmpl.Order,
			})
		}

		if wantsJSON(r) {
			WriteJSON(w, http.StatusOK, rows)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "name index_patterns order\n")
		for _, row := range rows {
			_, _ = fmt.Fprintf(w, "%s %s %d\n", row.Name, row.Patterns, row.Order)
		}
	})

	// GET /_cat/master — show master node
	router.HandleFunc(http.MethodGet, "/_cat/master", func(w http.ResponseWriter, r *http.Request) {
		cs := indices.ClusterState
		if cs == nil {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			return
		}

		masterID := cs.MasterNodeID
		node, ok := cs.GetNode(masterID)

		if wantsJSON(r) {
			if !ok {
				WriteJSON(w, http.StatusOK, []map[string]interface{}{})
				return
			}
			WriteJSON(w, http.StatusOK, []map[string]interface{}{
				{"id": masterID, "host": node.Host, "ip": node.Host, "node": node.Name},
			})
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "id host ip node\n")
		if ok {
			_, _ = fmt.Fprintf(w, "%s %s %s %s\n", masterID, node.Host, node.Host, node.Name)
		}
	})

	// GET /_cat/plugins — return empty (no plugins)
	router.HandleFunc(http.MethodGet, "/_cat/plugins", func(w http.ResponseWriter, r *http.Request) {
		if wantsJSON(r) {
			WriteJSON(w, http.StatusOK, []interface{}{})
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "name component version\n")
	})
}
