package cluster

import (
	"encoding/json"
	"sync"
)

// ShardState represents the current state of a shard.
type ShardState string

const (
	ShardStarted      ShardState = "STARTED"
	ShardInitializing ShardState = "INITIALIZING"
	ShardUnassigned   ShardState = "UNASSIGNED"
)

// ShardRouting holds the routing information for a single shard.
type ShardRouting struct {
	Index   string     `json:"index"`
	ShardID int        `json:"shard_id"`
	NodeID  string     `json:"node_id"`
	Primary bool       `json:"primary"`
	State   ShardState `json:"state"`
}

// IndexMetadata holds metadata for an index in the cluster state.
type IndexMetadata struct {
	Name        string `json:"name"`
	NumShards   int    `json:"num_shards"`
	NumReplicas int    `json:"num_replicas"`
	State       string `json:"state"` // "open" or "closed"
}

// ClusterHealth summarises the health of the cluster.
type ClusterHealth struct {
	Status              string `json:"status"`
	NumberOfNodes       int    `json:"number_of_nodes"`
	NumberOfDataNodes   int    `json:"number_of_data_nodes"`
	ActivePrimaryShards int    `json:"active_primary_shards"`
	ActiveShards        int    `json:"active_shards"`
	UnassignedShards    int    `json:"unassigned_shards"`
}

// ClusterState is the authoritative, thread-safe view of the cluster.
type ClusterState struct {
	mu           sync.RWMutex
	ClusterName  string                   `json:"cluster_name"`
	Version      int64                    `json:"version"`
	MasterNodeID string                   `json:"master_node_id"`
	nodes        map[string]NodeInfo      // nodeID -> NodeInfo
	indices      map[string]IndexMetadata // indexName -> IndexMetadata
	shards       []ShardRouting
}

// NewClusterState creates a ClusterState with the given cluster name.
func NewClusterState(clusterName string) *ClusterState {
	return &ClusterState{
		ClusterName: clusterName,
		nodes:       make(map[string]NodeInfo),
		indices:     make(map[string]IndexMetadata),
	}
}

// --- Node methods ---

// AddNode adds or updates a node in the cluster state.
func (cs *ClusterState) AddNode(node NodeInfo) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.nodes[node.ID] = node
	cs.Version++
}

// RemoveNode removes a node from the cluster state.
func (cs *ClusterState) RemoveNode(nodeID string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	delete(cs.nodes, nodeID)
	cs.Version++
}

// GetNode returns the NodeInfo for the given nodeID, plus an ok flag.
func (cs *ClusterState) GetNode(nodeID string) (NodeInfo, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	n, ok := cs.nodes[nodeID]
	return n, ok
}

// Nodes returns a snapshot of all nodes.
func (cs *ClusterState) Nodes() []NodeInfo {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	result := make([]NodeInfo, 0, len(cs.nodes))
	for _, n := range cs.nodes {
		result = append(result, n)
	}
	return result
}

// SetMaster marks nodeID as the current master.
func (cs *ClusterState) SetMaster(nodeID string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.MasterNodeID = nodeID
	cs.Version++
}

// IsMaster returns true if nodeID is the current master.
func (cs *ClusterState) IsMaster(nodeID string) bool {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.MasterNodeID == nodeID
}

// --- Index methods ---

// AddIndex adds or updates index metadata.
func (cs *ClusterState) AddIndex(meta IndexMetadata) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.indices[meta.Name] = meta
	cs.Version++
}

// RemoveIndex removes index metadata and all its shard routings.
func (cs *ClusterState) RemoveIndex(indexName string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	delete(cs.indices, indexName)
	// Remove shards belonging to this index.
	filtered := cs.shards[:0]
	for _, s := range cs.shards {
		if s.Index != indexName {
			filtered = append(filtered, s)
		}
	}
	cs.shards = filtered
	cs.Version++
}

// GetIndex returns the IndexMetadata for indexName.
func (cs *ClusterState) GetIndex(indexName string) (IndexMetadata, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	m, ok := cs.indices[indexName]
	return m, ok
}

// --- Shard methods ---

