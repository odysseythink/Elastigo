package agg

import (
	"fmt"
	"math"
	"sort"
)


// SamplerAgg limits the number of documents considered (shardSize).
type SamplerAgg struct {
	ShardSize int
	count     int64
}

func parseSamplerAgg(params map[string]interface{}) (*SamplerAgg, error) {
	shardSize := 100
	if v, ok := params["shard_size"].(float64); ok {
		shardSize = int(v)
	}
	return &SamplerAgg{ShardSize: shardSize}, nil
}

func (s *SamplerAgg) Type() string { return "sampler" }

func (s *SamplerAgg) Process(doc map[string]interface{}) {
	if int(s.count) < s.ShardSize {
		s.count++
	}
}

func (s *SamplerAgg) Result() map[string]interface{} {
	return map[string]interface{}{
		"doc_count": s.count,
	}
}

// WeightedAvgAgg computes value*weight / sum(weight).
type WeightedAvgAgg struct {
	ValueField  string
	WeightField string
	sumValue    float64
	sumWeight   float64
}

func parseWeightedAvgAgg(params map[string]interface{}) (*WeightedAvgAgg, error) {
	valueMap, ok := params["value"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("weighted_avg requires 'value' object")
	}
	weightMap, ok := params["weight"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("weighted_avg requires 'weight' object")
	}
	valueField, _ := valueMap["field"].(string)
	weightField, _ := weightMap["field"].(string)
	if valueField == "" || weightField == "" {
		return nil, fmt.Errorf("weighted_avg requires 'value.field' and 'weight.field'")
	}
	return &WeightedAvgAgg{ValueField: valueField, WeightField: weightField}, nil
}

func (w *WeightedAvgAgg) Type() string { return "weighted_avg" }

func (w *WeightedAvgAgg) Process(doc map[string]interface{}) {
	val, ok1 := toFloat64(doc[w.ValueField])
	weight, ok2 := toFloat64(doc[w.WeightField])
	if !ok1 {
		return
	}
	if !ok2 || weight == 0 {
		weight = 1
	}
	w.sumValue += val * weight
	w.sumWeight += weight
}

func (w *WeightedAvgAgg) Result() map[string]interface{} {
	if w.sumWeight == 0 {
		return map[string]interface{}{"value": nil}
	}
	return map[string]interface{}{"value": w.sumValue / w.sumWeight}
}

// MedianAbsoluteDeviationAgg computes median absolute deviation of a field.
type MedianAbsoluteDeviationAgg struct {
	Field  string
	values []float64
}

func parseMedianAbsoluteDeviationAgg(params map[string]interface{}) (*MedianAbsoluteDeviationAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("median_absolute_deviation requires 'field'")
	}
	return &MedianAbsoluteDeviationAgg{Field: field}, nil
}

func (m *MedianAbsoluteDeviationAgg) Type() string { return "median_absolute_deviation" }

func (m *MedianAbsoluteDeviationAgg) Process(doc map[string]interface{}) {
	if v, ok := toFloat64(doc[m.Field]); ok {
		m.values = append(m.values, v)
	}
}

func (m *MedianAbsoluteDeviationAgg) Result() map[string]interface{} {
	if len(m.values) == 0 {
		return map[string]interface{}{"value": nil}
	}
	sorted := make([]float64, len(m.values))
	copy(sorted, m.values)
	sort.Float64s(sorted)

	med := median(sorted)

	// Compute absolute deviations from median
	devs := make([]float64, len(sorted))
	for i, v := range sorted {
		devs[i] = math.Abs(v - med)
	}
	sort.Float64s(devs)
	mad := median(devs)

	return map[string]interface{}{"value": mad}
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2.0
	}
	return sorted[n/2]
}

