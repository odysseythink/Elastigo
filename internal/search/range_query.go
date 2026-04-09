package search

import (
	"fmt"
	"math"

	"github.com/blugelabs/bluge"
)

// RangeQuery matches documents with field values within a numeric range.
type RangeQuery struct {
	Field string
	Gte   *float64
	Gt    *float64
	Lte   *float64
	Lt    *float64
}

func parseRangeQuery(body map[string]interface{}) (*RangeQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("range query must have exactly one field")
	}
	for field, value := range body {
		params, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("range query field %q must be an object", field)
		}
		q := &RangeQuery{Field: field}
		if v, ok := toFloat64(params["gte"]); ok {
			q.Gte = &v
		}
		if v, ok := toFloat64(params["gt"]); ok {
			q.Gt = &v
		}
		if v, ok := toFloat64(params["lte"]); ok {
			q.Lte = &v
		}
		if v, ok := toFloat64(params["lt"]); ok {
			q.Lt = &v
		}
		return q, nil
	}
	return nil, fmt.Errorf("range query must have a field")
}

func toFloat64(v interface{}) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	}
	return 0, false
}

func (q *RangeQuery) Type() string { return "range" }

func (q *RangeQuery) ToBluge() (bluge.Query, error) {
	min := math.Inf(-1)
	max := math.Inf(1)
	minInclusive := true
	maxInclusive := true

	if q.Gte != nil {
		min = *q.Gte
		minInclusive = true
	}
	if q.Gt != nil {
		min = *q.Gt
		minInclusive = false
	}
	if q.Lte != nil {
		max = *q.Lte
		maxInclusive = true
	}
	if q.Lt != nil {
		max = *q.Lt
		maxInclusive = false
	}

	return bluge.NewNumericRangeInclusiveQuery(min, max, minInclusive, maxInclusive).SetField(q.Field), nil
}
