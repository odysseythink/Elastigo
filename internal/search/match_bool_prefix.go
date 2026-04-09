package search

import (
	"fmt"
	"strings"

	"github.com/blugelabs/bluge"
)

// MatchBoolPrefixQuery matches all-but-last words as term queries and the
// last word as a prefix query, combined with BooleanQuery Should (min 1).
type MatchBoolPrefixQuery struct {
	Field     string
	QueryText string
}

func parseMatchBoolPrefixQuery(body map[string]interface{}) (*MatchBoolPrefixQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("match_bool_prefix query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &MatchBoolPrefixQuery{Field: field, QueryText: v}, nil
		case map[string]interface{}:
			query, _ := v["query"].(string)
			return &MatchBoolPrefixQuery{Field: field, QueryText: query}, nil
		default:
			return nil, fmt.Errorf("invalid match_bool_prefix value for field %q", field)
		}
	}
	return nil, fmt.Errorf("match_bool_prefix query must have a field")
}

func (q *MatchBoolPrefixQuery) Type() string { return "match_bool_prefix" }

func (q *MatchBoolPrefixQuery) ToBluge() (bluge.Query, error) {
	words := strings.Fields(strings.ToLower(q.QueryText))
	if len(words) == 0 {
		return bluge.NewMatchNoneQuery(), nil
	}

	bq := bluge.NewBooleanQuery()

	// All but last word: term queries
	for _, word := range words[:len(words)-1] {
		bq.AddShould(bluge.NewTermQuery(word).SetField(q.Field))
	}

	// Last word: prefix query
	last := words[len(words)-1]
	bq.AddShould(bluge.NewPrefixQuery(last).SetField(q.Field))

	bq.SetMinShould(1)
	return bq, nil
}
