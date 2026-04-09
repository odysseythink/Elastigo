package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// SpanTermQuery approximates span_term with a plain TermQuery.
type SpanTermQuery struct {
	Field string
	Value string
}

func parseSpanTermQuery(body map[string]interface{}) (*SpanTermQuery, error) {
	for field, value := range body {
		switch v := value.(type) {
		case string:
			return &SpanTermQuery{Field: field, Value: v}, nil
		case map[string]interface{}:
			val, _ := v["value"].(string)
			return &SpanTermQuery{Field: field, Value: val}, nil
		default:
			return nil, fmt.Errorf("span_term value for field %q must be a string or object", field)
		}
	}
	return nil, fmt.Errorf("span_term query requires a field")
}

func (q *SpanTermQuery) Type() string { return "span_term" }

func (q *SpanTermQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewTermQuery(q.Value).SetField(q.Field), nil
}

// SpanNearQuery approximates span_near with a BooleanQuery (Must all clauses).
type SpanNearQuery struct {
	Clauses []Query
	Slop    int
	InOrder bool
}

func parseSpanNearQuery(body map[string]interface{}) (*SpanNearQuery, error) {
	clausesRaw, ok := body["clauses"]
	if !ok {
		return nil, fmt.Errorf("span_near query requires clauses")
	}
	clauses, err := parseClauses(clausesRaw)
	if err != nil {
		return nil, fmt.Errorf("span_near clauses: %w", err)
	}
	q := &SpanNearQuery{Clauses: clauses}
	if slop, ok := body["slop"].(float64); ok {
		q.Slop = int(slop)
	}
	if inOrder, ok := body["in_order"].(bool); ok {
		q.InOrder = inOrder
	}
	return q, nil
}

func (q *SpanNearQuery) Type() string { return "span_near" }

func (q *SpanNearQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, clause := range q.Clauses {
		inner, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddMust(inner)
	}
	return bq, nil
}

// SpanOrQuery approximates span_or with a BooleanQuery (Should any clause).
type SpanOrQuery struct {
	Clauses []Query
}

func parseSpanOrQuery(body map[string]interface{}) (*SpanOrQuery, error) {
	clausesRaw, ok := body["clauses"]
	if !ok {
		return nil, fmt.Errorf("span_or query requires clauses")
	}
	clauses, err := parseClauses(clausesRaw)
	if err != nil {
		return nil, fmt.Errorf("span_or clauses: %w", err)
	}
	return &SpanOrQuery{Clauses: clauses}, nil
}

func (q *SpanOrQuery) Type() string { return "span_or" }

func (q *SpanOrQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	for _, clause := range q.Clauses {
		inner, err := clause.ToBluge()
		if err != nil {
			return nil, err
		}
		bq.AddShould(inner)
	}
	bq.SetMinShould(1)
	return bq, nil
}

// SpanNotQuery approximates span_not with Must include + MustNot exclude.
type SpanNotQuery struct {
	Include Query
	Exclude Query
}

func parseSpanNotQuery(body map[string]interface{}) (*SpanNotQuery, error) {
	includeRaw, ok := body["include"]
	if !ok {
		return nil, fmt.Errorf("span_not query requires include")
	}
	includeMap, ok := includeRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_not include must be an object")
	}
	include, err := ParseQuery(includeMap)
	if err != nil {
		return nil, fmt.Errorf("span_not include: %w", err)
	}

	excludeRaw, ok := body["exclude"]
	if !ok {
		return nil, fmt.Errorf("span_not query requires exclude")
	}
	excludeMap, ok := excludeRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_not exclude must be an object")
	}
	exclude, err := ParseQuery(excludeMap)
	if err != nil {
		return nil, fmt.Errorf("span_not exclude: %w", err)
	}

	return &SpanNotQuery{Include: include, Exclude: exclude}, nil
}

func (q *SpanNotQuery) Type() string { return "span_not" }

func (q *SpanNotQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	inner, err := q.Include.ToBluge()
	if err != nil {
		return nil, err
	}
	bq.AddMust(inner)
	excl, err := q.Exclude.ToBluge()
	if err != nil {
		return nil, err
	}
	bq.AddMustNot(excl)
	return bq, nil
}

// SpanFirstQuery approximates span_first by delegating to the inner match query.
type SpanFirstQuery struct {
	Match Query
	End   int
}

func parseSpanFirstQuery(body map[string]interface{}) (*SpanFirstQuery, error) {
	matchRaw, ok := body["match"]
	if !ok {
		return nil, fmt.Errorf("span_first query requires match")
	}
	matchMap, ok := matchRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_first match must be an object")
	}
	match, err := ParseQuery(matchMap)
	if err != nil {
		return nil, fmt.Errorf("span_first match: %w", err)
	}
	q := &SpanFirstQuery{Match: match}
	if end, ok := body["end"].(float64); ok {
		q.End = int(end)
	}
	return q, nil
}

