package index

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strconv"
	"sync"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/transport"
)

// IndexTemplate holds a template definition used when creating new indices.
type IndexTemplate struct {
	IndexPatterns []string
	Mappings      *mapping.IndexMapping
	Order         int
}

// Replicator is the interface used for write replication.
// It matches replication.Replicator without creating an import cycle.
type Replicator interface {
	ReplicateIndex(indexName string, shardID int, doc *document.Document) error
	ReplicateDelete(indexName string, shardID int, docID string) error
}

type IndicesService struct {
	indices         map[string]*ShardedIndex
	aliases         map[string]string // alias -> indexName
	templates       map[string]*IndexTemplate
	dataDir         string
	DefaultShards   int
	DefaultReplicas int
	mu              sync.RWMutex
	ClusterState    *cluster.ClusterState
	LocalNodeID     string
	replicator      Replicator
}

// localNodeID generates a stable node ID from hostname + pid.
func localNodeID() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "localhost"
	}
	return hostname + "-" + strconv.Itoa(os.Getpid())
}

func NewIndicesService(dataDir string) *IndicesService {
	return NewIndicesServiceWithConfig(dataDir, "elasticsearch", "")
}

// NewIndicesServiceWithConfig creates an IndicesService with explicit cluster
// name and node ID (empty nodeID generates one from hostname+pid).
func NewIndicesServiceWithConfig(dataDir, clusterName, nodeID string) *IndicesService {
	if nodeID == "" {
		nodeID = localNodeID()
	}
	cs := cluster.NewClusterState(clusterName)
	// Register the local node (roles determined by config; default master+data).
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "localhost"
	}
	localNode := cluster.NodeInfo{
		ID:    nodeID,
		Name:  nodeID,
		Host:  hostname,
		Roles: []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData, cluster.RoleIngest},
	}
	cs.AddNode(localNode)
	cs.SetMaster(nodeID)

	return &IndicesService{
		indices:       make(map[string]*ShardedIndex),
		aliases:       make(map[string]string),
		templates:     make(map[string]*IndexTemplate),
		dataDir:       dataDir,
		DefaultShards: 1,
		ClusterState:  cs,
		LocalNodeID:   nodeID,
	}
}

// SetReplicator sets the replicator used for shard replication.
func (s *IndicesService) SetReplicator(r Replicator) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replicator = r
}

func (s *IndicesService) Create(name string, m *mapping.IndexMapping) error {
	return s.CreateWithShards(name, m, s.DefaultShards)
}

// CreateWithShards creates an index with the specified number of shards using the default replica count.
func (s *IndicesService) CreateWithShards(name string, m *mapping.IndexMapping, numShards int) error {
	return s.CreateWithShardsAndReplicas(name, m, numShards, s.DefaultReplicas)
}

// CreateWithShardsAndReplicas creates an index with the specified number of shards and replicas.
func (s *IndicesService) CreateWithShardsAndReplicas(name string, m *mapping.IndexMapping, numShards, numReplicas int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.indices[name]; exists {
		return fmt.Errorf("index [%s] already exists", name)
	}

	// If no mapping provided (or it's the zero-value default), check for a matching template.
	if m == nil {
		if tmpl := s.matchTemplateNoLock(name); tmpl != nil && tmpl.Mappings != nil {
			m = tmpl.Mappings
		} else {
			m = mapping.NewIndexMapping()
		}
	}

	if numShards <= 0 {
		numShards = s.DefaultShards
	}
	if numReplicas < 0 {
		numReplicas = 0
	}

	si, err := NewShardedIndex(name, s.dataDir, m, numShards)
	if err != nil {
		return fmt.Errorf("create sharded index [%s]: %w", name, err)
	}
	// Wire up replicator if set.
	si.SetReplicator(s.replicator)
	s.indices[name] = si

	// Update cluster state.
	if s.ClusterState != nil {
		s.ClusterState.AddIndex(cluster.IndexMetadata{
			Name:        name,
			NumShards:   numShards,
			NumReplicas: numReplicas,
			State:       "open",
		})
		// Assign primary shards to local node.
		for i := 0; i < numShards; i++ {
			s.ClusterState.AssignShard(name, i, s.LocalNodeID, true)
		}
		// Assign replica shards to other data nodes if possible.
		if numReplicas > 0 {
			var otherDataNodes []cluster.NodeInfo
			for _, node := range s.ClusterState.Nodes() {
				if node.ID != s.LocalNodeID && node.HasRole(cluster.RoleData) {
					otherDataNodes = append(otherDataNodes, node)
				}
			}
			for i := 0; i < numShards; i++ {
				for r := 0; r < numReplicas; r++ {
					if len(otherDataNodes) > 0 {
						// Round-robin across available data nodes.
						target := otherDataNodes[(i*numReplicas+r)%len(otherDataNodes)]
						s.ClusterState.AssignShard(name, i, target.ID, false)
					}
					// If no other nodes, replica stays UNASSIGNED (cluster health = yellow).
					// The totalExpected count in Health() already accounts for it.
				}
			}
		}
	}
	return nil
}

