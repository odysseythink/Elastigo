package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// FunctionScoreQuery wraps a query and applies a boost modifier.
type FunctionScoreQuery struct {
	Query     Query
	Boost     float64
	BoostMode string
}

func parseFunctionScoreQuery(body map[string]interface{}) (*FunctionScoreQuery, error) {
	q := &FunctionScoreQuery{Boost: 1.0}

	if queryRaw, ok := body["query"]; ok {
		queryMap, ok := queryRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("function_score query must be an object")
		}
		inner, err := ParseQuery(queryMap)
		if err != nil {
			return nil, fmt.Errorf("function_score query: %w", err)
		}
		q.Query = inner
	} else {
		// Default to match_all when no inner query is specified.
		q.Query = &MatchAllQuery{}
	}

	if boost, ok := body["boost"].(float64); ok {
		q.Boost = boost
	}
	if boostMode, ok := body["boost_mode"].(string); ok {
		q.BoostMode = boostMode
	}
	return q, nil
}

func (q *FunctionScoreQuery) Type() string { return "function_score" }

func (q *FunctionScoreQuery) ToBluge() (bluge.Query, error) {
	inner, err := q.Query.ToBluge()
	if err != nil {
		return nil, err
	}
	if q.Boost != 1.0 && q.Boost != 0.0 {
		bq := bluge.NewBooleanQuery()
		bq.AddMust(inner)
		bq.SetBoost(q.Boost)
		return bq, nil
	}
	return inner, nil
}
