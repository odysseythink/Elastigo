package search

import (
	"fmt"
	"strings"

	"github.com/blugelabs/bluge"
)

// MatchPhrasePrefixQuery matches documents where the field contains the phrase
// and the last word is treated as a prefix.
type MatchPhrasePrefixQuery struct {
	Field         string
	QueryText     string
	MaxExpansions int
}

func parseMatchPhrasePrefixQuery(body map[string]interface{}) (*MatchPhrasePrefixQuery, error) {
	if len(body) != 1 {
		return nil, fmt.Errorf("match_phrase_prefix query must have exactly one field")
	}
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &MatchPhrasePrefixQuery{Field: field, QueryText: v, MaxExpansions: 50}, nil
		case map[string]interface{}:
			queryText, _ := v["query"].(string)
			maxExpansions := 50
			if me, ok := v["max_expansions"].(float64); ok {
				maxExpansions = int(me)
			}
			return &MatchPhrasePrefixQuery{Field: field, QueryText: queryText, MaxExpansions: maxExpansions}, nil
		default:
			return nil, fmt.Errorf("invalid match_phrase_prefix query value for field %q", field)
		}
	}
	return nil, fmt.Errorf("match_phrase_prefix query must have a field")
}

func (q *MatchPhrasePrefixQuery) Type() string { return "match_phrase_prefix" }

func (q *MatchPhrasePrefixQuery) ToBluge() (bluge.Query, error) {
	words := strings.Fields(q.QueryText)
	if len(words) == 0 {
		return bluge.NewMatchAllQuery(), nil
	}
	if len(words) == 1 {
		return bluge.NewPrefixQuery(words[0]).SetField(q.Field), nil
	}

	// All but the last word form a phrase; the last word is a prefix.
	phrase := strings.Join(words[:len(words)-1], " ")
	lastWord := words[len(words)-1]

	bq := bluge.NewBooleanQuery()
	bq.AddMust(bluge.NewMatchPhraseQuery(phrase).SetField(q.Field))
	bq.AddMust(bluge.NewPrefixQuery(lastWord).SetField(q.Field))
	return bq, nil
}
