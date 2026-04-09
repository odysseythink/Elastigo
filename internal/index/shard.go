package index

import (
	"fmt"
	"hash/fnv"
	"log"
	"os"
	"path/filepath"

	"github.com/odysseythink/Elastigo/internal/analysis"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/vector"
)


// ShardedIndex wraps N BlugeEngines, routing documents to shards via FNV-1a hash.
type ShardedIndex struct {
	name             string
	shards           []*BlugeEngine
	numShards        int
	mapping          *mapping.IndexMapping
	replicator       Replicator
	vectorIndices    map[string]*vector.VectorIndex
	analyzerRegistry *analysis.Registry
}

// NewShardedIndex creates a ShardedIndex with numShards BlugeEngines.
// If dataDir is empty, all shards are in-memory. Otherwise shard paths are
// dataDir/name/shard-N.
func NewShardedIndex(name, dataDir string, m *mapping.IndexMapping, numShards int) (*ShardedIndex, error) {
	if numShards <= 0 {
		return nil, fmt.Errorf("numShards must be > 0, got %d", numShards)
	}

	shards := make([]*BlugeEngine, numShards)
	for i := 0; i < numShards; i++ {
		var path string
		var translogPath string
		if dataDir != "" {
			path = filepath.Join(dataDir, name, fmt.Sprintf("shard-%d", i))
			translogPath = filepath.Join(dataDir, name, fmt.Sprintf("shard-%d", i), "translog")
			// Create parent directory for translog.
			if err := os.MkdirAll(filepath.Dir(translogPath), 0755); err != nil {
				// Close any already-opened shards before returning.
				for j := 0; j < i; j++ {
					_ = shards[j].Close()
				}
				return nil, fmt.Errorf("create translog parent dir for shard %d: %w", i, err)
			}
		}
		eng, err := NewBlugeEngine(path, m, translogPath)
		if err != nil {
			// Close any already-opened shards before returning.
			for j := 0; j < i; j++ {
				_ = shards[j].Close()
			}
			return nil, fmt.Errorf("create shard %d: %w", i, err)
		}
		shards[i] = eng
	}

	// Build vector indices for dense_vector fields.
	vectorIndices := make(map[string]*vector.VectorIndex)
	if m != nil {
		for fieldName, fd := range m.Fields {
			if fd.Type == mapping.FieldTypeDenseVector {
				sim := fd.Similarity
				if sim == "" {
					sim = "cosine"
				}
				vectorIndices[fieldName] = vector.NewVectorIndex(fd.Dims, sim)
			}
		}
	}

	return &ShardedIndex{
		name:          name,
		shards:        shards,
		numShards:     numShards,
		mapping:       m,
		vectorIndices: vectorIndices,
	}, nil
}

// SetReplicator sets the replicator for shard mutations. Nil is safe (no replication).
func (s *ShardedIndex) SetReplicator(r Replicator) {
	s.replicator = r
}

// SetAnalyzerRegistry sets a per-index analyzer registry.
func (s *ShardedIndex) SetAnalyzerRegistry(r *analysis.Registry) {
	s.analyzerRegistry = r
}

// AnalyzerRegistry returns the per-index analyzer registry, or nil if not set.
func (s *ShardedIndex) AnalyzerRegistry() *analysis.Registry {
	return s.analyzerRegistry
}

// routeToShard returns the shard index for the given docID using FNV-1a hash.
func routeToShard(docID string, numShards int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(docID))
	return int(h.Sum32()) % numShards
}

// shardFor returns the BlugeEngine responsible for the given docID.
func (s *ShardedIndex) shardFor(docID string) *BlugeEngine {
	return s.shards[routeToShard(docID, s.numShards)]
}

