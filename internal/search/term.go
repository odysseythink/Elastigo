package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// TermQuery matches documents containing an exact term in a field.
type TermQuery struct {
	Field string
	Value string
}

func parseTermQuery(body map[string]interface{}) (*TermQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("term query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			// Short form: {"field": "value"}
			return &TermQuery{Field: field, Value: v}, nil
		case map[string]interface{}:
			// Expanded form: {"field": {"value": "x"}}
			val, _ := v["value"].(string)
			return &TermQuery{Field: field, Value: val}, nil
		default:
			return nil, fmt.Errorf("invalid term query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("term query must have a field")
}

func (q *TermQuery) Type() string { return "term" }

func (q *TermQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewTermQuery(q.Value).SetField(q.Field), nil
}