func (q *SpanFirstQuery) Type() string { return "span_first" }

func (q *SpanFirstQuery) ToBluge() (bluge.Query, error) {
	return q.Match.ToBluge()
}

// SpanContainingQuery approximates span_containing by requiring both big and little.
type SpanContainingQuery struct {
	Big    Query
	Little Query
}

func parseSpanContainingQuery(body map[string]interface{}) (*SpanContainingQuery, error) {
	bigRaw, ok := body["big"]
	if !ok {
		return nil, fmt.Errorf("span_containing query requires big")
	}
	bigMap, ok := bigRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_containing big must be an object")
	}
	big, err := ParseQuery(bigMap)
	if err != nil {
		return nil, fmt.Errorf("span_containing big: %w", err)
	}

	littleRaw, ok := body["little"]
	if !ok {
		return nil, fmt.Errorf("span_containing query requires little")
	}
	littleMap, ok := littleRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_containing little must be an object")
	}
	little, err := ParseQuery(littleMap)
	if err != nil {
		return nil, fmt.Errorf("span_containing little: %w", err)
	}

	return &SpanContainingQuery{Big: big, Little: little}, nil
}

func (q *SpanContainingQuery) Type() string { return "span_containing" }

func (q *SpanContainingQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	bigQ, err := q.Big.ToBluge()
	if err != nil {
		return nil, err
	}
	littleQ, err := q.Little.ToBluge()
	if err != nil {
		return nil, err
	}
	bq.AddMust(bigQ)
	bq.AddMust(littleQ)
	return bq, nil
}

// SpanWithinQuery approximates span_within by requiring both big and little.
type SpanWithinQuery struct {
	Big    Query
	Little Query
}

func parseSpanWithinQuery(body map[string]interface{}) (*SpanWithinQuery, error) {
	bigRaw, ok := body["big"]
	if !ok {
		return nil, fmt.Errorf("span_within query requires big")
	}
	bigMap, ok := bigRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_within big must be an object")
	}
	big, err := ParseQuery(bigMap)
	if err != nil {
		return nil, fmt.Errorf("span_within big: %w", err)
	}

	littleRaw, ok := body["little"]
	if !ok {
		return nil, fmt.Errorf("span_within query requires little")
	}
	littleMap, ok := littleRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_within little must be an object")
	}
	little, err := ParseQuery(littleMap)
	if err != nil {
		return nil, fmt.Errorf("span_within little: %w", err)
	}

	return &SpanWithinQuery{Big: big, Little: little}, nil
}

func (q *SpanWithinQuery) Type() string { return "span_within" }

func (q *SpanWithinQuery) ToBluge() (bluge.Query, error) {
	bq := bluge.NewBooleanQuery()
	bigQ, err := q.Big.ToBluge()
	if err != nil {
		return nil, err
	}
	littleQ, err := q.Little.ToBluge()
	if err != nil {
		return nil, err
	}
	bq.AddMust(bigQ)
	bq.AddMust(littleQ)
	return bq, nil
}

// SpanMultiTermQuery approximates span_multi by delegating to the inner match query.
type SpanMultiTermQuery struct {
	Match Query
}

func parseSpanMultiTermQuery(body map[string]interface{}) (*SpanMultiTermQuery, error) {
	matchRaw, ok := body["match"]
	if !ok {
		return nil, fmt.Errorf("span_multi query requires match")
	}
	matchMap, ok := matchRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("span_multi match must be an object")
	}
	match, err := ParseQuery(matchMap)
	if err != nil {
		return nil, fmt.Errorf("span_multi match: %w", err)
	}
	return &SpanMultiTermQuery{Match: match}, nil
}

func (q *SpanMultiTermQuery) Type() string { return "span_multi" }

func (q *SpanMultiTermQuery) ToBluge() (bluge.Query, error) {
	return q.Match.ToBluge()
}

// FieldMaskingSpanQuery approximates field_masking_span by delegating to the inner query.
type FieldMaskingSpanQuery struct {
	InnerQuery Query
	Field      string
}

func parseFieldMaskingSpanQuery(body map[string]interface{}) (*FieldMaskingSpanQuery, error) {
	queryRaw, ok := body["query"]
	if !ok {
		return nil, fmt.Errorf("field_masking_span query requires query")
	}
	queryMap, ok := queryRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("field_masking_span query must be an object")
	}
	inner, err := ParseQuery(queryMap)
	if err != nil {
		return nil, fmt.Errorf("field_masking_span query: %w", err)
	}
	field, _ := body["field"].(string)
	return &FieldMaskingSpanQuery{InnerQuery: inner, Field: field}, nil
}

func (q *FieldMaskingSpanQuery) Type() string { return "field_masking_span" }

func (q *FieldMaskingSpanQuery) ToBluge() (bluge.Query, error) {
	return q.InnerQuery.ToBluge()
}
