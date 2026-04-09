package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// TermsQuery matches documents where the field contains any of the given values.
type TermsQuery struct {
	Field  string
	Values []string
}

func parseTermsQuery(body map[string]interface{}) (*TermsQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("terms query must have exactly one field")
	}
	for field, value := range body {
		rawValues, ok := value.([]interface{})
		if !ok {
			return nil, fmt.Errorf("terms query field %q must have an array of values", field)
		}
		values := make([]string, 0, len(rawValues))
		for _, v := range rawValues {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("terms query values must be strings")
			}
			values = append(values, s)
		}
		return &TermsQuery{Field: field, Values: values}, nil
	}
	return nil, fmt.Errorf("terms query must have a field")
}

func (q *TermsQuery) Type() string { return "terms" }

func (q *TermsQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, v := range q.Values {
		bq.AddShould(bluge.NewTermQuery(v).SetField(q.Field))
	}
	bq.SetMinShould(1)
	return bq, nil
}
