package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/odysseythink/Elastigo/internal/cluster"
)

func newTestSetup(t *testing.T) (*cluster.ClusterState, *TransportServer, *httptest.Server, *TransportClient) {
	t.Helper()
	cs := cluster.NewClusterState("test-cluster")
	cs.AddNode(cluster.NodeInfo{
		ID:            "local-node",
		Name:          "local",
		Host:          "localhost",
		HTTPPort:      9200,
		TransportPort: 9300,
		Roles:         []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData},
	})
	cs.SetMaster("local-node")

	ts := NewTransportServer(cs, "local-node")
	srv := httptest.NewServer(ts.Handler())
	client := NewTransportClient()
	return cs, ts, srv, client
}

func TestPing(t *testing.T) {
	_, _, srv, client := newTestSetup(t)
	defer srv.Close()

	// Strip http:// prefix to get addr.
	addr := strings.TrimPrefix(srv.URL, "http://")
	ok, err := client.Ping(addr)
	if err != nil {
		t.Fatalf("Ping error: %v", err)
	}
	if !ok {
		t.Fatal("expected Ping to return true")
	}
}

func TestPingEndpointDirect(t *testing.T) {
	cs := cluster.NewClusterState("test-cluster")
	ts := NewTransportServer(cs, "my-node")
	srv := httptest.NewServer(ts.Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/internal/ping")
	if err != nil {
		t.Fatalf("GET /internal/ping: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
	if body["node_id"] != "my-node" {
		t.Fatalf("expected node_id=my-node, got %q", body["node_id"])
	}
}

func TestGetClusterState(t *testing.T) {
	_, _, srv, client := newTestSetup(t)
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	remoteCS, err := client.GetClusterState(addr)
	if err != nil {
		t.Fatalf("GetClusterState error: %v", err)
	}
	if remoteCS.ClusterName != "test-cluster" {
		t.Fatalf("expected cluster name 'test-cluster', got %q", remoteCS.ClusterName)
	}
	nodes := remoteCS.Nodes()
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
}

func TestJoinCluster(t *testing.T) {
	cs, _, srv, client := newTestSetup(t)
	defer srv.Close()

	newNode := cluster.NodeInfo{
		ID:    "new-node",
		Name:  "new",
		Host:  "10.0.0.2",
		Roles: []cluster.NodeRole{cluster.RoleData},
	}
	addr := strings.TrimPrefix(srv.URL, "http://")
	if err := client.JoinCluster(addr, newNode); err != nil {
		t.Fatalf("JoinCluster error: %v", err)
	}
	_, ok := cs.GetNode("new-node")
	if !ok {
		t.Fatal("expected new-node to be in cluster state after join")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	cs := cluster.NewClusterState("test-cluster")
	ts := NewTransportServer(cs, "node-1")
	srv := httptest.NewServer(ts.Handler())
	defer srv.Close()

	// POST to ping should return 405.
	resp, err := http.Post(srv.URL+"/internal/ping", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /internal/ping: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}

	// GET to join should return 405.
	resp2, err := http.Get(srv.URL + "/internal/cluster/join")
	if err != nil {
		t.Fatalf("GET /internal/cluster/join: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp2.StatusCode)
	}
}
