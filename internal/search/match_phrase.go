package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// MatchPhraseQuery matches documents where the field contains the given phrase.
type MatchPhraseQuery struct {
	Field     string
	QueryText string
	Slop      int
}

func parseMatchPhraseQuery(body map[string]interface{}) (*MatchPhraseQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("match_phrase query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &MatchPhraseQuery{Field: field, QueryText: v}, nil
		case map[string]interface{}:
			queryText, _ := v["query"].(string)
			slop := 0
			if s, ok := v["slop"].(float64); ok {
				slop = int(s)
			}
			return &MatchPhraseQuery{Field: field, QueryText: queryText, Slop: slop}, nil
		default:
			return nil, fmt.Errorf("invalid match_phrase query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("match_phrase query must have a field")
}

func (q *MatchPhraseQuery) Type() string { return "match_phrase" }

func (q *MatchPhraseQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewMatchPhraseQuery(q.QueryText).SetField(q.Field).SetSlop(q.Slop), nil
}
