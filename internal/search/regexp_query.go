package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// RegexpQuery matches documents where the field value matches the given regular expression.
type RegexpQuery struct {
	Field   string
	Pattern string
}

func parseRegexpQuery(body map[string]interface{}) (*RegexpQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("regexp query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &RegexpQuery{Field: field, Pattern: v}, nil
		case map[string]interface{}:
			pattern, _ := v["value"].(string)
			return &RegexpQuery{Field: field, Pattern: pattern}, nil
		default:
			return nil, fmt.Errorf("invalid regexp query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("regexp query must have a field")
}

func (q *RegexpQuery) Type() string { return "regexp" }

func (q *RegexpQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewRegexpQuery(q.Pattern).SetField(q.Field), nil
}
