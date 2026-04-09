package agg

import (
	"fmt"
	"sort"
)

// TermsAgg handles the terms bucket aggregation.
type TermsAgg struct {
	Field   string
	Size    int
	buckets map[string]int64
}

func parseTermsAgg(params map[string]interface{}) (*TermsAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("terms aggregation requires 'field'")
	}
	size := 10
	if sv, ok := params["size"]; ok {
		switch v := sv.(type) {
		case float64:
			size = int(v)
		case int:
			size = v
		case int64:
			size = int(v)
		}
	}
	return &TermsAgg{Field: field, Size: size, buckets: make(map[string]int64)}, nil
}

func (t *TermsAgg) Type() string { return "terms" }

func (t *TermsAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[t.Field]
	if !ok {
		return
	}
	key := fmt.Sprintf("%v", raw)
	t.buckets[key]++
}

func (t *TermsAgg) Result() map[string]interface{} {
	type kv struct {
		key   string
		count int64
	}
	pairs := make([]kv, 0, len(t.buckets))
	for k, v := range t.buckets {
		pairs = append(pairs, kv{k, v})
	}
	// Sort by count desc, then key asc for stable ordering
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].key < pairs[j].key
	})

	size := t.Size
	if size <= 0 {
		size = 10
	}
	if len(pairs) < size {
		size = len(pairs)
	}

	buckets := make([]map[string]interface{}, size)
	for i := 0; i < size; i++ {
		buckets[i] = map[string]interface{}{
			"key":       pairs[i].key,
			"doc_count": pairs[i].count,
		}
	}

	return map[string]interface{}{
		"doc_count_error_upper_bound": 0,
		"sum_other_doc_count":         0,
		"buckets":                     buckets,
	}
}
