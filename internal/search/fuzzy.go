package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// FuzzyQuery matches documents where the field approximately matches the given value.
type FuzzyQuery struct {
	Field     string
	Value     string
	Fuzziness int
}

func parseFuzzyQuery(body map[string]interface{}) (*FuzzyQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("fuzzy query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &FuzzyQuery{Field: field, Value: v, Fuzziness: 1}, nil
		case map[string]interface{}:
			val, _ := v["value"].(string)
			fuzziness := 1
			if f, ok := v["fuzziness"].(float64); ok {
				fuzziness = int(f)
			}
			return &FuzzyQuery{Field: field, Value: val, Fuzziness: fuzziness}, nil
		default:
			return nil, fmt.Errorf("invalid fuzzy query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("fuzzy query must have a field")
}

func (q *FuzzyQuery) Type() string { return "fuzzy" }

func (q *FuzzyQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewFuzzyQuery(q.Value).SetField(q.Field).SetFuzziness(q.Fuzziness), nil
}
