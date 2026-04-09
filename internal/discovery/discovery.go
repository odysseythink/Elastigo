// Package discovery implements seed-based node discovery and simple
// master election for a multi-node cluster.
package discovery

import (
	"log"
	"sort"
	"time"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/transport"
)

// Config holds the configuration for the discovery module.
type Config struct {
	SeedHosts []string
	LocalNode cluster.NodeInfo
}

// Discovery manages cluster membership and leader election.
type Discovery struct {
	cfg          Config
	clusterState *cluster.ClusterState
	client       *transport.TransportClient
}

// New creates a new Discovery instance.
func New(cfg Config, cs *cluster.ClusterState, client *transport.TransportClient) *Discovery {
	return &Discovery{
		cfg:          cfg,
		clusterState: cs,
		client:       client,
	}
}

// Bootstrap adds the local node to the cluster state, attempts to join an
// existing cluster via seed hosts, or self-elects as master if none are found.
func (d *Discovery) Bootstrap() {
	// Always register the local node.
	d.clusterState.AddNode(d.cfg.LocalNode)

	joined := false
	for _, addr := range d.cfg.SeedHosts {
		ok, err := d.client.Ping(addr)
		if err != nil || !ok {
			continue
		}
		// Try to join via this seed host.
		if err := d.client.JoinCluster(addr, d.cfg.LocalNode); err != nil {
			log.Printf("discovery: failed to join via %s: %v", addr, err)
			continue
		}
		// Pull the remote cluster state so we know about other nodes.
		remoteCS, err := d.client.GetClusterState(addr)
		if err == nil {
			for _, n := range remoteCS.Nodes() {
				d.clusterState.AddNode(n)
			}
			if remoteCS.MasterNodeID != "" {
				d.clusterState.SetMaster(remoteCS.MasterNodeID)
			}
		}
		joined = true
		break
	}

	if !joined {
		// Self-elect: we are the only node; elect lowest ID master.
		leader := d.ElectLeader(d.clusterState.Nodes())
		d.clusterState.SetMaster(leader)
		log.Printf("discovery: self-elected master: %s", leader)
	}
}

// ElectLeader picks the master-eligible node with the lexicographically lowest
// ID from the provided list.  Returns "" if no eligible nodes are provided.
func (d *Discovery) ElectLeader(nodes []cluster.NodeInfo) string {
	eligible := make([]string, 0, len(nodes))
	for _, n := range nodes {
		if n.HasRole(cluster.RoleMaster) {
			eligible = append(eligible, n.ID)
		}
	}
	if len(eligible) == 0 {
		return ""
	}
	sort.Strings(eligible)
	return eligible[0]
}

// StartPeriodicPing starts a background goroutine that pings all seed hosts
// at the given interval.  Send on stop to terminate.
func (d *Discovery) StartPeriodicPing(interval time.Duration, stop chan struct{}) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				for _, addr := range d.cfg.SeedHosts {
					ok, err := d.client.Ping(addr)
					if err != nil || !ok {
						log.Printf("discovery: seed host %s unreachable: %v", addr, err)
					}
				}
			}
		}
	}()
}
