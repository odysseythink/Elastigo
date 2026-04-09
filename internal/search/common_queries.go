package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// MatchAllQuery matches every document.
type MatchAllQuery struct{}

func (q *MatchAllQuery) Type() string { return "match_all" }

func (q *MatchAllQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewMatchAllQuery(), nil
}

// MatchNoneQuery matches no documents.
type MatchNoneQuery struct{}

func (q *MatchNoneQuery) Type() string { return "match_none" }

func (q *MatchNoneQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewMatchNoneQuery(), nil
}

// ExistsQuery matches documents that have a value for the given field.
type ExistsQuery struct {
	Field string
}

func parseExistsQuery(body map[string]interface{}) (*ExistsQuery, error) {
	field, ok := body["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("exists query requires a \"field\" string")
	}
	return &ExistsQuery{Field: field}, nil
}

func (q *ExistsQuery) Type() string { return "exists" }

func (q *ExistsQuery) ToBluge() (bluge.Query, error) {
	// Use a wildcard query to match any document that has at least one term in the field.
	return bluge.NewWildcardQuery("*").SetField(q.Field), nil
}

// IdsQuery matches documents by their _id values.
type IdsQuery struct {
	Values []string
}

func parseIdsQuery(body map[string]interface{}) (*IdsQuery, error) {
	raw, ok := body["values"]
	if !ok {
		return nil, fmt.Errorf("ids query requires a \"values\" array")
	}
	arr, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ids query \"values\" must be an array")
	}
	ids := make([]string, 0, len(arr))
	for _, v := range arr {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("ids query values must be strings")
		}
		ids = append(ids, s)
	}
	return &IdsQuery{Values: ids}, nil
}

func (q *IdsQuery) Type() string { return "ids" }

func (q *IdsQuery) ToBluge() (bluge.Query, error) {
	if len(q.Values) == 0 {
		return bluge.NewMatchNoneQuery(), nil
	}
	bq := bluge.NewBooleanQuery()
	for _, id := range q.Values {
		bq.AddShould(bluge.NewTermQuery(id).SetField("_id"))
	}
	bq.SetMinShould(1)
	return bq, nil
}
