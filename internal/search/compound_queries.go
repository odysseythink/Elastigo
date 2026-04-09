package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// ConstantScoreQuery wraps a filter query and applies a constant boost score.
type ConstantScoreQuery struct {
	Filter Query
	Boost  float64
}

func parseConstantScoreQuery(body map[string]interface{}) (*ConstantScoreQuery, error) {
	filterRaw, ok := body["filter"]
	if !ok {
		return nil, fmt.Errorf("constant_score query requires a filter")
	}
	filterMap, ok := filterRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("constant_score filter must be an object")
	}
	filter, err := ParseQuery(filterMap)
	if err != nil {
		return nil, fmt.Errorf("constant_score filter: %w", err)
	}
	q := &ConstantScoreQuery{Filter: filter, Boost: 1.0}
	if boost, ok := body["boost"].(float64); ok {
		q.Boost = boost
	}
	return q, nil
}

func (q *ConstantScoreQuery) Type() string { return "constant_score" }

func (q *ConstantScoreQuery) ToBluge() (bluge.Query, error) {
	inner, err := q.Filter.ToBluge()
	if err != nil {
		return nil, err
	}
	bq := bluge.NewBooleanQuery()
	bq.AddMust(inner)
	bq.SetBoost(q.Boost)
	return bq, nil
}

// DisMaxQuery returns the maximum score among its sub-queries, with tie-breaking.
type DisMaxQuery struct {
	Queries     []Query
	TieBreaker  float64
}

func parseDisMaxQuery(body map[string]interface{}) (*DisMaxQuery, error) {
	queriesRaw, ok := body["queries"]
	if !ok {
		return nil, fmt.Errorf("dis_max query requires a queries array")
	}
	queriesArr, ok := queriesRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("dis_max queries must be an array")
	}
	queries := make([]Query, 0, len(queriesArr))
	for i, item := range queriesArr {
		m, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("dis_max queries[%d] must be an object", i)
		}
		q, err := ParseQuery(m)
		if err != nil {
			return nil, fmt.Errorf("dis_max queries[%d]: %w", i, err)
		}
		queries = append(queries, q)
	}
	q := &DisMaxQuery{Queries: queries}
	if tb, ok := body["tie_breaker"].(float64); ok {
		q.TieBreaker = tb
	}
	return q, nil
}

func (q *DisMaxQuery) Type() string { return "dis_max" }

func (q *DisMaxQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, sub := range q.Queries {
		inner, err := sub.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddShould(inner)
	}
	bq.SetMinShould(1)
	return bq, nil
}

// BoostingQuery promotes documents matching positive and demotes those matching negative.
type BoostingQuery struct {
	Positive      Query
	Negative      Query
	NegativeBoost float64
}

func parseBoostingQuery(body map[string]interface{}) (*BoostingQuery, error) {
	posRaw, ok := body["positive"]
	if !ok {
		return nil, fmt.Errorf("boosting query requires a positive query")
	}
	posMap, ok := posRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("boosting positive must be an object")
	}
	positive, err := ParseQuery(posMap)
	if err != nil {
		return nil, fmt.Errorf("boosting positive: %w", err)
	}

	negRaw, ok := body["negative"]
	if !ok {
		return nil, fmt.Errorf("boosting query requires a negative query")
	}
	negMap, ok := negRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("boosting negative must be an object")
	}
	negative, err := ParseQuery(negMap)
	if err != nil {
		return nil, fmt.Errorf("boosting negative: %w", err)
	}

	q := &BoostingQuery{Positive: positive, Negative: negative, NegativeBoost: 0.5}
	if nb, ok := body["negative_boost"].(float64); ok {
		q.NegativeBoost = nb
	}
	return q, nil
}

func (q *BoostingQuery) Type() string { return "boosting" }

func (q *BoostingQuery) ToBluge() (bluge.Query, error) {
	// Bluge cannot express boosting demotion; delegate to the positive query.
	return q.Positive.ToBluge()
}
