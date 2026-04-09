package agg

import (
	"fmt"
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// BucketMetricPipeline handles avg_bucket, sum_bucket, min_bucket, max_bucket,
// stats_bucket, extended_stats_bucket, percentiles_bucket.
// ---------------------------------------------------------------------------

type BucketMetricPipeline struct {
	aggType string
	values  []float64
}

func parseBucketMetricPipeline(aggType string, _ map[string]interface{}) (*BucketMetricPipeline, error) {
	return &BucketMetricPipeline{aggType: aggType}, nil
}

func (b *BucketMetricPipeline) Type() string { return b.aggType }

// Process is a no-op — pipeline aggs don't inspect docs.
func (b *BucketMetricPipeline) Process(_ map[string]interface{}) {}

// SetBucketValues supplies the per-bucket metric values computed by the parent bucket agg.
func (b *BucketMetricPipeline) SetBucketValues(vals []float64) {
	b.values = vals
}

func (b *BucketMetricPipeline) Result() map[string]interface{} {
	vals := b.values
	switch b.aggType {
	case "avg_bucket":
		if len(vals) == 0 {
			return map[string]interface{}{"value": nil}
		}
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		return map[string]interface{}{"value": sum / float64(len(vals))}

	case "sum_bucket":
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		return map[string]interface{}{"value": sum}

	case "min_bucket":
		if len(vals) == 0 {
			return map[string]interface{}{"value": nil}
		}
		m := vals[0]
		for _, v := range vals[1:] {
			if v < m {
				m = v
			}
		}
		return map[string]interface{}{"value": m}

	case "max_bucket":
		if len(vals) == 0 {
			return map[string]interface{}{"value": nil}
		}
		m := vals[0]
		for _, v := range vals[1:] {
			if v > m {
				m = v
			}
		}
		return map[string]interface{}{"value": m}

	case "stats_bucket":
		n := int64(len(vals))
		if n == 0 {
			return map[string]interface{}{
				"count": int64(0), "min": math.NaN(), "max": math.NaN(),
				"avg": 0.0, "sum": 0.0,
			}
		}
		sum, mn, mx := 0.0, vals[0], vals[0]
		for _, v := range vals {
			sum += v
			if v < mn {
				mn = v
			}
			if v > mx {
				mx = v
			}
		}
		return map[string]interface{}{
			"count": n, "min": mn, "max": mx,
			"avg": sum / float64(n), "sum": sum,
		}

	case "extended_stats_bucket":
		n := int64(len(vals))
		if n == 0 {
			return map[string]interface{}{
				"count": int64(0), "min": math.NaN(), "max": math.NaN(),
				"avg": 0.0, "sum": 0.0, "sum_of_squares": 0.0,
				"variance": 0.0, "std_deviation": 0.0,
			}
		}
		sum, sumSq, mn, mx := 0.0, 0.0, vals[0], vals[0]
		for _, v := range vals {
			sum += v
			sumSq += v * v
			if v < mn {
				mn = v
			}
			if v > mx {
				mx = v
			}
		}
		avg := sum / float64(n)
		variance := sumSq/float64(n) - avg*avg
		if variance < 0 {
			variance = 0
		}
		stdDev := math.Sqrt(variance)
		return map[string]interface{}{
			"count": n, "min": mn, "max": mx,
			"avg": avg, "sum": sum, "sum_of_squares": sumSq,
			"variance": variance, "std_deviation": stdDev,
			"std_deviation_bounds": map[string]interface{}{
				"upper": avg + 2*stdDev,
				"lower": avg - 2*stdDev,
			},
		}

	case "percentiles_bucket":
		percents := []float64{1, 5, 25, 50, 75, 95, 99}
		sorted := make([]float64, len(vals))
		copy(sorted, vals)
		sort.Float64s(sorted)
		n := len(sorted)
		result := make(map[string]float64, len(percents))
		for _, pct := range percents {
			key := fmt.Sprintf("%.1f", pct)
			if n == 0 {
				result[key] = math.NaN()
				continue
			}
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
	return map[string]interface{}{}
}

// ---------------------------------------------------------------------------
// CumulativeSumPipeline — running cumulative sum over a slice of values.
// ---------------------------------------------------------------------------

type CumulativeSumPipeline struct {
	values []float64
}

func parseCumulativeSumPipeline(_ map[string]interface{}) (*CumulativeSumPipeline, error) {
	return &CumulativeSumPipeline{}, nil
}

func (c *CumulativeSumPipeline) Type() string                       { return "cumulative_sum" }
func (c *CumulativeSumPipeline) Process(_ map[string]interface{})   {}
func (c *CumulativeSumPipeline) SetBucketValues(vals []float64)     { c.values = vals }

func (c *CumulativeSumPipeline) Result() map[string]interface{} {
	out := make([]float64, len(c.values))
	var running float64
	for i, v := range c.values {
		running += v
		out[i] = running
	}
	return map[string]interface{}{"values": out}
}

// ---------------------------------------------------------------------------
// SerialDiffPipeline — element[i] - element[i-lag], nil for first <lag> slots.
// ---------------------------------------------------------------------------

type SerialDiffPipeline struct {
	lag    int
	values []float64
}

func parseSerialDiffPipeline(params map[string]interface{}) (*SerialDiffPipeline, error) {
	lag := 1
	if v, ok := params["lag"]; ok {
		if f, ok2 := toFloat64(v); ok2 {
			lag = int(f)
		}
	}
	if lag < 1 {
		lag = 1
	}
	return &SerialDiffPipeline{lag: lag}, nil
}

func (s *SerialDiffPipeline) Type() string                       { return "serial_diff" }
func (s *SerialDiffPipeline) Process(_ map[string]interface{})   {}
func (s *SerialDiffPipeline) SetBucketValues(vals []float64)     { s.values = vals }

func (s *SerialDiffPipeline) Result() map[string]interface{} {
	out := make([]interface{}, len(s.values))
	for i, v := range s.values {
		if i < s.lag {
			out[i] = nil
		} else {
			out[i] = v - s.values[i-s.lag]
		}
	}
	return map[string]interface{}{"values": out}
}

// ---------------------------------------------------------------------------
// BucketScriptPipeline — scripting stub, always returns 0.
// ---------------------------------------------------------------------------

type BucketScriptPipeline struct{}

func parseBucketScriptPipeline(_ map[string]interface{}) (*BucketScriptPipeline, error) {
	return &BucketScriptPipeline{}, nil
}

func (b *BucketScriptPipeline) Type() string                       { return "bucket_script" }
func (b *BucketScriptPipeline) Process(_ map[string]interface{})   {}
func (b *BucketScriptPipeline) SetBucketValues(_ []float64)        {}
func (b *BucketScriptPipeline) Result() map[string]interface{} {
	return map[string]interface{}{"value": float64(0)}
}
