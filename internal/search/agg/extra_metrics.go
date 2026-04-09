package agg

import (
	"fmt"
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// PercentileRanksAgg — given specific values, computes what percentile rank
// each one falls at (as a percentage of the data that is <= that value).
// ---------------------------------------------------------------------------

type PercentileRanksAgg struct {
	Field  string
	Values []float64
	data   []float64
}

func parsePercentileRanksAgg(params map[string]interface{}) (*PercentileRanksAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("percentile_ranks aggregation requires 'field'")
	}
	var values []float64
	if raw, ok := params["values"].([]interface{}); ok {
		for _, v := range raw {
			if f, ok2 := toFloat64(v); ok2 {
				values = append(values, f)
			}
		}
	}
	return &PercentileRanksAgg{Field: field, Values: values}, nil
}

func (p *PercentileRanksAgg) Type() string { return "percentile_ranks" }

func (p *PercentileRanksAgg) Process(doc map[string]interface{}) {
	if v, ok := toFloat64(doc[p.Field]); ok {
		p.data = append(p.data, v)
	}
}

func (p *PercentileRanksAgg) Result() map[string]interface{} {
	sorted := make([]float64, len(p.data))
	copy(sorted, p.data)
	sort.Float64s(sorted)
	n := float64(len(sorted))

	result := make(map[string]float64, len(p.Values))
	for _, val := range p.Values {
		key := fmt.Sprintf("%.1f", val)
		if n == 0 {
			result[key] = math.NaN()
			continue
		}
		// Count how many values are <= val
		count := 0
		for _, d := range sorted {
			if d <= val {
				count++
			}
		}
		result[key] = float64(count) / n * 100.0
	}
	return map[string]interface{}{"values": result}
}

// ---------------------------------------------------------------------------
// ScriptedMetricAgg — stub (no scripting support, returns nil).
// ---------------------------------------------------------------------------

type ScriptedMetricAgg struct{}

func parseScriptedMetricAgg(_ map[string]interface{}) (*ScriptedMetricAgg, error) {
	return &ScriptedMetricAgg{}, nil
}

func (s *ScriptedMetricAgg) Type() string                       { return "scripted_metric" }
func (s *ScriptedMetricAgg) Process(_ map[string]interface{})   {}
func (s *ScriptedMetricAgg) Result() map[string]interface{} {
	return map[string]interface{}{"value": nil}
}

// ---------------------------------------------------------------------------
// VariableWidthHistogramAgg — auto-computes interval from data range / buckets.
// ---------------------------------------------------------------------------

type VariableWidthHistogramAgg struct {
	Field   string
	Buckets int
	data    []float64
}

func parseVariableWidthHistogramAgg(params map[string]interface{}) (*VariableWidthHistogramAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("variable_width_histogram requires 'field'")
	}
	buckets := 10
	if v, ok := params["buckets"]; ok {
		if f, ok2 := toFloat64(v); ok2 && f > 0 {
			buckets = int(f)
		}
	}
	return &VariableWidthHistogramAgg{Field: field, Buckets: buckets}, nil
}

func (v *VariableWidthHistogramAgg) Type() string { return "variable_width_histogram" }

func (v *VariableWidthHistogramAgg) Process(doc map[string]interface{}) {
	if f, ok := toFloat64(doc[v.Field]); ok {
		v.data = append(v.data, f)
	}
}

func (v *VariableWidthHistogramAgg) Result() map[string]interface{} {
	if len(v.data) == 0 {
		return map[string]interface{}{"buckets": []map[string]interface{}{}}
	}

	sorted := make([]float64, len(v.data))
	copy(sorted, v.data)
	sort.Float64s(sorted)

	minVal := sorted[0]
	maxVal := sorted[len(sorted)-1]

	numBuckets := v.Buckets
	if numBuckets < 1 {
		numBuckets = 1
	}

	interval := (maxVal - minVal) / float64(numBuckets)
	if interval == 0 {
		// All values the same
		return map[string]interface{}{
			"buckets": []map[string]interface{}{
				{
					"min":       minVal,
					"max":       maxVal,
					"key":       minVal,
					"doc_count": int64(len(sorted)),
				},
			},
		}
	}

	type bucket struct {
		min   float64
		max   float64
		key   float64
		count int64
	}
	bs := make([]bucket, numBuckets)
	for i := 0; i < numBuckets; i++ {
		bs[i].min = minVal + float64(i)*interval
		bs[i].max = minVal + float64(i+1)*interval
		bs[i].key = (bs[i].min + bs[i].max) / 2
	}

	for _, val := range sorted {
		idx := int((val - minVal) / interval)
		if idx >= numBuckets {
			idx = numBuckets - 1
		}
		bs[idx].count++
	}

	buckets := make([]map[string]interface{}, 0, numBuckets)
	for _, b := range bs {
		if b.count == 0 {
			continue
		}
		buckets = append(buckets, map[string]interface{}{
			"min":       b.min,
			"max":       b.max,
			"key":       b.key,
			"doc_count": b.count,
		})
	}
	return map[string]interface{}{"buckets": buckets}
}
