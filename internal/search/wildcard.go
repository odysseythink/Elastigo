package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// WildcardQuery matches documents where the field matches the given wildcard pattern.
type WildcardQuery struct {
	Field   string
	Pattern string
}

func parseWildcardQuery(body map[string]interface{}) (*WildcardQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("wildcard query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &WildcardQuery{Field: field, Pattern: v}, nil
		case map[string]interface{}:
			pattern, _ := v["value"].(string)
			return &WildcardQuery{Field: field, Pattern: pattern}, nil
		default:
			return nil, fmt.Errorf("invalid wildcard query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("wildcard query must have a field")
}

func (q *WildcardQuery) Type() string { return "wildcard" }

func (q *WildcardQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewWildcardQuery(q.Pattern).SetField(q.Field), nil
}
