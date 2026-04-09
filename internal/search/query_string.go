package search

import (
	"fmt"
	"strings"

	"github.com/blugelabs/bluge"
)

// QueryStringQuery parses a query string with AND/OR/NOT operators.
// Simplified: strips operators and creates a MatchQuery on the default field or first field.
type QueryStringQuery struct {
	QueryText    string
	DefaultField string
	Fields       []string
}

func parseQueryStringQuery(body map[string]interface{}) (*QueryStringQuery, error) {
	queryText, ok := body["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query_string query requires a query string")
	}
	q := &QueryStringQuery{QueryText: queryText}
	if df, ok := body["default_field"].(string); ok {
		q.DefaultField = df
	}
	if fieldsRaw, ok := body["fields"].([]interface{}); ok {
		for _, f := range fieldsRaw {
			if s, ok := f.(string); ok {
				q.Fields = append(q.Fields, s)
			}
		}
	}
	return q, nil
}

func (q *QueryStringQuery) Type() string { return "query_string" }

func (q *QueryStringQuery) ToBluge() (bluge.Query, error) {
	// Strip AND/OR/NOT operators for simplified implementation.
	text := strings.NewReplacer(" AND ", " ", " OR ", " ", " NOT ", " ").Replace(q.QueryText)
	text = strings.TrimSpace(text)

	field := q.DefaultField
	if field == "" && len(q.Fields) > 0 {
		field = q.Fields[0]
	}
	if field == "" {
		field = "_all"
	}

	if len(q.Fields) > 1 {
		bq := bluge.NewBooleanQuery()
		for _, f := range q.Fields {
			bq.AddShould(bluge.NewMatchQuery(text).SetField(f))
		}
		bq.SetMinShould(1)
		return bq, nil
	}
	return bluge.NewMatchQuery(text).SetField(field), nil
}

// SimpleQueryStringQuery parses a simple query string with +, |, - operators.
// Simplified: strips operators and creates a MatchQuery on the given fields.
type SimpleQueryStringQuery struct {
	QueryText string
	Fields    []string
}

func parseSimpleQueryStringQuery(body map[string]interface{}) (*SimpleQueryStringQuery, error) {
	queryText, ok := body["query"].(string)
	if !ok {
		return nil, fmt.Errorf("simple_query_string query requires a query string")
	}
	q := &SimpleQueryStringQuery{QueryText: queryText}
	if fieldsRaw, ok := body["fields"].([]interface{}); ok {
		for _, f := range fieldsRaw {
			if s, ok := f.(string); ok {
				q.Fields = append(q.Fields, s)
			}
		}
	}
	return q, nil
}

func (q *SimpleQueryStringQuery) Type() string { return "simple_query_string" }

func (q *SimpleQueryStringQuery) ToBluge() (bluge.Query, error) {
	// Strip +, |, - operators for simplified implementation.
	replacer := strings.NewReplacer("+", " ", "|", " ", "-", " ")
	text := strings.TrimSpace(replacer.Replace(q.QueryText))

	field := "_all"
	if len(q.Fields) > 0 {
		field = q.Fields[0]
	}

	if len(q.Fields) > 1 {
		bq := bluge.NewBooleanQuery()
		for _, f := range q.Fields {
			bq.AddShould(bluge.NewMatchQuery(text).SetField(f))
		}
		bq.SetMinShould(1)
		return bq, nil
	}
	return bluge.NewMatchQuery(text).SetField(field), nil
}
