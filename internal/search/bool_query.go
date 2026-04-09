package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// BoolQuery combines multiple queries using boolean logic.
type BoolQuery struct {
	Must                 []Query
	Should               []Query
	MustNot              []Query
	Filter               []Query
	MinimumShouldMatch   int
	Boost                float64
}

func parseBoolQuery(body map[string]interface{}) (*BoolQuery, error) {
	q := &BoolQuery{}
	var err error

	if v, ok := body["must"]; ok {
		q.Must, err = parseClauses(v)
		if err != nil {
			return nil, fmt.Errorf("bool.must: %w", err)
		}
	}
	if v, ok := body["should"]; ok {
		q.Should, err = parseClauses(v)
		if err != nil {
			return nil, fmt.Errorf("bool.should: %w", err)
		}
	}
	if v, ok := body["must_not"]; ok {
		q.MustNot, err = parseClauses(v)
		if err != nil {
			return nil, fmt.Errorf("bool.must_not: %w", err)
		}
	}
	if v, ok := body["filter"]; ok {
		q.Filter, err = parseClauses(v)
		if err != nil {
			return nil, fmt.Errorf("bool.filter: %w", err)
		}
	}

	if v, ok := body["minimum_should_match"].(float64); ok {
		q.MinimumShouldMatch = int(v)
	}

	if v, ok := body["boost"].(float64); ok {
		q.Boost = v
	}

	return q, nil
}

// parseClauses handles both array of query objects and a single query object.
func parseClauses(v interface{}) ([]Query, error) {
	switch val := v.(type) {
	case []interface{}:
		queries := make([]Query, 0, len(val))
		for i, item := range val {
			m, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("clause %d must be an object", i)
			}
			q, err := ParseQuery(m)
			if err != nil {
				return nil, fmt.Errorf("clause %d: %w", i, err)
			}
			queries = append(queries, q)
		}
		return queries, nil
	case map[string]interface{}:
		q, err := ParseQuery(val)
		if err != nil {
			return nil, err
		}
		return []Query{q}, nil
	default:
		return nil, fmt.Errorf("clauses must be an array or object, got %T", v)
	}
}

func (q *BoolQuery) Type() string { return "bool" }

func (q *BoolQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()

	for _, clause := range q.Must {
		bq2, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddMust(bq2)
	}
	for _, clause := range q.Should {
		bq2, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddShould(bq2)
	}
	for _, clause := range q.MustNot {
		bq2, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddMustNot(bq2)
	}
	for _, clause := range q.Filter {
		bq2, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddMust(bq2)
	}

	if q.MinimumShouldMatch > 0 {
		bq.SetMinShould(q.MinimumShouldMatch)
	}

	if q.Boost > 0 {
		bq.SetBoost(q.Boost)
	}

	return bq, nil
}
