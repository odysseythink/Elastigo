package raft

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	hraft "github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb/v2"
)

type RaftNode struct {
	raft *hraft.Raft
	fsm  *ClusterFSM
}

func NewRaftNode(nodeID, dataDir, bindAddr, clusterName string, bootstrap bool) (*RaftNode, error) {
	fsm := NewClusterFSM(clusterName)
	config := hraft.DefaultConfig()
	config.LocalID = hraft.ServerID(nodeID)

	raftDir := filepath.Join(dataDir, "raft")
	os.MkdirAll(raftDir, 0755)

	store, err := raftboltdb.NewBoltStore(filepath.Join(raftDir, "raft.db"))
	if err != nil {
		return nil, fmt.Errorf("bolt store: %w", err)
	}

	snaps, err := hraft.NewFileSnapshotStore(raftDir, 3, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("snapshot store: %w", err)
	}

	addr, _ := net.ResolveTCPAddr("tcp", bindAddr)
	transport, err := hraft.NewTCPTransport(bindAddr, addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("transport: %w", err)
	}

	r, err := hraft.NewRaft(config, fsm, store, store, snaps, transport)
	if err != nil {
		return nil, fmt.Errorf("new raft: %w", err)
	}

	if bootstrap {
		r.BootstrapCluster(hraft.Configuration{
			Servers: []hraft.Server{{ID: hraft.ServerID(nodeID), Address: hraft.ServerAddress(bindAddr)}},
		})
	}

	return &RaftNode{raft: r, fsm: fsm}, nil
}

func (rn *RaftNode) Apply(cmd Command) error {
	data, _ := json.Marshal(cmd)
	return rn.raft.Apply(data, 5*time.Second).Error()
}

func (rn *RaftNode) IsLeader() bool        { return rn.raft.State() == hraft.Leader }
func (rn *RaftNode) State() *ClusterFSM   { return rn.fsm }
func (rn *RaftNode) AddVoter(id, addr string) error {
	return rn.raft.AddVoter(hraft.ServerID(id), hraft.ServerAddress(addr), 0, 5*time.Second).Error()
}
func (rn *RaftNode) Shutdown() error { return rn.raft.Shutdown().Error() }
