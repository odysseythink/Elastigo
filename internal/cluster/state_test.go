package cluster

import (
	"testing"
)

func TestNewClusterState(t *testing.T) {
	cs := NewClusterState("test-cluster")
	if cs.ClusterName != "test-cluster" {
		t.Fatalf("expected cluster name 'test-cluster', got %q", cs.ClusterName)
	}
	if cs.Version != 0 {
		t.Fatalf("expected version 0, got %d", cs.Version)
	}
}

func TestAddNode(t *testing.T) {
	cs := NewClusterState("test-cluster")
	node := NodeInfo{
		ID:            "node-1",
		Name:          "node-one",
		Host:          "localhost",
		HTTPPort:      9200,
		TransportPort: 9300,
		Roles:         []NodeRole{RoleMaster, RoleData},
	}
	cs.AddNode(node)
	got, ok := cs.GetNode("node-1")
	if !ok {
		t.Fatal("expected node-1 to exist")
	}
	if got.Name != "node-one" {
		t.Fatalf("expected name 'node-one', got %q", got.Name)
	}
	if cs.Version != 1 {
		t.Fatalf("expected version 1, got %d", cs.Version)
	}
}

func TestRemoveNode(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddNode(NodeInfo{ID: "node-1", Name: "n1", Roles: []NodeRole{RoleData}})
	cs.RemoveNode("node-1")
	_, ok := cs.GetNode("node-1")
	if ok {
		t.Fatal("expected node-1 to be removed")
	}
}

func TestNodes(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddNode(NodeInfo{ID: "a", Name: "n-a"})
	cs.AddNode(NodeInfo{ID: "b", Name: "n-b"})
	nodes := cs.Nodes()
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestAddIndex(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddIndex(IndexMetadata{Name: "my-index", NumShards: 3, NumReplicas: 1, State: "open"})
	idx, ok := cs.GetIndex("my-index")
	if !ok {
		t.Fatal("expected 'my-index' to exist")
	}
	if idx.NumShards != 3 {
		t.Fatalf("expected 3 shards, got %d", idx.NumShards)
	}
}

func TestRemoveIndex(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddIndex(IndexMetadata{Name: "my-index", NumShards: 1, State: "open"})
	cs.AddNode(NodeInfo{ID: "node-1", Roles: []NodeRole{RoleData}})
	cs.AssignShard("my-index", 0, "node-1", true)
	cs.RemoveIndex("my-index")
	_, ok := cs.GetIndex("my-index")
	if ok {
		t.Fatal("expected 'my-index' to be removed")
	}
	shards := cs.ShardsForIndex("my-index")
	if len(shards) != 0 {
		t.Fatalf("expected 0 shards after removal, got %d", len(shards))
	}
}

func TestAssignShard(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddIndex(IndexMetadata{Name: "idx", NumShards: 2, State: "open"})
	cs.AddNode(NodeInfo{ID: "node-1", Roles: []NodeRole{RoleData}})
	cs.AssignShard("idx", 0, "node-1", true)
	cs.AssignShard("idx", 1, "node-1", true)

	shards := cs.ShardsForIndex("idx")
	if len(shards) != 2 {
		t.Fatalf("expected 2 shards, got %d", len(shards))
	}
	for _, s := range shards {
		if s.State != ShardStarted {
			t.Fatalf("expected shard state STARTED, got %s", s.State)
		}
	}
}

func TestAssignShardUpdate(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddIndex(IndexMetadata{Name: "idx", NumShards: 1, State: "open"})
	cs.AddNode(NodeInfo{ID: "node-1", Roles: []NodeRole{RoleData}})
	cs.AddNode(NodeInfo{ID: "node-2", Roles: []NodeRole{RoleData}})
	cs.AssignShard("idx", 0, "node-1", true)
	// Re-assign same shard to different node; should update in-place.
	cs.AssignShard("idx", 0, "node-2", true)
	shards := cs.ShardsForIndex("idx")
	if len(shards) != 1 {
		t.Fatalf("expected 1 shard (dedup), got %d", len(shards))
	}
	if shards[0].NodeID != "node-2" {
		t.Fatalf("expected shard on node-2, got %s", shards[0].NodeID)
	}
}

func TestHealth(t *testing.T) {
	cs := NewClusterState("test-cluster")
	node := NodeInfo{ID: "node-1", Roles: []NodeRole{RoleMaster, RoleData}}
	cs.AddNode(node)
	cs.AddIndex(IndexMetadata{Name: "idx", NumShards: 2, State: "open"})
	cs.AssignShard("idx", 0, "node-1", true)
	cs.AssignShard("idx", 1, "node-1", true)

	h := cs.Health()
	if h.Status != "green" {
		t.Fatalf("expected green, got %s", h.Status)
	}
	if h.ActivePrimaryShards != 2 {
		t.Fatalf("expected 2 active primary shards, got %d", h.ActivePrimaryShards)
	}
	if h.NumberOfNodes != 1 {
		t.Fatalf("expected 1 node, got %d", h.NumberOfNodes)
	}
	if h.NumberOfDataNodes != 1 {
		t.Fatalf("expected 1 data node, got %d", h.NumberOfDataNodes)
	}
}

func TestHealthYellow(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddNode(NodeInfo{ID: "node-1", Roles: []NodeRole{RoleData}})
	// Index expects 2 shards but only 1 assigned.
	cs.AddIndex(IndexMetadata{Name: "idx", NumShards: 2, State: "open"})
	cs.AssignShard("idx", 0, "node-1", true)

	h := cs.Health()
	if h.Status != "yellow" {
		t.Fatalf("expected yellow, got %s", h.Status)
	}
	if h.UnassignedShards != 1 {
		t.Fatalf("expected 1 unassigned shard, got %d", h.UnassignedShards)
	}
}

func TestHealthRed(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddNode(NodeInfo{ID: "node-1", Roles: []NodeRole{RoleData}})
	// Index expects 1 shard, none assigned.
	cs.AddIndex(IndexMetadata{Name: "idx", NumShards: 1, State: "open"})

	h := cs.Health()
	if h.Status != "red" {
		t.Fatalf("expected red, got %s", h.Status)
	}
}

func TestSetMaster(t *testing.T) {
	cs := NewClusterState("test-cluster")
	cs.AddNode(NodeInfo{ID: "node-1"})
	cs.SetMaster("node-1")
	if !cs.IsMaster("node-1") {
		t.Fatal("node-1 should be master")
	}
	if cs.IsMaster("node-2") {
		t.Fatal("node-2 should not be master")
	}
}
