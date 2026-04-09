package agg

import (
	"fmt"
	"math"
)

// MetricsAgg handles avg, sum, min, max, value_count, cardinality, stats aggregations.
type MetricsAgg struct {
	AggType  string
	Field    string
	sum      float64
	count    int64
	min      float64
	max      float64
	hasValue bool
	seen     map[string]bool
}

func (m *MetricsAgg) Type() string { return m.AggType }

func (m *MetricsAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[m.Field]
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

	if m.AggType == "cardinality" {
		if m.seen == nil {
			m.seen = make(map[string]bool)
		}
		key := fmt.Sprintf("%v", val)
		m.seen[key] = true
		return
	}

	m.sum += val
	m.count++
	if !m.hasValue {
		m.min = val
		m.max = val
		m.hasValue = true
	} else {
		if val < m.min {
			m.min = val
		}
		if val > m.max {
			m.max = val
		}
	}
}

func (m *MetricsAgg) Result() map[string]interface{} {
	switch m.AggType {
	case "avg":
		var avg float64
		if m.count > 0 {
			avg = m.sum / float64(m.count)
		}
		return map[string]interface{}{"value": avg}
	case "sum":
		return map[string]interface{}{"value": m.sum}
	case "min":
		if !m.hasValue {
			return map[string]interface{}{"value": math.NaN()}
		}
		return map[string]interface{}{"value": m.min}
	case "max":
		if !m.hasValue {
			return map[string]interface{}{"value": math.NaN()}
		}
		return map[string]interface{}{"value": m.max}
	case "value_count":
		return map[string]interface{}{"value": m.count}
	case "cardinality":
		return map[string]interface{}{"value": int64(len(m.seen))}
	case "stats":
		var avg float64
		if m.count > 0 {
			avg = m.sum / float64(m.count)
		}
		return map[string]interface{}{
			"count": m.count,
			"min":   m.min,
			"max":   m.max,
			"avg":   avg,
			"sum":   m.sum,
		}
	}
	return map[string]interface{}{}
}
