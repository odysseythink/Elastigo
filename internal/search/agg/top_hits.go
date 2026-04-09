package agg

import "fmt"

// TopHitsAgg keeps the first Size documents processed.
type TopHitsAgg struct {
	Size int
	docs []map[string]interface{}
}

func parseTopHitsAgg(params map[string]interface{}) (*TopHitsAgg, error) {
	size := 3
	if sv, ok := params["size"]; ok {
		if f, ok := toFloat64(sv); ok {
			size = int(f)
		}
	}
	if size <= 0 {
		return nil, fmt.Errorf("top_hits size must be positive")
	}
	return &TopHitsAgg{Size: size}, nil
}

func (t *TopHitsAgg) Type() string { return "top_hits" }

func (t *TopHitsAgg) Process(doc map[string]interface{}) {
	if len(t.docs) >= t.Size {
		return
	}
	// Copy the source map
	cp := make(map[string]interface{}, len(doc))
	for k, v := range doc {
		cp[k] = v
	}
	t.docs = append(t.docs, cp)
}

func (t *TopHitsAgg) Result() map[string]interface{} {
	hitList := make([]map[string]interface{}, len(t.docs))
	for i, d := range t.docs {
		hitList[i] = map[string]interface{}{"_source": d}
	}
	return map[string]interface{}{
		"hits": map[string]interface{}{
			"total": map[string]interface{}{
				"value":    int64(len(t.docs)),
				"relation": "eq",
			},
			"hits": hitList,
		},
	}
}