// AssignShard assigns a shard to a node.  If a routing for (index, shardID,
// primary) already exists it is updated.
func (cs *ClusterState) AssignShard(index string, shardID int, nodeID string, primary bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	// Update in place if already present.
	for i, s := range cs.shards {
		if s.Index == index && s.ShardID == shardID && s.Primary == primary {
			cs.shards[i].NodeID = nodeID
			cs.shards[i].State = ShardStarted
			cs.Version++
			return
		}
	}
	cs.shards = append(cs.shards, ShardRouting{
		Index:   index,
		ShardID: shardID,
		NodeID:  nodeID,
		Primary: primary,
		State:   ShardStarted,
	})
	cs.Version++
}

// ShardsForIndex returns all ShardRoutings for the given index.
func (cs *ClusterState) ShardsForIndex(index string) []ShardRouting {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	var result []ShardRouting
	for _, s := range cs.shards {
		if s.Index == index {
			result = append(result, s)
		}
	}
	return result
}

// ShardsOnNode returns all ShardRoutings assigned to the given node.
func (cs *ClusterState) ShardsOnNode(nodeID string) []ShardRouting {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	var result []ShardRouting
	for _, s := range cs.shards {
		if s.NodeID == nodeID {
			result = append(result, s)
		}
	}
	return result
}

// Health computes the cluster health from current shard assignments.
func (cs *ClusterState) Health() ClusterHealth {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	numNodes := len(cs.nodes)
	numDataNodes := 0
	for _, n := range cs.nodes {
		if n.HasRole(RoleData) {
			numDataNodes++
		}
	}

	// Calculate total expected shards = sum of NumShards*(1+NumReplicas) for each index.
	totalExpected := 0
	for _, idx := range cs.indices {
		totalExpected += idx.NumShards * (1 + idx.NumReplicas)
	}

	activePrimaries := 0
	activeShards := 0
	for _, s := range cs.shards {
		if s.State == ShardStarted {
			activeShards++
			if s.Primary {
				activePrimaries++
			}
		}
	}

	unassigned := totalExpected - activeShards
	if unassigned < 0 {
		unassigned = 0
	}

	// Determine status.
	// Red = any index has zero active primary shards (and expects some).
	// Yellow = some shards (primary or replica) unassigned but no index is completely dark.
	// Green = all expected shards assigned.
	status := "green"
	if unassigned > 0 {
		status = "yellow"
	}
	// Escalate to red if any index has zero primary shards assigned.
	for _, idx := range cs.indices {
		indexPrimaries := 0
		for _, s := range cs.shards {
			if s.Index == idx.Name && s.Primary && s.State == ShardStarted {
				indexPrimaries++
			}
		}
		if indexPrimaries == 0 && idx.NumShards > 0 {
			status = "red"
			break
		}
	}

	return ClusterHealth{
		Status:              status,
		NumberOfNodes:       numNodes,
		NumberOfDataNodes:   numDataNodes,
		ActivePrimaryShards: activePrimaries,
		ActiveShards:        activeShards,
		UnassignedShards:    unassigned,
	}
}

// clusterStateJSON is the wire/snapshot representation of ClusterState.
type clusterStateJSON struct {
	ClusterName  string                   `json:"cluster_name"`
	Version      int64                    `json:"version"`
	MasterNodeID string                   `json:"master_node_id"`
	Nodes        map[string]NodeInfo      `json:"nodes"`
	Indices      map[string]IndexMetadata `json:"indices"`
	Shards       []ShardRouting           `json:"shards"`
}

// MarshalJSON implements json.Marshaler so that ClusterState (with its
// unexported fields) can be serialised by the Raft FSM snapshot path.
func (cs *ClusterState) MarshalJSON() ([]byte, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return json.Marshal(clusterStateJSON{
		ClusterName:  cs.ClusterName,
		Version:      cs.Version,
		MasterNodeID: cs.MasterNodeID,
		Nodes:        cs.nodes,
		Indices:      cs.indices,
		Shards:       cs.shards,
	})
}

// UnmarshalJSON implements json.Unmarshaler for ClusterState.
func (cs *ClusterState) UnmarshalJSON(data []byte) error {
	var raw clusterStateJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.ClusterName = raw.ClusterName
	cs.Version = raw.Version
	cs.MasterNodeID = raw.MasterNodeID
	if raw.Nodes != nil {
		cs.nodes = raw.Nodes
	} else {
		cs.nodes = make(map[string]NodeInfo)
	}
	if raw.Indices != nil {
		cs.indices = raw.Indices
	} else {
		cs.indices = make(map[string]IndexMetadata)
	}
	cs.shards = raw.Shards
	return nil
}
