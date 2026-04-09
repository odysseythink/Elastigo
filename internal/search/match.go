package search

import (
	"fmt"
	"strings"

	"github.com/blugelabs/bluge"
)

// MatchQuery performs a full-text match on a field.
type MatchQuery struct {
	Field     string
	QueryText string
	Operator  string // "or" (default) or "and"
}

func parseMatchQuery(body map[string]interface{}) (*MatchQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("match query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			// Short form: {"field": "query text"}
			return &MatchQuery{
				Field:     field,
				QueryText: v,
				Operator:  "or",
			}, nil
		case map[string]interface{}:
			// Expanded form: {"field": {"query": "...", "operator": "..."}}
			queryText, _ := v["query"].(string)
			operator, _ := v["operator"].(string)
			if operator == "" {
				operator = "or"
			}
			return &MatchQuery{
				Field:     field,
				QueryText: queryText,
				Operator:  strings.ToLower(operator),
			}, nil
		default:
			return nil, fmt.Errorf("invalid match query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("match query must have a field")
}

func (q *MatchQuery) Type() string { return "match" }

func (q *MatchQuery) ToBluge() (bluge.Query, error) {
	mq := bluge.NewMatchQuery(q.QueryText).SetField(q.Field)
	if strings.ToLower(q.Operator) == "and" {
		mq.SetOperator(bluge.MatchQueryOperatorAnd)
	} else {
		mq.SetOperator(bluge.MatchQueryOperatorOr)
	}
	return mq, nil
}
