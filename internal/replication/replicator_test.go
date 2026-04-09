package replication

import (
	"testing"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/transport"
)

func newTestState(localNodeID string) *cluster.ClusterState {
	cs := cluster.NewClusterState("test-cluster")
	cs.AddNode(cluster.NodeInfo{
		ID:            localNodeID,
		Name:          localNodeID,
		Host:          "localhost",
		TransportPort: 9300,
		Roles:         []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData},
	})
	return cs
}

// TestReplicatorNoReplicas verifies that when there are no replica targets,
// ReplicateIndex returns nil and does nothing.
func TestReplicatorNoReplicas(t *testing.T) {
	cs := newTestState("node-1")
	// Add primary shard only (no replicas).
	cs.AddIndex(cluster.IndexMetadata{Name: "myindex", NumShards: 1, NumReplicas: 0, State: "open"})
	cs.AssignShard("myindex", 0, "node-1", true)

	client := transport.NewTransportClient()
	r := NewReplicator(cs, "node-1", client)

	doc := &document.Document{ID: "1", Index: "myindex", Source: map[string]interface{}{"field": "val"}}
	if err := r.ReplicateIndex("myindex", 0, doc); err != nil {
		t.Fatalf("expected no error with no replicas, got: %v", err)
	}
	if err := r.ReplicateDelete("myindex", 0, "1"); err != nil {
		t.Fatalf("expected no error with no replicas, got: %v", err)
	}
}

// TestReplicatorFindsReplicas verifies that findReplicaTargets returns the correct
// replica shard when there are 2 nodes and 1 replica configured.
func TestReplicatorFindsReplicas(t *testing.T) {
	cs := cluster.NewClusterState("test-cluster")
	cs.AddNode(cluster.NodeInfo{
		ID:            "node-1",
		Name:          "node-1",
		Host:          "localhost",
		TransportPort: 9300,
		Roles:         []cluster.NodeRole{cluster.RoleData},
	})
	cs.AddNode(cluster.NodeInfo{
		ID:            "node-2",
		Name:          "node-2",
		Host:          "localhost",
		TransportPort: 9301,
		Roles:         []cluster.NodeRole{cluster.RoleData},
	})
	cs.AddIndex(cluster.IndexMetadata{Name: "myindex", NumShards: 1, NumReplicas: 1, State: "open"})
	// Primary on node-1, replica on node-2.
	cs.AssignShard("myindex", 0, "node-1", true)
	cs.AssignShard("myindex", 0, "node-2", false)

	client := transport.NewTransportClient()
	r := NewReplicator(cs, "node-1", client)

	targets := r.findReplicaTargets("myindex", 0)
	if len(targets) != 1 {
		t.Fatalf("expected 1 replica target, got %d", len(targets))
	}
	if targets[0].NodeID != "node-2" {
		t.Errorf("expected replica on node-2, got %s", targets[0].NodeID)
	}
	if targets[0].Primary {
		t.Errorf("expected non-primary shard")
	}
}
