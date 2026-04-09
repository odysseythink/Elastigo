package search

import "fmt"

// KnnConfig holds the top-level knn search configuration parsed from the
// request body's "knn" key (as opposed to a "knn" query inside "query").
type KnnConfig struct {
	Field         string
	QueryVector   []float32
	K             int
	NumCandidates int
}

// ParseKnnConfig parses the top-level "knn" object from a search request body.
func ParseKnnConfig(body map[string]interface{}) (*KnnConfig, error) {
	cfg := &KnnConfig{}

	field, ok := body["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("knn requires a 'field' string")
	}
	cfg.Field = field

	vecRaw, ok := body["query_vector"]
	if !ok {
		return nil, fmt.Errorf("knn requires 'query_vector'")
	}
	vecSlice, ok := vecRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("knn query_vector must be an array")
	}
	cfg.QueryVector = make([]float32, len(vecSlice))
	for i, v := range vecSlice {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("knn query_vector element %d is not a number", i)
		}
		cfg.QueryVector[i] = float32(f)
	}

	if k, ok := body["k"]; ok {
		if kf, ok := k.(float64); ok {
			cfg.K = int(kf)
		}
	}
	if cfg.K <= 0 {
		cfg.K = 10
	}

	if nc, ok := body["num_candidates"]; ok {
		if ncf, ok := nc.(float64); ok {
			cfg.NumCandidates = int(ncf)
		}
	}

	return cfg, nil
}
