package agg

import (
	"fmt"
	"sort"
)

// ---------------------------------------------------------------------------
// SignificantTermsAgg — like TermsAgg but returns score and bg_count fields.
// ---------------------------------------------------------------------------

type sigTermBucket struct {
	key      string
	count    int64
	bgCount  int64
	score    float64
}

type SignificantTermsAgg struct {
	Field      string
	Size       int
	buckets    map[string]int64
	totalDocs  int64
}

func parseSignificantTermsAgg(params map[string]interface{}) (*SignificantTermsAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("significant_terms aggregation requires 'field'")
	}
	size := 10
	if sv, ok := params["size"]; ok {
		if f, ok2 := toFloat64(sv); ok2 {
			size = int(f)
		}
	}
	return &SignificantTermsAgg{
		Field:   field,
		Size:    size,
		buckets: make(map[string]int64),
	}, nil
}

func (s *SignificantTermsAgg) Type() string { return "significant_terms" }

func (s *SignificantTermsAgg) Process(doc map[string]interface{}) {
	s.totalDocs++
	raw, ok := doc[s.Field]
	if !ok {
		return
	}
	key := fmt.Sprintf("%v", raw)
	s.buckets[key]++
}

func (s *SignificantTermsAgg) Result() map[string]interface{} {
	type kv struct {
		key   string
		count int64
	}
	pairs := make([]kv, 0, len(s.buckets))
	for k, v := range s.buckets {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].key < pairs[j].key
	})

	size := s.Size
	if size <= 0 {
		size = 10
	}
	if len(pairs) < size {
		size = len(pairs)
	}

	totalDocs := s.totalDocs
	if totalDocs == 0 {
		totalDocs = 1
	}

	buckets := make([]map[string]interface{}, size)
	for i := 0; i < size; i++ {
		p := pairs[i]
		// Simple significance score: observed/expected ratio (JLH-like)
		expected := float64(p.count) / float64(totalDocs)
		score := float64(p.count) * (float64(p.count)/float64(totalDocs) - expected + 0.01)
		buckets[i] = map[string]interface{}{
			"key":       p.key,
			"doc_count": p.count,
			"score":     score,
			"bg_count":  totalDocs,
		}
	}

	return map[string]interface{}{
		"doc_count": totalDocs,
		"buckets":   buckets,
	}
}

// ---------------------------------------------------------------------------
// RareTermsAgg — returns terms with doc count <= max_doc_count.
// ---------------------------------------------------------------------------

type RareTermsAgg struct {
	Field       string
	MaxDocCount int64
	buckets     map[string]int64
}

func parseRareTermsAgg(params map[string]interface{}) (*RareTermsAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("rare_terms aggregation requires 'field'")
	}
	maxDocCount := int64(1)
	if v, ok := params["max_doc_count"]; ok {
		if f, ok2 := toFloat64(v); ok2 {
			maxDocCount = int64(f)
		}
	}
	return &RareTermsAgg{
		Field:       field,
		MaxDocCount: maxDocCount,
		buckets:     make(map[string]int64),
	}, nil
}

func (r *RareTermsAgg) Type() string { return "rare_terms" }

func (r *RareTermsAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[r.Field]
	if !ok {
		return
	}
	key := fmt.Sprintf("%v", raw)
	r.buckets[key]++
}

func (r *RareTermsAgg) Result() map[string]interface{} {
	type kv struct {
		key   string
		count int64
	}
	pairs := make([]kv, 0)
	for k, v := range r.buckets {
		if v <= r.MaxDocCount {
			pairs = append(pairs, kv{k, v})
		}
	}
	// Sort by count asc, then key asc
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count < pairs[j].count
		}
		return pairs[i].key < pairs[j].key
	})

	buckets := make([]map[string]interface{}, len(pairs))
	for i, p := range pairs {
		buckets[i] = map[string]interface{}{
			"key":       p.key,
			"doc_count": p.count,
		}
	}
	return map[string]interface{}{"buckets": buckets}
}
