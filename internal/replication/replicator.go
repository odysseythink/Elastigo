// Package replication provides synchronous write replication to replica shards.
package replication

import (
	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/transport"
)

// Replicator fans out write operations to replica shards on other nodes.
type Replicator struct {
	clusterState *cluster.ClusterState
	localNodeID  string
	client       *transport.TransportClient
}

// NewReplicator creates a Replicator.
func NewReplicator(cs *cluster.ClusterState, localNodeID string, client *transport.TransportClient) *Replicator {
	return &Replicator{
		clusterState: cs,
		localNodeID:  localNodeID,
		client:       client,
	}
}

// ReplicateIndex replicates a document index operation to all replica targets for the shard.
func (r *Replicator) ReplicateIndex(indexName string, shardID int, doc *document.Document) error {
	targets := r.findReplicaTargets(indexName, shardID)
	for _, target := range targets {
		node, ok := r.clusterState.GetNode(target.NodeID)
		if !ok {
			continue
		}
		if err := r.client.ReplicateIndex(node.TransportAddr(), indexName, shardID, doc); err != nil {
			return err
		}
	}
	return nil
}

// ReplicateDelete replicates a document delete operation to all replica targets for the shard.
func (r *Replicator) ReplicateDelete(indexName string, shardID int, docID string) error {
	targets := r.findReplicaTargets(indexName, shardID)
	for _, target := range targets {
		node, ok := r.clusterState.GetNode(target.NodeID)
		if !ok {
			continue
		}
		if err := r.client.ReplicateDelete(node.TransportAddr(), indexName, shardID, docID); err != nil {
			return err
		}
	}
	return nil
}

// findReplicaTargets returns STARTED replica shards for the given index/shard that are on other nodes.
func (r *Replicator) findReplicaTargets(indexName string, shardID int) []cluster.ShardRouting {
	all := r.clusterState.ShardsForIndex(indexName)
	var targets []cluster.ShardRouting
	for _, s := range all {
		if !s.Primary && s.State == cluster.ShardStarted && s.NodeID != r.localNodeID && s.ShardID == shardID {
			targets = append(targets, s)
		}
	}
	return targets
}
