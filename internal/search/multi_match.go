package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// MultiMatchQuery performs a match query across multiple fields.
type MultiMatchQuery struct {
	QueryText string
	Fields    []string
	MatchType string
	Operator  string
}

func parseMultiMatchQuery(body map[string]interface{}) (*MultiMatchQuery, error) {
	q := &MultiMatchQuery{
		MatchType: "best_fields",
		Operator:  "or",
	}

	if qt, ok := body["query"].(string); ok {
		q.QueryText = qt
	}

	if fields, ok := body["fields"].([]interface{}); ok {
		for _, f := range fields {
			if fs, ok := f.(string); ok {
				q.Fields = append(q.Fields, fs)
			}
		}
	}

	if mt, ok := body["type"].(string); ok && mt != "" {
		q.MatchType = mt
	}

	if op, ok := body["operator"].(string); ok && op != "" {
		q.Operator = op
	}

	if len(q.Fields) == 0 {
		return nil, fmt.Errorf("multi_match query must specify at least one field")
	}

	return q, nil
}

func (q *MultiMatchQuery) Type() string { return "multi_match" }

func (q *MultiMatchQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, field := range q.Fields {
		mq := bluge.NewMatchQuery(q.QueryText).SetField(field)
		if q.Operator == "and" {
			mq.SetOperator(bluge.MatchQueryOperatorAnd)
		} else {
			mq.SetOperator(bluge.MatchQueryOperatorOr)
		}
		bq.AddShould(mq)
	}
	bq.SetMinShould(1)
	return bq, nil
}
