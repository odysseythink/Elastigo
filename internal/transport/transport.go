// Package transport implements the internal HTTP-based node-to-node
// communication layer used for cluster coordination.
package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/document"
)

// IndexLookup allows the transport layer to look up a shard engine by index name and shard ID.
// It is satisfied by *index.IndicesService.
type IndexLookup interface {
	GetShardEngine(indexName string, shardID int) (ShardEngine, bool)
}

// ShardEngine is a minimal interface for applying mutations directly to a shard.
// The return values are discarded by the replica handler.
type ShardEngine interface {
	IndexDoc(doc *document.Document) error
	DeleteDoc(id string) error
	AllDocs() ([]map[string]interface{}, error)
}

// TransportServer handles inbound inter-node requests.
type TransportServer struct {
	clusterState *cluster.ClusterState
	localNodeID  string
	indices      IndexLookup // may be nil
}

// NewTransportServer creates a TransportServer bound to the given cluster state
// and local node ID.
func NewTransportServer(cs *cluster.ClusterState, localNodeID string) *TransportServer {
	return &TransportServer{
		clusterState: cs,
		localNodeID:  localNodeID,
	}
}

// SetIndexLookup wires in the IndicesService so the transport layer can apply replica mutations.
func (ts *TransportServer) SetIndexLookup(il IndexLookup) {
	ts.indices = il
}

// Handler returns an http.Handler that serves all internal transport endpoints.
func (ts *TransportServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/ping", ts.handlePing)
	mux.HandleFunc("/internal/cluster/state", ts.handleClusterState)
	mux.HandleFunc("/internal/cluster/join", ts.handleJoin)
	mux.HandleFunc("/internal/replicate/", ts.handleReplicate)
	mux.HandleFunc("/internal/recovery/", ts.handleRecoveryDocs)
	return mux
}

// handlePing responds with {"status":"ok","node_id":"..."}.
func (ts *TransportServer) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"node_id": ts.localNodeID,
	})
}

// clusterStateResponse is the JSON-serializable view of the cluster state.
type clusterStateResponse struct {
	ClusterName  string                      `json:"cluster_name"`
	Version      int64                       `json:"version"`
	MasterNodeID string                      `json:"master_node_id"`
	Nodes        map[string]cluster.NodeInfo `json:"nodes"`
}

// handleClusterState returns the serialized cluster state.
func (ts *TransportServer) handleClusterState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	nodes := ts.clusterState.Nodes()
	nodeMap := make(map[string]cluster.NodeInfo, len(nodes))
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}
	resp := clusterStateResponse{
		ClusterName:  ts.clusterState.ClusterName,
		Version:      ts.clusterState.Version,
		MasterNodeID: ts.clusterState.MasterNodeID,
		Nodes:        nodeMap,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// handleJoin accepts a NodeInfo JSON body and adds the node to the cluster.
func (ts *TransportServer) handleJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var node cluster.NodeInfo
	if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	ts.clusterState.AddNode(node)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "joined"})
}

// handleReplicate handles POST /internal/replicate/{index}/{shardID}/{operation}.
// It applies the mutation directly to the local shard engine (this IS the replica).
// No further replication is performed.
func (ts *TransportServer) handleReplicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse path: /internal/replicate/{index}/{shardID}/{operation}
	// Strip the prefix "/internal/replicate/" to get "index/shardID/operation".
	path := strings.TrimPrefix(r.URL.Path, "/internal/replicate/")
	parts := strings.Split(path, "/")
	if len(parts) != 3 {
		http.Error(w, "invalid replicate path, expected /internal/replicate/{index}/{shardID}/{operation}", http.StatusBadRequest)
		return
	}
	indexName := parts[0]
	shardID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid shardID %q: %v", parts[1], err), http.StatusBadRequest)
		return
	}
	operation := parts[2]

	if ts.indices == nil {
		http.Error(w, "no index service configured", http.StatusServiceUnavailable)
		return
	}

	eng, ok := ts.indices.GetShardEngine(indexName, shardID)
	if !ok {
		http.Error(w, fmt.Sprintf("shard %d of index %q not found locally", shardID, indexName), http.StatusNotFound)
		return
	}

	switch operation {
	case "index":
		var payload struct {
			DocID  string                 `json:"doc_id"`
			Source map[string]interface{} `json:"source"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		doc := &document.Document{
			ID:      payload.DocID,
			Index:   indexName,
			Source:  payload.Source,
			Version: 1,
		}
		if err := eng.IndexDoc(doc); err != nil {
			http.Error(w, "index error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	case "delete":
		var payload struct {
			DocID string `json:"doc_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := eng.DeleteDoc(payload.DocID); err != nil {
			http.Error(w, "delete error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, fmt.Sprintf("unknown operation %q", operation), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleRecoveryDocs handles GET /internal/recovery/{index}/{shardID}/docs.
// It returns all documents in the local shard as a JSON array of
// {"_id": "...", "_source": {...}} objects for use in peer recovery.
func (ts *TransportServer) handleRecoveryDocs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse /internal/recovery/{index}/{shardID}/docs
	path := strings.TrimPrefix(r.URL.Path, "/internal/recovery/")
	parts := strings.Split(path, "/")
	if len(parts) != 3 || parts[2] != "docs" {
		http.Error(w, "invalid path, expected /internal/recovery/{index}/{shardID}/docs", http.StatusBadRequest)
		return
	}
	indexName := parts[0]
	shardID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid shardID %q: %v", parts[1], err), http.StatusBadRequest)
		return
	}

	if ts.indices == nil {
		http.Error(w, "no index service configured", http.StatusServiceUnavailable)
		return
	}

	eng, ok := ts.indices.GetShardEngine(indexName, shardID)
	if !ok {
		http.Error(w, fmt.Sprintf("shard %d of index %q not found locally", shardID, indexName), http.StatusNotFound)
		return
	}

	docs, err := eng.AllDocs()
	if err != nil {
		http.Error(w, "allDocs error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if docs == nil {
		docs = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(docs)
}
