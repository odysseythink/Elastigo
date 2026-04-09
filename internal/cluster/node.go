package cluster

import "fmt"

// NodeRole represents the role a node can play in the cluster.
type NodeRole string

const (
	RoleMaster NodeRole = "master"
	RoleData   NodeRole = "data"
	RoleIngest NodeRole = "ingest"
)

// NodeInfo holds metadata about a cluster node.
type NodeInfo struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Host          string     `json:"host"`
	HTTPPort      int        `json:"http_port"`
	TransportPort int        `json:"transport_port"`
	Roles         []NodeRole `json:"roles"`
}

// HasRole returns true if the node has the given role.
func (n NodeInfo) HasRole(role NodeRole) bool {
	for _, r := range n.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// TransportAddr returns "host:transport_port".
func (n NodeInfo) TransportAddr() string {
	return fmt.Sprintf("%s:%d", n.Host, n.TransportPort)
}

// HTTPAddr returns "host:http_port".
func (n NodeInfo) HTTPAddr() string {
	return fmt.Sprintf("%s:%d", n.Host, n.HTTPPort)
}
