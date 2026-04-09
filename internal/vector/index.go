package vector

import (
	"sort"
	"sync"
)

// SearchResult holds a single kNN search result.
type SearchResult struct {
	DocID string
	Score float32
}

// VectorIndex is a brute-force in-memory vector index.
type VectorIndex struct {
	mu         sync.RWMutex
	dims       int
	similarity string
	vectors    map[string][]float32
}

// NewVectorIndex creates a new VectorIndex with the given dimensionality and
// similarity metric ("cosine", "l2_norm", "euclidean", "dot_product").
func NewVectorIndex(dims int, similarity string) *VectorIndex {
	if similarity == "" {
		similarity = "cosine"
	}
	return &VectorIndex{
		dims:       dims,
		similarity: similarity,
		vectors:    make(map[string][]float32),
	}
}

// Add stores a copy of vec under docID. If docID already exists it is overwritten.
func (vi *VectorIndex) Add(docID string, vec []float32) {
	cp := make([]float32, len(vec))
	copy(cp, vec)

	vi.mu.Lock()
	vi.vectors[docID] = cp
	vi.mu.Unlock()
}

// Delete removes the vector for docID. No-op if docID does not exist.
func (vi *VectorIndex) Delete(docID string) {
	vi.mu.Lock()
	delete(vi.vectors, docID)
	vi.mu.Unlock()
}

// Search performs a brute-force kNN search and returns the top-k results sorted
// by descending score.
func (vi *VectorIndex) Search(queryVec []float32, k int) []SearchResult {
	vi.mu.RLock()
	results := make([]SearchResult, 0, len(vi.vectors))
	for docID, vec := range vi.vectors {
		s := Score(queryVec, vec, vi.similarity)
		results = append(results, SearchResult{DocID: docID, Score: s})
	}
	vi.mu.RUnlock()

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if k > 0 && k < len(results) {
		results = results[:k]
	}
	return results
}

// Count returns the number of vectors stored in the index.
func (vi *VectorIndex) Count() int {
	vi.mu.RLock()
	n := len(vi.vectors)
	vi.mu.RUnlock()
	return n
}
