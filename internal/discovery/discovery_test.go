package discovery

import (
	"testing"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/transport"
)

func newDiscovery(localNode cluster.NodeInfo) *Discovery {
	cs := cluster.NewClusterState("test-cluster")
	client := transport.NewTransportClient()
	cfg := Config{
		SeedHosts: nil,
		LocalNode: localNode,
	}
	return New(cfg, cs, client)
}

func TestElectLeader_SingleNode(t *testing.T) {
	d := newDiscovery(cluster.NodeInfo{ID: "node-a", Roles: []cluster.NodeRole{cluster.RoleMaster}})
	nodes := []cluster.NodeInfo{
		{ID: "node-a", Roles: []cluster.NodeRole{cluster.RoleMaster}},
	}
	leader := d.ElectLeader(nodes)
	if leader != "node-a" {
		t.Fatalf("expected node-a, got %q", leader)
	}
}

func TestElectLeader_MultipleNodes(t *testing.T) {
	d := newDiscovery(cluster.NodeInfo{ID: "node-z", Roles: []cluster.NodeRole{cluster.RoleMaster}})
	nodes := []cluster.NodeInfo{
		{ID: "node-z", Roles: []cluster.NodeRole{cluster.RoleMaster}},
		{ID: "node-a", Roles: []cluster.NodeRole{cluster.RoleMaster}},
		{ID: "node-m", Roles: []cluster.NodeRole{cluster.RoleMaster}},
	}
	leader := d.ElectLeader(nodes)
	// Lexicographically lowest ID should win.
	if leader != "node-a" {
		t.Fatalf("expected node-a, got %q", leader)
	}
}

func TestElectLeader_NoMasterEligible(t *testing.T) {
	d := newDiscovery(cluster.NodeInfo{ID: "node-1", Roles: []cluster.NodeRole{cluster.RoleData}})
	nodes := []cluster.NodeInfo{
		{ID: "node-1", Roles: []cluster.NodeRole{cluster.RoleData}},
		{ID: "node-2", Roles: []cluster.NodeRole{cluster.RoleIngest}},
	}
	leader := d.ElectLeader(nodes)
	if leader != "" {
		t.Fatalf("expected empty string (no master-eligible nodes), got %q", leader)
	}
}

func TestElectLeader_MixedRoles(t *testing.T) {
	d := newDiscovery(cluster.NodeInfo{ID: "node-1", Roles: []cluster.NodeRole{cluster.RoleMaster}})
	nodes := []cluster.NodeInfo{
		{ID: "node-b", Roles: []cluster.NodeRole{cluster.RoleData}},          // not master eligible
		{ID: "node-c", Roles: []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData}}, // eligible
		{ID: "node-a", Roles: []cluster.NodeRole{cluster.RoleMaster}},        // eligible
	}
	leader := d.ElectLeader(nodes)
	if leader != "node-a" {
		t.Fatalf("expected node-a, got %q", leader)
	}
}

func TestBootstrapSelfElect(t *testing.T) {
	localNode := cluster.NodeInfo{
		ID:    "local-1",
		Name:  "local",
		Host:  "localhost",
		Roles: []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData},
	}
	cs := cluster.NewClusterState("test-cluster")
	client := transport.NewTransportClient()
	cfg := Config{
		SeedHosts: []string{}, // no seeds — must self-elect
		LocalNode: localNode,
	}
	d := New(cfg, cs, client)
	d.Bootstrap()

	if !cs.IsMaster("local-1") {
		t.Fatal("expected local-1 to be master after self-election")
	}
	_, ok := cs.GetNode("local-1")
	if !ok {
		t.Fatal("expected local-1 to be in cluster state")
	}
}
