package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// TermsSetQuery matches documents where the field contains at least
// MinimumShouldMatch of the given Terms.
type TermsSetQuery struct {
	Field              string
	Terms              []string
	MinimumShouldMatch int
}

func parseTermsSetQuery(body map[string]interface{}) (*TermsSetQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("terms_set query must have exactly one field")
	}
	for field, value := range body {
		params, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("terms_set field %q must be an object", field)
		}

		rawTerms, ok := params["terms"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("terms_set requires 'terms' array")
		}
		terms := make([]string, 0, len(rawTerms))
		for _, t := range rawTerms {
			s, ok := t.(string)
			if !ok {
				return nil, fmt.Errorf("terms_set terms must be strings")
			}
			terms = append(terms, s)
		}

		msm := 1
		if v, ok := params["minimum_should_match_field"].(string); ok && v != "" {
			msm = 1 // default, field-based MSM not supported
		}
		if v, ok := params["minimum_should_match"].(float64); ok {
			msm = int(v)
		}

		return &TermsSetQuery{
			Field:              field,
			Terms:              terms,
			MinimumShouldMatch: msm,
		}, nil
	}
	return nil, fmt.Errorf("terms_set query must have a field")
}

func (q *TermsSetQuery) Type() string { return "terms_set" }

func (q *TermsSetQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, term := range q.Terms {
		bq.AddShould(bluge.NewTermQuery(term).SetField(q.Field))
	}
	msm := q.MinimumShouldMatch
	if msm < 1 {
		msm = 1
	}
	bq.SetMinShould(msm)
	return bq, nil
}
