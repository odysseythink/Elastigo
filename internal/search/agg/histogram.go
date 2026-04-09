package agg

import (
	"fmt"
	"math"
	"sort"
)

// HistogramAgg handles the histogram bucket aggregation.
type HistogramAgg struct {
	Field    string
	Interval float64
	buckets  map[float64]int64
}

func parseHistogramAgg(params map[string]interface{}) (*HistogramAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("histogram aggregation requires 'field'")
	}
	var interval float64
	switch v := params["interval"].(type) {
	case float64:
		interval = v
	case int:
		interval = float64(v)
	case int64:
		interval = float64(v)
	default:
		return nil, fmt.Errorf("histogram aggregation requires 'interval'")
	}
	if interval <= 0 {
		return nil, fmt.Errorf("histogram interval must be positive")
	}
	return &HistogramAgg{Field: field, Interval: interval, buckets: make(map[float64]int64)}, nil
}

func (h *HistogramAgg) Type() string { return "histogram" }

func (h *HistogramAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[h.Field]
	if !ok {
		return
	}
	var val float64
	switch v := raw.(type) {
	case float64:
		val = v
	case float32:
		val = float64(v)
	case int:
		val = float64(v)
	case int64:
		val = float64(v)
	case int32:
		val = float64(v)
	default:
		return
	}
	bucket := math.Floor(val/h.Interval) * h.Interval
	h.buckets[bucket]++
}

func (h *HistogramAgg) Result() map[string]interface{} {
	keys := make([]float64, 0, len(h.buckets))
	for k := range h.buckets {
		keys = append(keys, k)
	}
	sort.Float64s(keys)

	buckets := make([]map[string]interface{}, len(keys))
	for i, k := range keys {
		buckets[i] = map[string]interface{}{
			"key":       k,
			"doc_count": h.buckets[k],
		}
	}
	return map[string]interface{}{"buckets": buckets}
}
