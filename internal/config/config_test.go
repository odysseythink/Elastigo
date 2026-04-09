package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.HTTPPort != 9200 {
		t.Errorf("expected default HTTP port 9200, got %d", cfg.HTTPPort)
	}
	if cfg.DataDir != "data" {
		t.Errorf("expected default data dir 'data', got %s", cfg.DataDir)
	}
	if cfg.NodeName == "" {
		t.Error("expected non-empty node name")
	}
	if cfg.ClusterName != "elasticsearch" {
		t.Errorf("expected default cluster name 'elasticsearch', got %s", cfg.ClusterName)
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("ESGO_HTTP_PORT", "9300")
	t.Setenv("ESGO_DATA_DIR", "/tmp/esgo-test")
	t.Setenv("ESGO_NODE_NAME", "test-node")
	t.Setenv("ESGO_CLUSTER_NAME", "test-cluster")

	cfg := FromEnv()
	if cfg.HTTPPort != 9300 {
		t.Errorf("expected HTTP port 9300, got %d", cfg.HTTPPort)
	}
	if cfg.DataDir != "/tmp/esgo-test" {
		t.Errorf("expected data dir '/tmp/esgo-test', got %s", cfg.DataDir)
	}
	if cfg.NodeName != "test-node" {
		t.Errorf("expected node name 'test-node', got %s", cfg.NodeName)
	}
	if cfg.ClusterName != "test-cluster" {
		t.Errorf("expected cluster name 'test-cluster', got %s", cfg.ClusterName)
	}
}
