package agg

import "fmt"

type rangeBucket struct {
	From  *float64
	To    *float64
	Key   string
	count int64
}

// RangeAgg handles the range bucket aggregation.
type RangeAgg struct {
	Field   string
	buckets []rangeBucket
}

func parseRangeAgg(params map[string]interface{}) (*RangeAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("range aggregation requires 'field'")
	}
	rawRanges, ok := params["ranges"].([]interface{})
	if !ok || len(rawRanges) == 0 {
		return nil, fmt.Errorf("range aggregation requires 'ranges'")
	}

	buckets := make([]rangeBucket, 0, len(rawRanges))
	for _, r := range rawRanges {
		rm, ok := r.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("each range entry must be an object")
		}
		var b rangeBucket
		if fromVal, ok := rm["from"]; ok {
			if f, ok := toFloat64(fromVal); ok {
				b.From = &f
			}
		}
		if toVal, ok := rm["to"]; ok {
			if f, ok := toFloat64(toVal); ok {
				b.To = &f
			}
		}
		if keyVal, ok := rm["key"].(string); ok {
			b.Key = keyVal
		} else {
			// Auto-generate key like ES does
			b.Key = buildRangeKey(b.From, b.To)
		}
		buckets = append(buckets, b)
	}
	return &RangeAgg{Field: field, buckets: buckets}, nil
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case int32:
		return float64(val), true
	}
	return 0, false
}

func buildRangeKey(from, to *float64) string {
	if from == nil && to != nil {
		return fmt.Sprintf("*-%g", *to)
	}
	if from != nil && to == nil {
		return fmt.Sprintf("%g-*", *from)
	}
	if from != nil && to != nil {
		return fmt.Sprintf("%g-%g", *from, *to)
	}
	return "*-*"
}

func (r *RangeAgg) Type() string { return "range" }

func (r *RangeAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[r.Field]
	if !ok {
		return
	}
	val, ok := toFloat64(raw)
	if !ok {
		return
	}
	for i := range r.buckets {
		b := &r.buckets[i]
		if b.From != nil && val < *b.From {
			continue
		}
		if b.To != nil && val >= *b.To {
			continue
		}
		b.count++
	}
}

func (r *RangeAgg) Result() map[string]interface{} {
	buckets := make([]map[string]interface{}, len(r.buckets))
	for i, b := range r.buckets {
		m := map[string]interface{}{
			"key":       b.Key,
			"doc_count": b.count,
		}
		if b.From != nil {
			m["from"] = *b.From
		}
		if b.To != nil {
			m["to"] = *b.To
		}
		buckets[i] = m
	}
	return map[string]interface{}{"buckets": buckets}
}
