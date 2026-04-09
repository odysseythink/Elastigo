package transport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/document"
)

// TransportClient is a lightweight HTTP client for inter-node communication.
type TransportClient struct {
	http *http.Client
}

// NewTransportClient creates a TransportClient with a 5-second timeout.
func NewTransportClient() *TransportClient {
	return &TransportClient{
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

// Ping returns true if the remote node at addr is reachable and healthy.
// addr should be "host:port".
func (c *TransportClient) Ping(addr string) (bool, error) {
	url := fmt.Sprintf("http://%s/internal/ping", addr)
	resp, err := c.http.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK, nil
}

// GetClusterState fetches the cluster state from the node at addr.
func (c *TransportClient) GetClusterState(addr string) (*cluster.ClusterState, error) {
	url := fmt.Sprintf("http://%s/internal/cluster/state", addr)
	resp, err := c.http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var raw struct {
		ClusterName  string                      `json:"cluster_name"`
		Version      int64                       `json:"version"`
		MasterNodeID string                      `json:"master_node_id"`
		Nodes        map[string]cluster.NodeInfo `json:"nodes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode cluster state: %w", err)
	}
	cs := cluster.NewClusterState(raw.ClusterName)
	cs.Version = raw.Version
	cs.MasterNodeID = raw.MasterNodeID
	for _, n := range raw.Nodes {
		cs.AddNode(n)
	}
	return cs, nil
}

// ReplicateIndex sends a replicate-index request to the node at addr.
// addr should be "host:port". The remote node applies the mutation directly (no further replication).
func (c *TransportClient) ReplicateIndex(addr, indexName string, shardID int, doc *document.Document) error {
	url := fmt.Sprintf("http://%s/internal/replicate/%s/%d/index", addr, indexName, shardID)
	payload := map[string]interface{}{
		"doc_id": doc.ID,
		"source": doc.Source,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal replicate index payload: %w", err)
	}
	resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("replicate index rejected with status %d", resp.StatusCode)
	}
	return nil
}

// ReplicateDelete sends a replicate-delete request to the node at addr.
func (c *TransportClient) ReplicateDelete(addr, indexName string, shardID int, docID string) error {
	url := fmt.Sprintf("http://%s/internal/replicate/%s/%d/delete", addr, indexName, shardID)
	payload := map[string]string{"doc_id": docID}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal replicate delete payload: %w", err)
	}
	resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("replicate delete rejected with status %d", resp.StatusCode)
	}
	return nil
}

// GetRecoveryDocs fetches all documents for the given shard from the source node.
// It returns a slice of maps each with "_id" and "_source" keys.
func (c *TransportClient) GetRecoveryDocs(addr, index string, shardID int) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("http://%s/internal/recovery/%s/%d/docs", addr, index, shardID)
	resp, err := c.http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recovery docs rejected with status %d", resp.StatusCode)
	}
	var docs []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&docs); err != nil {
		return nil, fmt.Errorf("decode recovery docs: %w", err)
	}
	return docs, nil
}

// JoinCluster sends a join request to the node at addr, advertising node.
func (c *TransportClient) JoinCluster(addr string, node cluster.NodeInfo) error {
	url := fmt.Sprintf("http://%s/internal/cluster/join", addr)
	body, err := json.Marshal(node)
	if err != nil {
		return fmt.Errorf("marshal node info: %w", err)
	}
	resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("join rejected with status %d", resp.StatusCode)
	}
	return nil
}
