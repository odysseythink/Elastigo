package agg

import (
	"fmt"
	"math"
	"sort"
)

// ExtendedStatsAgg handles the extended_stats aggregation.
type ExtendedStatsAgg struct {
	Field        string
	sum          float64
	sumOfSquares float64
	count        int64
	min          float64
	max          float64
	hasValue     bool
}

func parseExtendedStatsAgg(params map[string]interface{}) (*ExtendedStatsAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("extended_stats aggregation requires 'field'")
	}
	return &ExtendedStatsAgg{Field: field}, nil
}

func (e *ExtendedStatsAgg) Type() string { return "extended_stats" }

func (e *ExtendedStatsAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[e.Field]
	if !ok {
		return
	}
	val, ok := toFloat64(raw)
	if !ok {
		return
	}
	e.sum += val
	e.sumOfSquares += val * val
	e.count++
	if !e.hasValue {
		e.min = val
		e.max = val
		e.hasValue = true
	} else {
		if val < e.min {
			e.min = val
		}
		if val > e.max {
			e.max = val
		}
	}
}

func (e *ExtendedStatsAgg) Result() map[string]interface{} {
	var avg, variance, stdDev float64
	if e.count > 0 {
		avg = e.sum / float64(e.count)
		variance = e.sumOfSquares/float64(e.count) - avg*avg
		if variance < 0 {
			variance = 0
		}
		stdDev = math.Sqrt(variance)
	}

	minVal := e.min
	maxVal := e.max
	if !e.hasValue {
		minVal = math.NaN()
		maxVal = math.NaN()
	}

	return map[string]interface{}{
		"count":          e.count,
		"min":            minVal,
		"max":            maxVal,
		"avg":            avg,
		"sum":            e.sum,
		"sum_of_squares": e.sumOfSquares,
		"variance":       variance,
		"std_deviation":  stdDev,
		"std_deviation_bounds": map[string]interface{}{
			"upper": avg + 2*stdDev,
			"lower": avg - 2*stdDev,
		},
	}
}

// PercentilesAgg handles the percentiles aggregation.
type PercentilesAgg struct {
	Field    string
	Percents []float64
	values   []float64
}

func parsePercentilesAgg(params map[string]interface{}) (*PercentilesAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("percentiles aggregation requires 'field'")
	}
	percents := []float64{1, 5, 25, 50, 75, 95, 99}
	if raw, ok := params["percents"].([]interface{}); ok {
		percents = make([]float64, 0, len(raw))
		for _, p := range raw {
			if f, ok := toFloat64(p); ok {
				percents = append(percents, f)
			}
		}
	}
	return &PercentilesAgg{Field: field, Percents: percents}, nil
}

func (p *PercentilesAgg) Type() string { return "percentiles" }

func (p *PercentilesAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[p.Field]
	if !ok {
		return
	}
	val, ok := toFloat64(raw)
	if !ok {
		return
	}
	p.values = append(p.values, val)
}

func (p *PercentilesAgg) Result() map[string]interface{} {
	sorted := make([]float64, len(p.values))
	copy(sorted, p.values)
	sort.Float64s(sorted)

	n := len(sorted)
	result := make(map[string]float64, len(p.Percents))
	for _, pct := range p.Percents {
		key := fmt.Sprintf("%.1f", pct)
		if n == 0 {
			result[key] = math.NaN()
			continue
		}
		// Linear interpolation
		rank := pct / 100.0 * float64(n-1)
		lo := int(math.Floor(rank))
		hi := int(math.Ceil(rank))
		frac := rank - float64(lo)
		if lo == hi {
			result[key] = sorted[lo]
		} else {
			result[key] = sorted[lo]*(1-frac) + sorted[hi]*frac
		}
	}
	return map[string]interface{}{"values": result}
}
