package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// NestedQuery matches nested documents. Since fields are stored with dot notation
// in our flat index, we delegate directly to the inner query.
type NestedQuery struct {
	Path  string
	Query Query
}

func parseNestedQuery(body map[string]interface{}) (*NestedQuery, error) {
	path, ok := body["path"].(string)
	if !ok {
		return nil, fmt.Errorf("nested query requires a path string")
	}
	queryRaw, ok := body["query"]
	if !ok {
		return nil, fmt.Errorf("nested query requires a query object")
	}
	queryMap, ok := queryRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("nested query must be an object")
	}
	inner, err := ParseQuery(queryMap)
	if err != nil {
		return nil, fmt.Errorf("nested query: %w", err)
	}
	return &NestedQuery{Path: path, Query: inner}, nil
}

func (q *NestedQuery) Type() string { return "nested" }

func (q *NestedQuery) ToBluge() (bluge.Query, error) {
	// Flat implementation: delegate to the inner query.
	return q.Query.ToBluge()
}
