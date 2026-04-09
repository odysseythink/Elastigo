package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// PrefixQuery matches documents where the field starts with the given prefix.
type PrefixQuery struct {
	Field  string
	Prefix string
}

func parsePrefixQuery(body map[string]interface{}) (*PrefixQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("prefix query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &PrefixQuery{Field: field, Prefix: v}, nil
		case map[string]interface{}:
			prefix, _ := v["value"].(string)
			return &PrefixQuery{Field: field, Prefix: prefix}, nil
		default:
			return nil, fmt.Errorf("invalid prefix query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("prefix query must have a field")
}

func (q *PrefixQuery) Type() string { return "prefix" }

func (q *PrefixQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewPrefixQuery(q.Prefix).SetField(q.Field), nil
}
