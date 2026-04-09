package search

import (
	"fmt"
	"strings"

	"github.com/blugelabs/bluge"
)

// CombinedFieldsQuery searches multiple fields with a single query string.
// Approximated as a BooleanQuery with Should across all fields.
type CombinedFieldsQuery struct {
	QueryText string
	Fields    []string
}

func parseCombinedFieldsQuery(body map[string]interface{}) (*CombinedFieldsQuery, error) {
	queryText, ok := body["query"].(string)
	if !ok {
		return nil, fmt.Errorf("combined_fields query requires a query string")
	}
	fieldsRaw, ok := body["fields"]
	if !ok {
		return nil, fmt.Errorf("combined_fields query requires fields")
	}
	fieldsArr, ok := fieldsRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("combined_fields fields must be an array")
	}
	fields := make([]string, 0, len(fieldsArr))
	for _, f := range fieldsArr {
		s, ok := f.(string)
		if !ok {
			return nil, fmt.Errorf("combined_fields fields must be strings")
		}
		fields = append(fields, s)
	}
	return &CombinedFieldsQuery{QueryText: queryText, Fields: fields}, nil
}

func (q *CombinedFieldsQuery) Type() string { return "combined_fields" }

func (q *CombinedFieldsQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, field := range q.Fields {
		bq.AddShould(bluge.NewMatchQuery(q.QueryText).SetField(field))
	}
	bq.SetMinShould(1)
	return bq, nil
}

// MoreLikeThisQuery finds documents similar to a given piece of text.
// Approximated by splitting text into terms and building a BooleanQuery Should.
type MoreLikeThisQuery struct {
	Fields   []string
	LikeText string
}

func parseMoreLikeThisQuery(body map[string]interface{}) (*MoreLikeThisQuery, error) {
	likeText := ""
	if like, ok := body["like"].(string); ok {
		likeText = like
	}

	fieldsRaw, ok := body["fields"]
	if !ok {
		return nil, fmt.Errorf("more_like_this query requires fields")
	}
	fieldsArr, ok := fieldsRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("more_like_this fields must be an array")
	}
	fields := make([]string, 0, len(fieldsArr))
	for _, f := range fieldsArr {
		s, ok := f.(string)
		if !ok {
			return nil, fmt.Errorf("more_like_this fields must be strings")
		}
		fields = append(fields, s)
	}
	return &MoreLikeThisQuery{Fields: fields, LikeText: likeText}, nil
}

func (q *MoreLikeThisQuery) Type() string { return "more_like_this" }

func (q *MoreLikeThisQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	terms := strings.Fields(q.LikeText)
	for _, field := range q.Fields {
		for _, term := range terms {
			bq.AddShould(bluge.NewTermQuery(strings.ToLower(term)).SetField(field))
		}
	}
	bq.SetMinShould(1)
	return bq, nil
}

// IntervalQuery matches documents based on term proximity/ordering rules.
// Approximated by extracting the match query text and using MatchPhraseQuery.
type IntervalQuery struct {
	Field string
	Rule  map[string]interface{}
}

func parseIntervalQuery(body map[string]interface{}) (*IntervalQuery, error) {
	for field, value := range body {
		ruleMap, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("intervals field value must be an object")
		}
		return &IntervalQuery{Field: field, Rule: ruleMap}, nil
	}
	return nil, fmt.Errorf("intervals query requires a field")
}

func (q *IntervalQuery) Type() string { return "intervals" }

func (q *IntervalQuery) ToBluge() (bluge.Query, error) {
	// Extract "match.query" from the rule for approximation.
	if matchRaw, ok := q.Rule["match"]; ok {
		if matchMap, ok := matchRaw.(map[string]interface{}); ok {
			if queryText, ok := matchMap["query"].(string); ok {
				return bluge.NewMatchPhraseQuery(queryText).SetField(q.Field), nil
			}
		}
	}
	// Fallback: match_all
	return bluge.NewMatchAllQuery(), nil
}

// WrapperQuery wraps a base64-encoded query.
// Base64 decode not implemented; approximated with match_all.
type WrapperQuery struct {
	Query string
}

func parseWrapperQuery(body map[string]interface{}) (*WrapperQuery, error) {
	queryStr, _ := body["query"].(string)
	return &WrapperQuery{Query: queryStr}, nil
}

func (q *WrapperQuery) Type() string { return "wrapper" }

func (q *WrapperQuery) ToBluge() (bluge.Query, error) {
	// Base64 decoding not implemented; approximate with match_all.
	return bluge.NewMatchAllQuery(), nil
}

// DistanceFeatureQuery boosts scores based on proximity to an origin value.
// Distance-based scoring not supported in Bluge; approximated with match_all.
type DistanceFeatureQuery struct {
	Field  string
	Origin interface{}
	Pivot  string
}

func parseDistanceFeatureQuery(body map[string]interface{}) (*DistanceFeatureQuery, error) {
	field, _ := body["field"].(string)
	origin := body["origin"]
	pivot, _ := body["pivot"].(string)
	return &DistanceFeatureQuery{Field: field, Origin: origin, Pivot: pivot}, nil
}

func (q *DistanceFeatureQuery) Type() string { return "distance_feature" }

func (q *DistanceFeatureQuery) ToBluge() (bluge.Query, error) {
	// Distance-based scoring not supported; approximate with match_all.
	return bluge.NewMatchAllQuery(), nil
}

// StubQuery is a placeholder for query types that have no meaningful Bluge equivalent.
type StubQuery struct {
	TypeName string
}

func (q *StubQuery) Type() string { return q.TypeName }

func (q *StubQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewMatchAllQuery(), nil
}
