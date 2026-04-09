package raft

import (
	"encoding/json"
	"testing"

	hraft "github.com/hashicorp/raft"
)

func TestFSMApplyAddNode(t *testing.T) {
	fsm := NewClusterFSM("test")
	cmd := Command{Type: CmdAddNode, Payload: map[string]interface{}{"ID": "node-1", "Name": "n1"}}
	data, _ := json.Marshal(cmd)
	fsm.Apply(&hraft.Log{Data: data})
	if _, ok := fsm.State().GetNode("node-1"); !ok {
		t.Error("node-1 should exist")
	}
}

func TestFSMApplyAddIndex(t *testing.T) {
	fsm := NewClusterFSM("test")
	cmd := Command{Type: CmdAddIndex, Payload: map[string]interface{}{"name": "idx", "num_shards": float64(3), "num_replicas": float64(1)}}
	data, _ := json.Marshal(cmd)
	fsm.Apply(&hraft.Log{Data: data})
	idx, ok := fsm.State().GetIndex("idx")
	if !ok {
		t.Fatal("index not found")
	}
	if idx.NumShards != 3 {
		t.Errorf("expected 3 shards")
	}
	if idx.NumReplicas != 1 {
		t.Errorf("expected 1 replica")
	}
}
