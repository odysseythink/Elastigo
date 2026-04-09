package search

import (
	"testing"
)

func TestParseMatchQuery(t *testing.T) {
	raw := map[string]interface{}{
		"match": map[string]interface{}{
			"title": "hello world",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "match" {
		t.Errorf("expected type match, got %s", q.Type())
	}
	mq, ok := q.(*MatchQuery)
	if !ok {
		t.Fatal("expected *MatchQuery")
	}
	if mq.Field != "title" {
		t.Errorf("expected field 'title', got %q", mq.Field)
	}
	if mq.QueryText != "hello world" {
		t.Errorf("expected query 'hello world', got %q", mq.QueryText)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMatchQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"match": map[string]interface{}{
			"title": map[string]interface{}{
				"query":    "hello world",
				"operator": "and",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	mq, ok := q.(*MatchQuery)
	if !ok {
		t.Fatal("expected *MatchQuery")
	}
	if mq.Operator != "and" {
		t.Errorf("expected operator 'and', got %q", mq.Operator)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseTermQuery(t *testing.T) {
	raw := map[string]interface{}{
		"term": map[string]interface{}{
			"status": "active",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "term" {
		t.Errorf("expected type term, got %s", q.Type())
	}
	tq, ok := q.(*TermQuery)
	if !ok {
		t.Fatal("expected *TermQuery")
	}
	if tq.Field != "status" {
		t.Errorf("expected field 'status', got %q", tq.Field)
	}
	if tq.Value != "active" {
		t.Errorf("expected value 'active', got %q", tq.Value)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseRangeQuery(t *testing.T) {
	gte := 10.0
	lt := 100.0
	raw := map[string]interface{}{
		"range": map[string]interface{}{
			"price": map[string]interface{}{
				"gte": gte,
				"lt":  lt,
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "range" {
		t.Errorf("expected type range, got %s", q.Type())
	}
	rq, ok := q.(*RangeQuery)
	if !ok {
		t.Fatal("expected *RangeQuery")
	}
	if rq.Field != "price" {
		t.Errorf("expected field 'price', got %q", rq.Field)
	}
	if rq.Gte == nil || *rq.Gte != gte {
		t.Errorf("expected Gte=%v", gte)
	}
	if rq.Lt == nil || *rq.Lt != lt {
		t.Errorf("expected Lt=%v", lt)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseBoolQuery(t *testing.T) {
	raw := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []interface{}{
				map[string]interface{}{
					"match": map[string]interface{}{
						"title": "hello",
					},
				},
			},
			"must_not": map[string]interface{}{
				"term": map[string]interface{}{
					"status": "inactive",
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "bool" {
		t.Errorf("expected type bool, got %s", q.Type())
	}
	bq, ok := q.(*BoolQuery)
	if !ok {
		t.Fatal("expected *BoolQuery")
	}
	if len(bq.Must) != 1 {
		t.Errorf("expected 1 must clause, got %d", len(bq.Must))
	}
	if len(bq.MustNot) != 1 {
		t.Errorf("expected 1 must_not clause, got %d", len(bq.MustNot))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMatchAllQuery(t *testing.T) {
	raw := map[string]interface{}{
		"match_all": map[string]interface{}{},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "match_all" {
		t.Errorf("expected type match_all, got %s", q.Type())
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseExistsQuery(t *testing.T) {
	raw := map[string]interface{}{
		"exists": map[string]interface{}{
			"field": "title",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "exists" {
		t.Errorf("expected type exists, got %s", q.Type())
	}
	eq, ok := q.(*ExistsQuery)
	if !ok {
		t.Fatal("expected *ExistsQuery")
	}
	if eq.Field != "title" {
		t.Errorf("expected field 'title', got %q", eq.Field)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseIdsQuery(t *testing.T) {
	raw := map[string]interface{}{
		"ids": map[string]interface{}{
			"values": []interface{}{"1", "2", "3"},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "ids" {
		t.Errorf("expected type ids, got %s", q.Type())
	}
	iq, ok := q.(*IdsQuery)
	if !ok {
		t.Fatal("expected *IdsQuery")
	}
	if len(iq.Values) != 3 {
		t.Errorf("expected 3 values, got %d", len(iq.Values))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseUnknownQuery(t *testing.T) {
	raw := map[string]interface{}{
		"unknown_query_type": map[string]interface{}{
			"title": "hello",
		},
	}
	_, err := ParseQuery(raw)
	if err == nil {
		t.Fatal("expected error for unknown query type")
	}
}

func TestParsePrefixQuery(t *testing.T) {
	raw := map[string]interface{}{
		"prefix": map[string]interface{}{
			"title": "hel",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "prefix" {
		t.Errorf("expected type prefix, got %s", q.Type())
	}
	pq, ok := q.(*PrefixQuery)
	if !ok {
		t.Fatal("expected *PrefixQuery")
	}
	if pq.Field != "title" {
		t.Errorf("expected field 'title', got %q", pq.Field)
	}
	if pq.Prefix != "hel" {
		t.Errorf("expected prefix 'hel', got %q", pq.Prefix)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParsePrefixQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"prefix": map[string]interface{}{
			"title": map[string]interface{}{
				"value": "hel",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	pq, ok := q.(*PrefixQuery)
	if !ok {
		t.Fatal("expected *PrefixQuery")
	}
	if pq.Prefix != "hel" {
		t.Errorf("expected prefix 'hel', got %q", pq.Prefix)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseWildcardQuery(t *testing.T) {
	raw := map[string]interface{}{
		"wildcard": map[string]interface{}{
			"title": "hel*o",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "wildcard" {
		t.Errorf("expected type wildcard, got %s", q.Type())
	}
	wq, ok := q.(*WildcardQuery)
	if !ok {
		t.Fatal("expected *WildcardQuery")
	}
	if wq.Field != "title" {
		t.Errorf("expected field 'title', got %q", wq.Field)
	}
	if wq.Pattern != "hel*o" {
		t.Errorf("expected pattern 'hel*o', got %q", wq.Pattern)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseWildcardQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"wildcard": map[string]interface{}{
			"title": map[string]interface{}{
				"value": "hel*o",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	wq, ok := q.(*WildcardQuery)
	if !ok {
		t.Fatal("expected *WildcardQuery")
	}
	if wq.Pattern != "hel*o" {
		t.Errorf("expected pattern 'hel*o', got %q", wq.Pattern)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseFuzzyQuery(t *testing.T) {
	raw := map[string]interface{}{
		"fuzzy": map[string]interface{}{
			"title": "helo",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "fuzzy" {
		t.Errorf("expected type fuzzy, got %s", q.Type())
	}
	fq, ok := q.(*FuzzyQuery)
	if !ok {
		t.Fatal("expected *FuzzyQuery")
	}
	if fq.Field != "title" {
		t.Errorf("expected field 'title', got %q", fq.Field)
	}
	if fq.Value != "helo" {
		t.Errorf("expected value 'helo', got %q", fq.Value)
	}
	if fq.Fuzziness != 1 {
		t.Errorf("expected default fuzziness 1, got %d", fq.Fuzziness)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseFuzzyQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"fuzzy": map[string]interface{}{
			"title": map[string]interface{}{
				"value":     "helo",
				"fuzziness": float64(2),
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	fq, ok := q.(*FuzzyQuery)
	if !ok {
		t.Fatal("expected *FuzzyQuery")
	}
	if fq.Value != "helo" {
		t.Errorf("expected value 'helo', got %q", fq.Value)
	}
	if fq.Fuzziness != 2 {
		t.Errorf("expected fuzziness 2, got %d", fq.Fuzziness)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMatchPhraseQuery(t *testing.T) {
	raw := map[string]interface{}{
		"match_phrase": map[string]interface{}{
			"title": "hello world",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "match_phrase" {
		t.Errorf("expected type match_phrase, got %s", q.Type())
	}
	mpq, ok := q.(*MatchPhraseQuery)
	if !ok {
		t.Fatal("expected *MatchPhraseQuery")
	}
	if mpq.Field != "title" {
		t.Errorf("expected field 'title', got %q", mpq.Field)
	}
	if mpq.QueryText != "hello world" {
		t.Errorf("expected query 'hello world', got %q", mpq.QueryText)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMatchPhraseQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"match_phrase": map[string]interface{}{
			"title": map[string]interface{}{
				"query": "hello world",
				"slop":  float64(2),
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	mpq, ok := q.(*MatchPhraseQuery)
	if !ok {
		t.Fatal("expected *MatchPhraseQuery")
	}
	if mpq.QueryText != "hello world" {
		t.Errorf("expected query 'hello world', got %q", mpq.QueryText)
	}
	if mpq.Slop != 2 {
		t.Errorf("expected slop 2, got %d", mpq.Slop)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMultiMatchQuery(t *testing.T) {
	raw := map[string]interface{}{
		"multi_match": map[string]interface{}{
			"query":  "hello world",
			"fields": []interface{}{"title", "description"},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "multi_match" {
		t.Errorf("expected type multi_match, got %s", q.Type())
	}
	mmq, ok := q.(*MultiMatchQuery)
	if !ok {
		t.Fatal("expected *MultiMatchQuery")
	}
	if mmq.QueryText != "hello world" {
		t.Errorf("expected query 'hello world', got %q", mmq.QueryText)
	}
	if len(mmq.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(mmq.Fields))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMultiMatchQueryBestFields(t *testing.T) {
	raw := map[string]interface{}{
		"multi_match": map[string]interface{}{
			"query":  "hello world",
			"fields": []interface{}{"title", "description"},
			"type":   "best_fields",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	mmq, ok := q.(*MultiMatchQuery)
	if !ok {
		t.Fatal("expected *MultiMatchQuery")
	}
	if mmq.MatchType != "best_fields" {
		t.Errorf("expected type 'best_fields', got %q", mmq.MatchType)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseBoolQueryMinimumShouldMatch(t *testing.T) {
	raw := map[string]interface{}{
		"bool": map[string]interface{}{
			"should": []interface{}{
				map[string]interface{}{"match": map[string]interface{}{"title": "a"}},
				map[string]interface{}{"match": map[string]interface{}{"title": "b"}},
				map[string]interface{}{"match": map[string]interface{}{"title": "c"}},
			},
			"minimum_should_match": float64(2),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	bq, ok := q.(*BoolQuery)
	if !ok {
		t.Fatal("expected *BoolQuery")
	}
	if len(bq.Should) != 3 {
		t.Errorf("expected 3 should clauses, got %d", len(bq.Should))
	}
	if bq.MinimumShouldMatch != 2 {
		t.Errorf("expected minimum_should_match 2, got %d", bq.MinimumShouldMatch)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseBoolQueryBoost(t *testing.T) {
	raw := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []interface{}{
				map[string]interface{}{"match": map[string]interface{}{"title": "hello"}},
			},
			"boost": float64(1.5),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	bq, ok := q.(*BoolQuery)
	if !ok {
		t.Fatal("expected *BoolQuery")
	}
	if bq.Boost != 1.5 {
		t.Errorf("expected boost 1.5, got %f", bq.Boost)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseTermsQuery(t *testing.T) {
	raw := map[string]interface{}{
		"terms": map[string]interface{}{
			"status": []interface{}{"active", "pending"},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "terms" {
		t.Errorf("expected type terms, got %s", q.Type())
	}
	tq, ok := q.(*TermsQuery)
	if !ok {
		t.Fatal("expected *TermsQuery")
	}
	if tq.Field != "status" {
		t.Errorf("expected field 'status', got %q", tq.Field)
	}
	if len(tq.Values) != 2 {
		t.Errorf("expected 2 values, got %d", len(tq.Values))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseConstantScoreQuery(t *testing.T) {
	raw := map[string]interface{}{
		"constant_score": map[string]interface{}{
			"filter": map[string]interface{}{
				"term": map[string]interface{}{"status": "active"},
			},
			"boost": float64(1.2),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "constant_score" {
		t.Errorf("expected type constant_score, got %s", q.Type())
	}
	csq, ok := q.(*ConstantScoreQuery)
	if !ok {
		t.Fatal("expected *ConstantScoreQuery")
	}
	if csq.Boost != 1.2 {
		t.Errorf("expected boost 1.2, got %f", csq.Boost)
	}
	if csq.Filter == nil {
		t.Error("expected non-nil filter")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseDisMaxQuery(t *testing.T) {
	raw := map[string]interface{}{
		"dis_max": map[string]interface{}{
			"queries": []interface{}{
				map[string]interface{}{"match": map[string]interface{}{"title": "hello"}},
				map[string]interface{}{"match": map[string]interface{}{"body": "hello"}},
			},
			"tie_breaker": float64(0.7),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "dis_max" {
		t.Errorf("expected type dis_max, got %s", q.Type())
	}
	dmq, ok := q.(*DisMaxQuery)
	if !ok {
		t.Fatal("expected *DisMaxQuery")
	}
	if len(dmq.Queries) != 2 {
		t.Errorf("expected 2 queries, got %d", len(dmq.Queries))
	}
	if dmq.TieBreaker != 0.7 {
		t.Errorf("expected tie_breaker 0.7, got %f", dmq.TieBreaker)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseBoostingQuery(t *testing.T) {
	raw := map[string]interface{}{
		"boosting": map[string]interface{}{
			"positive": map[string]interface{}{
				"match": map[string]interface{}{"title": "hello"},
			},
			"negative": map[string]interface{}{
				"term": map[string]interface{}{"status": "inactive"},
			},
			"negative_boost": float64(0.5),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "boosting" {
		t.Errorf("expected type boosting, got %s", q.Type())
	}
	bq, ok := q.(*BoostingQuery)
	if !ok {
		t.Fatal("expected *BoostingQuery")
	}
	if bq.NegativeBoost != 0.5 {
		t.Errorf("expected negative_boost 0.5, got %f", bq.NegativeBoost)
	}
	if bq.Positive == nil {
		t.Error("expected non-nil positive query")
	}
	if bq.Negative == nil {
		t.Error("expected non-nil negative query")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseRegexpQuery(t *testing.T) {
	raw := map[string]interface{}{
		"regexp": map[string]interface{}{
			"title": "hel.*",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "regexp" {
		t.Errorf("expected type regexp, got %s", q.Type())
	}
	rq, ok := q.(*RegexpQuery)
	if !ok {
		t.Fatal("expected *RegexpQuery")
	}
	if rq.Field != "title" {
		t.Errorf("expected field 'title', got %q", rq.Field)
	}
	if rq.Pattern != "hel.*" {
		t.Errorf("expected pattern 'hel.*', got %q", rq.Pattern)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseRegexpQueryExpanded(t *testing.T) {
	raw := map[string]interface{}{
		"regexp": map[string]interface{}{
			"title": map[string]interface{}{
				"value": "hel.*",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	rq, ok := q.(*RegexpQuery)
	if !ok {
		t.Fatal("expected *RegexpQuery")
	}
	if rq.Pattern != "hel.*" {
		t.Errorf("expected pattern 'hel.*', got %q", rq.Pattern)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseQueryStringQuery(t *testing.T) {
	raw := map[string]interface{}{
		"query_string": map[string]interface{}{
			"query":         "hello AND world",
			"default_field": "title",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "query_string" {
		t.Errorf("expected type query_string, got %s", q.Type())
	}
	qsq, ok := q.(*QueryStringQuery)
	if !ok {
		t.Fatal("expected *QueryStringQuery")
	}
	if qsq.QueryText != "hello AND world" {
		t.Errorf("expected query 'hello AND world', got %q", qsq.QueryText)
	}
	if qsq.DefaultField != "title" {
		t.Errorf("expected default_field 'title', got %q", qsq.DefaultField)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSimpleQueryStringQuery(t *testing.T) {
	raw := map[string]interface{}{
		"simple_query_string": map[string]interface{}{
			"query":  "hello + world",
			"fields": []interface{}{"title", "body"},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "simple_query_string" {
		t.Errorf("expected type simple_query_string, got %s", q.Type())
	}
	sqq, ok := q.(*SimpleQueryStringQuery)
	if !ok {
		t.Fatal("expected *SimpleQueryStringQuery")
	}
	if sqq.QueryText != "hello + world" {
		t.Errorf("expected query 'hello + world', got %q", sqq.QueryText)
	}
	if len(sqq.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(sqq.Fields))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMatchPhrasePrefixQuery(t *testing.T) {
	raw := map[string]interface{}{
		"match_phrase_prefix": map[string]interface{}{
			"title": "hello wor",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "match_phrase_prefix" {
		t.Errorf("expected type match_phrase_prefix, got %s", q.Type())
	}
	mpq, ok := q.(*MatchPhrasePrefixQuery)
	if !ok {
		t.Fatal("expected *MatchPhrasePrefixQuery")
	}
	if mpq.Field != "title" {
		t.Errorf("expected field 'title', got %q", mpq.Field)
	}
	if mpq.QueryText != "hello wor" {
		t.Errorf("expected query 'hello wor', got %q", mpq.QueryText)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseGeoDistanceQuery(t *testing.T) {
	raw := map[string]interface{}{
		"geo_distance": map[string]interface{}{
			"distance": "10km",
			"location": map[string]interface{}{
				"lat": float64(40.73),
				"lon": float64(-73.93),
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "geo_distance" {
		t.Errorf("expected type geo_distance, got %s", q.Type())
	}
	gdq, ok := q.(*GeoDistanceQuery)
	if !ok {
		t.Fatal("expected *GeoDistanceQuery")
	}
	if gdq.Field != "location" {
		t.Errorf("expected field 'location', got %q", gdq.Field)
	}
	if gdq.Distance != "10km" {
		t.Errorf("expected distance '10km', got %q", gdq.Distance)
	}
	if gdq.Lat != 40.73 {
		t.Errorf("expected lat 40.73, got %f", gdq.Lat)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseGeoBoundingBoxQuery(t *testing.T) {
	raw := map[string]interface{}{
		"geo_bounding_box": map[string]interface{}{
			"location": map[string]interface{}{
				"top_left": map[string]interface{}{
					"lat": float64(41.0),
					"lon": float64(-74.0),
				},
				"bottom_right": map[string]interface{}{
					"lat": float64(40.0),
					"lon": float64(-73.0),
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "geo_bounding_box" {
		t.Errorf("expected type geo_bounding_box, got %s", q.Type())
	}
	gbq, ok := q.(*GeoBoundingBoxQuery)
	if !ok {
		t.Fatal("expected *GeoBoundingBoxQuery")
	}
	if gbq.Field != "location" {
		t.Errorf("expected field 'location', got %q", gbq.Field)
	}
	if gbq.TopLeftLat != 41.0 {
		t.Errorf("expected top_left lat 41.0, got %f", gbq.TopLeftLat)
	}
	if gbq.BotRightLat != 40.0 {
		t.Errorf("expected bottom_right lat 40.0, got %f", gbq.BotRightLat)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseNestedQuery(t *testing.T) {
	raw := map[string]interface{}{
		"nested": map[string]interface{}{
			"path": "comments",
			"query": map[string]interface{}{
				"match": map[string]interface{}{
					"comments.body": "hello",
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "nested" {
		t.Errorf("expected type nested, got %s", q.Type())
	}
	nq, ok := q.(*NestedQuery)
	if !ok {
		t.Fatal("expected *NestedQuery")
	}
	if nq.Path != "comments" {
		t.Errorf("expected path 'comments', got %q", nq.Path)
	}
	if nq.Query == nil {
		t.Error("expected non-nil inner query")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseFunctionScoreQuery(t *testing.T) {
	raw := map[string]interface{}{
		"function_score": map[string]interface{}{
			"query": map[string]interface{}{
				"match": map[string]interface{}{
					"title": "hello",
				},
			},
			"boost":      float64(2.0),
			"boost_mode": "multiply",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "function_score" {
		t.Errorf("expected type function_score, got %s", q.Type())
	}
	fsq, ok := q.(*FunctionScoreQuery)
	if !ok {
		t.Fatal("expected *FunctionScoreQuery")
	}
	if fsq.Boost != 2.0 {
		t.Errorf("expected boost 2.0, got %f", fsq.Boost)
	}
	if fsq.BoostMode != "multiply" {
		t.Errorf("expected boost_mode 'multiply', got %q", fsq.BoostMode)
	}
	if fsq.Query == nil {
		t.Error("expected non-nil inner query")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseGeoPolygonQuery(t *testing.T) {
	raw := map[string]interface{}{
		"geo_polygon": map[string]interface{}{
			"location": map[string]interface{}{
				"points": []interface{}{
					map[string]interface{}{"lat": 40.0, "lon": -74.0},
					map[string]interface{}{"lat": 41.0, "lon": -73.0},
					map[string]interface{}{"lat": 40.5, "lon": -72.0},
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "geo_polygon" {
		t.Errorf("expected type geo_polygon, got %s", q.Type())
	}
	gq, ok := q.(*GeoPolygonQuery)
	if !ok {
		t.Fatal("expected *GeoPolygonQuery")
	}
	if gq.Field != "location" {
		t.Errorf("expected field 'location', got %q", gq.Field)
	}
	if len(gq.Points) != 3 {
		t.Errorf("expected 3 points, got %d", len(gq.Points))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseGeoShapeQuery(t *testing.T) {
	raw := map[string]interface{}{
		"geo_shape": map[string]interface{}{
			"location": map[string]interface{}{
				"shape": map[string]interface{}{
					"type": "envelope",
					"coordinates": []interface{}{
						[]interface{}{-74.0, 41.0},
						[]interface{}{-73.0, 40.0},
					},
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "geo_shape" {
		t.Errorf("expected type geo_shape, got %s", q.Type())
	}
	gsq, ok := q.(*GeoShapeQuery)
	if !ok {
		t.Fatal("expected *GeoShapeQuery")
	}
	if gsq.Field != "location" {
		t.Errorf("expected field 'location', got %q", gsq.Field)
	}
	if gsq.ShapeType != "envelope" {
		t.Errorf("expected shape type 'envelope', got %q", gsq.ShapeType)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSpanTermQuery(t *testing.T) {
	raw := map[string]interface{}{
		"span_term": map[string]interface{}{
			"title": "hello",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "span_term" {
		t.Errorf("expected type span_term, got %s", q.Type())
	}
	stq, ok := q.(*SpanTermQuery)
	if !ok {
		t.Fatal("expected *SpanTermQuery")
	}
	if stq.Field != "title" {
		t.Errorf("expected field 'title', got %q", stq.Field)
	}
	if stq.Value != "hello" {
		t.Errorf("expected value 'hello', got %q", stq.Value)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSpanNearQuery(t *testing.T) {
	raw := map[string]interface{}{
		"span_near": map[string]interface{}{
			"clauses": []interface{}{
				map[string]interface{}{
					"span_term": map[string]interface{}{"title": "quick"},
				},
				map[string]interface{}{
					"span_term": map[string]interface{}{"title": "fox"},
				},
			},
			"slop":     float64(5),
			"in_order": true,
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "span_near" {
		t.Errorf("expected type span_near, got %s", q.Type())
	}
	snq, ok := q.(*SpanNearQuery)
	if !ok {
		t.Fatal("expected *SpanNearQuery")
	}
	if len(snq.Clauses) != 2 {
		t.Errorf("expected 2 clauses, got %d", len(snq.Clauses))
	}
	if snq.Slop != 5 {
		t.Errorf("expected slop 5, got %d", snq.Slop)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSpanOrQuery(t *testing.T) {
	raw := map[string]interface{}{
		"span_or": map[string]interface{}{
			"clauses": []interface{}{
				map[string]interface{}{
					"span_term": map[string]interface{}{"title": "quick"},
				},
				map[string]interface{}{
					"span_term": map[string]interface{}{"title": "fast"},
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "span_or" {
		t.Errorf("expected type span_or, got %s", q.Type())
	}
	soq, ok := q.(*SpanOrQuery)
	if !ok {
		t.Fatal("expected *SpanOrQuery")
	}
	if len(soq.Clauses) != 2 {
		t.Errorf("expected 2 clauses, got %d", len(soq.Clauses))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSpanNotQuery(t *testing.T) {
	raw := map[string]interface{}{
		"span_not": map[string]interface{}{
			"include": map[string]interface{}{
				"span_term": map[string]interface{}{"title": "quick"},
			},
			"exclude": map[string]interface{}{
				"span_term": map[string]interface{}{"title": "slow"},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "span_not" {
		t.Errorf("expected type span_not, got %s", q.Type())
	}
	snq, ok := q.(*SpanNotQuery)
	if !ok {
		t.Fatal("expected *SpanNotQuery")
	}
	if snq.Include == nil {
		t.Error("expected non-nil Include")
	}
	if snq.Exclude == nil {
		t.Error("expected non-nil Exclude")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseSpanFirstQuery(t *testing.T) {
	raw := map[string]interface{}{
		"span_first": map[string]interface{}{
			"match": map[string]interface{}{
				"span_term": map[string]interface{}{"title": "quick"},
			},
			"end": float64(3),
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "span_first" {
		t.Errorf("expected type span_first, got %s", q.Type())
	}
	sfq, ok := q.(*SpanFirstQuery)
	if !ok {
		t.Fatal("expected *SpanFirstQuery")
	}
	if sfq.End != 3 {
		t.Errorf("expected end 3, got %d", sfq.End)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseScriptQuery(t *testing.T) {
	raw := map[string]interface{}{
		"script": map[string]interface{}{
			"script": map[string]interface{}{
				"source": "doc['price'].value < 100",
				"lang":   "painless",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "script" {
		t.Errorf("expected type script, got %s", q.Type())
	}
	_, ok := q.(*ScriptQuery)
	if !ok {
		t.Fatal("expected *ScriptQuery")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseScriptScoreQuery(t *testing.T) {
	raw := map[string]interface{}{
		"script_score": map[string]interface{}{
			"query": map[string]interface{}{
				"match_all": map[string]interface{}{},
			},
			"script": map[string]interface{}{
				"source": "_score * 2",
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "script_score" {
		t.Errorf("expected type script_score, got %s", q.Type())
	}
	ssq, ok := q.(*ScriptScoreQuery)
	if !ok {
		t.Fatal("expected *ScriptScoreQuery")
	}
	if ssq.InnerQuery == nil {
		t.Error("expected non-nil InnerQuery")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseCombinedFieldsQuery(t *testing.T) {
	raw := map[string]interface{}{
		"combined_fields": map[string]interface{}{
			"query":  "quick fox",
			"fields": []interface{}{"title", "body"},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "combined_fields" {
		t.Errorf("expected type combined_fields, got %s", q.Type())
	}
	cfq, ok := q.(*CombinedFieldsQuery)
	if !ok {
		t.Fatal("expected *CombinedFieldsQuery")
	}
	if cfq.QueryText != "quick fox" {
		t.Errorf("expected query 'quick fox', got %q", cfq.QueryText)
	}
	if len(cfq.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(cfq.Fields))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseMoreLikeThisQuery(t *testing.T) {
	raw := map[string]interface{}{
		"more_like_this": map[string]interface{}{
			"fields": []interface{}{"title", "body"},
			"like":   "quick brown fox",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "more_like_this" {
		t.Errorf("expected type more_like_this, got %s", q.Type())
	}
	mltq, ok := q.(*MoreLikeThisQuery)
	if !ok {
		t.Fatal("expected *MoreLikeThisQuery")
	}
	if mltq.LikeText != "quick brown fox" {
		t.Errorf("expected like 'quick brown fox', got %q", mltq.LikeText)
	}
	if len(mltq.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(mltq.Fields))
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseIntervalQuery(t *testing.T) {
	raw := map[string]interface{}{
		"intervals": map[string]interface{}{
			"title": map[string]interface{}{
				"match": map[string]interface{}{
					"query": "quick fox",
				},
			},
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "intervals" {
		t.Errorf("expected type intervals, got %s", q.Type())
	}
	iq, ok := q.(*IntervalQuery)
	if !ok {
		t.Fatal("expected *IntervalQuery")
	}
	if iq.Field != "title" {
		t.Errorf("expected field 'title', got %q", iq.Field)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseWrapperQuery(t *testing.T) {
	raw := map[string]interface{}{
		"wrapper": map[string]interface{}{
			"query": "eyJ0ZXJtIjp7InVzZXIiOiJraW1jaHkifX0=",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "wrapper" {
		t.Errorf("expected type wrapper, got %s", q.Type())
	}
	_, ok := q.(*WrapperQuery)
	if !ok {
		t.Fatal("expected *WrapperQuery")
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseDistanceFeatureQuery(t *testing.T) {
	raw := map[string]interface{}{
		"distance_feature": map[string]interface{}{
			"field":  "production_date",
			"pivot":  "7d",
			"origin": "now",
		},
	}
	q, err := ParseQuery(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if q.Type() != "distance_feature" {
		t.Errorf("expected type distance_feature, got %s", q.Type())
	}
	dfq, ok := q.(*DistanceFeatureQuery)
	if !ok {
		t.Fatal("expected *DistanceFeatureQuery")
	}
	if dfq.Field != "production_date" {
		t.Errorf("expected field 'production_date', got %q", dfq.Field)
	}
	_, err = q.ToBluge()
	if err != nil {
		t.Errorf("ToBluge error: %v", err)
	}
}

func TestParseStubQueries(t *testing.T) {
	stubTypes := []string{"rank_docs", "random_sampling", "knn", "multi_term", "to_child_block_join"}
	for _, qtype := range stubTypes {
		raw := map[string]interface{}{
			qtype: map[string]interface{}{},
		}
		q, err := ParseQuery(raw)
		if err != nil {
			t.Fatalf("%s: parse error: %v", qtype, err)
		}
		if q.Type() != qtype {
			t.Errorf("%s: expected type %s, got %s", qtype, qtype, q.Type())
		}
		_, err = q.ToBluge()
		if err != nil {
			t.Errorf("%s: ToBluge error: %v", qtype, err)
		}
	}
}