func (s *IndicesService) Get(name string) (*ShardedIndex, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	si, ok := s.indices[name]
	if !ok {
		// Check aliases.
		if resolved, aliasOK := s.aliases[name]; aliasOK {
			si, ok = s.indices[resolved]
		}
	}
	return si, ok
}

func (s *IndicesService) Exists(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.indices[name]; ok {
		return true
	}
	// Check aliases.
	if resolved, ok := s.aliases[name]; ok {
		_, ok = s.indices[resolved]
		return ok
	}
	return false
}

func (s *IndicesService) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	si, ok := s.indices[name]
	if !ok {
		return fmt.Errorf("index [%s] not found", name)
	}
	si.Close()
	delete(s.indices, name)
	// Remove any aliases pointing to the deleted index.
	for alias, target := range s.aliases {
		if target == name {
			delete(s.aliases, alias)
		}
	}
	// Update cluster state.
	if s.ClusterState != nil {
		s.ClusterState.RemoveIndex(name)
	}
	return nil
}

func (s *IndicesService) List() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, 0, len(s.indices))
	for name := range s.indices {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (s *IndicesService) GetMapping(name string) (*mapping.IndexMapping, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	si, ok := s.indices[name]
	if !ok {
		// Check aliases.
		if resolved, aliasOK := s.aliases[name]; aliasOK {
			si, ok = s.indices[resolved]
		}
	}
	if !ok {
		return nil, false
	}
	return si.Mapping(), true
}

func (s *IndicesService) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, si := range s.indices {
		si.Close()
	}
}

// --- Alias methods ---

// AddAlias creates an alias pointing to indexName. Returns an error if the
// index does not exist.
func (s *IndicesService) AddAlias(alias, indexName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.indices[indexName]; !ok {
		return fmt.Errorf("index [%s] not found", indexName)
	}
	s.aliases[alias] = indexName
	return nil
}

// RemoveAlias removes an alias. Returns an error if the alias does not exist.
func (s *IndicesService) RemoveAlias(alias string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.aliases[alias]; !ok {
		return fmt.Errorf("alias [%s] not found", alias)
	}
	delete(s.aliases, alias)
	return nil
}

// ResolveAlias returns the index name for the given alias (or index name).
func (s *IndicesService) ResolveAlias(name string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if resolved, ok := s.aliases[name]; ok {
		return resolved, true
	}
	return "", false
}

// GetAliases returns all alias names that point to the given index.
func (s *IndicesService) GetAliases(indexName string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []string
	for alias, target := range s.aliases {
		if target == indexName {
			result = append(result, alias)
		}
	}
	sort.Strings(result)
	return result
}

// --- Template methods ---

// PutTemplate creates or replaces a named index template.
func (s *IndicesService) PutTemplate(name string, tmpl *IndexTemplate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.templates[name] = tmpl
}

// GetTemplate returns the named template and whether it exists.
func (s *IndicesService) GetTemplate(name string) (*IndexTemplate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tmpl, ok := s.templates[name]
	return tmpl, ok
}

// DeleteTemplate removes a template. Returns true if it existed.
func (s *IndicesService) DeleteTemplate(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.templates[name]; !ok {
		return false
	}
	delete(s.templates, name)
	return true
}

// ListTemplates returns a copy of all templates.
func (s *IndicesService) ListTemplates() map[string]*IndexTemplate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*IndexTemplate, len(s.templates))
	for k, v := range s.templates {
		result[k] = v
	}
	return result
}

// MatchTemplate finds the highest-order template whose patterns match indexName.
func (s *IndicesService) MatchTemplate(indexName string) *IndexTemplate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.matchTemplateNoLock(indexName)
}

// matchTemplateNoLock is the internal, non-locking version of MatchTemplate.
// Must be called with at least an RLock held.
func (s *IndicesService) matchTemplateNoLock(indexName string) *IndexTemplate {
	var best *IndexTemplate
	for _, tmpl := range s.templates {
		for _, pattern := range tmpl.IndexPatterns {
			matched, err := path.Match(pattern, indexName)
			if err != nil {
				continue
			}
			if matched {
				if best == nil || tmpl.Order > best.Order {
					best = tmpl
				}
				break
			}
		}
	}
	return best
}

// GetShardEngine returns the local BlugeEngine for the given index and shard ID.
// It satisfies transport.IndexLookup.
func (s *IndicesService) GetShardEngine(indexName string, shardID int) (transport.ShardEngine, bool) {
	s.mu.RLock()
	si, ok := s.indices[indexName]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	shards := si.Shards()
	if shardID < 0 || shardID >= len(shards) {
		return nil, false
	}
	return &blugeShardAdapter{engine: shards[shardID]}, true
}

// blugeShardAdapter adapts *BlugeEngine to transport.ShardEngine.
type blugeShardAdapter struct {
	engine *BlugeEngine
}

func (a *blugeShardAdapter) IndexDoc(doc *document.Document) error {
	_, err := a.engine.Index(doc)
	return err
}

func (a *blugeShardAdapter) DeleteDoc(id string) error {
	_, err := a.engine.Delete(id)
	return err
}

func (a *blugeShardAdapter) AllDocs() ([]map[string]interface{}, error) {
	return a.engine.AllDocs()
}
