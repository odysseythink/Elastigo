package raft

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"

	hraft "github.com/hashicorp/raft"
	"github.com/odysseythink/Elastigo/internal/cluster"
)

type CommandType string

const (
	CmdAddNode     CommandType = "add_node"
	CmdRemoveNode  CommandType = "remove_node"
	CmdAddIndex    CommandType = "add_index"
	CmdRemoveIndex CommandType = "remove_index"
	CmdAssignShard CommandType = "assign_shard"
	CmdSetMaster   CommandType = "set_master"
)

type Command struct {
	Type    CommandType            `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

type ClusterFSM struct {
	mu    sync.RWMutex
	state *cluster.ClusterState
}

func NewClusterFSM(clusterName string) *ClusterFSM {
	return &ClusterFSM{state: cluster.NewClusterState(clusterName)}
}

func (f *ClusterFSM) State() *cluster.ClusterState {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.state
}

func (f *ClusterFSM) Apply(log *hraft.Log) interface{} {
	var cmd Command
	if err := json.Unmarshal(log.Data, &cmd); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	switch cmd.Type {
	case CmdAddNode:
		data, _ := json.Marshal(cmd.Payload)
		var node cluster.NodeInfo
		json.Unmarshal(data, &node)
		f.state.AddNode(node)
	case CmdRemoveNode:
		id, _ := cmd.Payload["node_id"].(string)
		f.state.RemoveNode(id)
	case CmdAddIndex:
		name, _ := cmd.Payload["name"].(string)
		ns := int(cmd.Payload["num_shards"].(float64))
		nr := 0
		if v, ok := cmd.Payload["num_replicas"].(float64); ok {
			nr = int(v)
		}
		f.state.AddIndex(cluster.IndexMetadata{Name: name, NumShards: ns, NumReplicas: nr, State: "open"})
	case CmdRemoveIndex:
		name, _ := cmd.Payload["name"].(string)
		f.state.RemoveIndex(name)
	case CmdAssignShard:
		idx, _ := cmd.Payload["index"].(string)
		sid := int(cmd.Payload["shard_id"].(float64))
		nid, _ := cmd.Payload["node_id"].(string)
		pri, _ := cmd.Payload["primary"].(bool)
		f.state.AssignShard(idx, sid, nid, pri)
	case CmdSetMaster:
		id, _ := cmd.Payload["node_id"].(string)
		f.state.SetMaster(id)
	}
	return nil
}

func (f *ClusterFSM) Snapshot() (hraft.FSMSnapshot, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	data, err := json.Marshal(f.state)
	if err != nil {
		return nil, err
	}
	return &fsmSnapshot{data: data}, nil
}

func (f *ClusterFSM) Restore(rc io.ReadCloser) error {
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	var state cluster.ClusterState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	f.mu.Lock()
	f.state = &state
	f.mu.Unlock()
	return nil
}

type fsmSnapshot struct{ data []byte }

func (s *fsmSnapshot) Persist(sink hraft.SnapshotSink) error {
	if _, err := sink.Write(s.data); err != nil {
		sink.Cancel()
		return err
	}
	return sink.Close()
}
func (s *fsmSnapshot) Release() {}