// Index routes the document to the correct shard and indexes it.
func (s *ShardedIndex) Index(doc *document.Document) (*IndexResult, error) {
	shardID := routeToShard(doc.ID, s.numShards)
	result, err := s.shards[shardID].Index(doc)
	if err != nil {
		return nil, err
	}

	// Update vector indices for any dense_vector fields in the document.
	for fieldName, vi := range s.vectorIndices {
		if raw, ok := doc.Source[fieldName]; ok {
			if vec := toFloat32Slice(raw); vec != nil {
				vi.Add(doc.ID, vec)
			}
		}
	}

	if s.replicator != nil {
		if rerr := s.replicator.ReplicateIndex(s.name, shardID, doc); rerr != nil {
			log.Printf("replication error (index %s shard %d doc %s): %v", s.name, shardID, doc.ID, rerr)
		}
	}
	return result, nil
}

// Get retrieves a document by ID from the correct shard.
func (s *ShardedIndex) Get(id string) (*document.Document, error) {
	return s.shardFor(id).Get(id)
}

// Delete removes a document by ID from the correct shard.
func (s *ShardedIndex) Delete(id string) (*DeleteResult, error) {
	shardID := routeToShard(id, s.numShards)
	result, err := s.shards[shardID].Delete(id)
	if err != nil {
		return nil, err
	}

	// Remove from all vector indices.
	for _, vi := range s.vectorIndices {
		vi.Delete(id)
	}

	if s.replicator != nil {
		if rerr := s.replicator.ReplicateDelete(s.name, shardID, id); rerr != nil {
			log.Printf("replication error (delete %s shard %d doc %s): %v", s.name, shardID, id, rerr)
		}
	}
	return result, nil
}

// Update applies a partial source update to a document in the correct shard.
func (s *ShardedIndex) Update(id string, partialSource map[string]interface{}) (*IndexResult, error) {
	shardID := routeToShard(id, s.numShards)
	result, err := s.shards[shardID].Update(id, partialSource)
	if err != nil {
		return nil, err
	}
	if s.replicator != nil {
		// Fetch the updated document to replicate the merged source.
		if updated, gerr := s.shards[shardID].Get(id); gerr == nil && updated != nil {
			updated.Index = s.name
			if rerr := s.replicator.ReplicateIndex(s.name, shardID, updated); rerr != nil {
				log.Printf("replication error (update %s shard %d doc %s): %v", s.name, shardID, id, rerr)
			}
		}
	}
	return result, nil
}

// DocCount returns the total number of documents across all shards.
func (s *ShardedIndex) DocCount() (uint64, error) {
	var total uint64
	for i, shard := range s.shards {
		count, err := shard.DocCount()
		if err != nil {
			return 0, fmt.Errorf("shard %d doc count: %w", i, err)
		}
		total += count
	}
	return total, nil
}

// Close closes all shard engines. All errors are collected and the first is returned.
func (s *ShardedIndex) Close() error {
	var firstErr error
	for i, shard := range s.shards {
		if err := shard.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close shard %d: %w", i, err)
		}
	}
	return firstErr
}

// Name returns the index name.
func (s *ShardedIndex) Name() string {
	return s.name
}

// NumShards returns the number of shards.
func (s *ShardedIndex) NumShards() int {
	return s.numShards
}

// Mapping returns the IndexMapping shared by all shards.
func (s *ShardedIndex) Mapping() *mapping.IndexMapping {
	return s.mapping
}

// Shards returns the slice of underlying BlugeEngine shards.
func (s *ShardedIndex) Shards() []*BlugeEngine {
	return s.shards
}

// SearchKNN searches the vector index for the given field and returns the top-k results.
// Returns nil if no vector index exists for the field.
func (s *ShardedIndex) SearchKNN(field string, queryVec []float32, k int) []vector.SearchResult {
	vi, ok := s.vectorIndices[field]
	if !ok {
		return nil
	}
	return vi.Search(queryVec, k)
}

// toFloat32Slice converts a JSON-decoded []interface{} (of float64 elements) to []float32.
// Returns nil if the conversion is not possible.
func toFloat32Slice(v interface{}) []float32 {
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]float32, len(raw))
	for i, elem := range raw {
		f, ok := elem.(float64)
		if !ok {
			return nil
		}
		out[i] = float32(f)
	}
	return out
}
