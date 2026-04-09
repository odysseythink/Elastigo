package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// KnnQuery represents an Elasticsearch kNN vector search.
// The actual vector search is performed by the vector index, not Bluge.
// ToBluge() returns a match_all so the caller can use the Bluge scaffold
// if needed, but the real results come from SearchKNN on the ShardedIndex.
type KnnQuery struct {
	Field         string
	QueryVector   []float32
	K             int
	NumCandidates int
}

// parseKnnQuery parses a kNN search body (the value of the "knn" key in the
// request body, or the body of a "knn" query clause).
func parseKnnQuery(body map[string]interface{}) (*KnnQuery, error) {
	q := &KnnQuery{}

	q.Field, _ = body["field"].(string)

	if vecRaw, ok := body["query_vector"]; ok {
		vecSlice, ok := vecRaw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("knn query_vector must be an array")
		}
		q.QueryVector = make([]float32, len(vecSlice))
		for i, v := range vecSlice {
			f, ok := v.(float64)
			if !ok {
				return nil, fmt.Errorf("knn query_vector element %d is not a number", i)
			}
			q.QueryVector[i] = float32(f)
		}
	}

	if k, ok := body["k"]; ok {
		if kf, ok := k.(float64); ok {
			q.K = int(kf)
		}
	}
	if q.K <= 0 {
		q.K = 10
	}

	if nc, ok := body["num_candidates"]; ok {
		if ncf, ok := nc.(float64); ok {
			q.NumCandidates = int(ncf)
		}
	}

	return q, nil
}

// Type returns "knn".
func (k *KnnQuery) Type() string { return "knn" }

// ToBluge returns a match_all query. The real vector search is done separately
// via ShardedIndex.SearchKNN.
func (k *KnnQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewMatchAllQuery(), nil
}
