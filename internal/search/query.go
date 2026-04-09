package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
)

// Query is the interface all query types implement.
type Query interface {
	ToBluge() (bluge.Query, error)
	Type() string
}

// ParseQuery dispatches a raw query map to the appropriate query type.
func ParseQuery(raw map[string]interface{}) (Query, error) {
	for queryType, value := range raw {
		switch queryType {
		case "match":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("match query must be an object")
			}
			return parseMatchQuery(body)
		case "term":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("term query must be an object")
			}
			return parseTermQuery(body)
		case "range":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("range query must be an object")
			}
			return parseRangeQuery(body)
		case "bool":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("bool query must be an object")
			}
			return parseBoolQuery(body)
		case "match_all":
			return &MatchAllQuery{}, nil
		case "match_none":
			return &MatchNoneQuery{}, nil
		case "exists":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("exists query must be an object")
			}
			return parseExistsQuery(body)
		case "ids":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("ids query must be an object")
			}
			return parseIdsQuery(body)
		case "prefix":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("prefix query must be an object")
			}
			return parsePrefixQuery(body)
		case "wildcard":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("wildcard query must be an object")
			}
			return parseWildcardQuery(body)
		case "fuzzy":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("fuzzy query must be an object")
			}
			return parseFuzzyQuery(body)
		case "match_phrase":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("match_phrase query must be an object")
			}
			return parseMatchPhraseQuery(body)
		case "multi_match":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("multi_match query must be an object")
			}
			return parseMultiMatchQuery(body)
		case "terms":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("terms query must be an object")
			}
			return parseTermsQuery(body)
		case "constant_score":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("constant_score query must be an object")
			}
			return parseConstantScoreQuery(body)
		case "dis_max":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("dis_max query must be an object")
			}
			return parseDisMaxQuery(body)
		case "boosting":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("boosting query must be an object")
			}
			return parseBoostingQuery(body)
		case "regexp":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("regexp query must be an object")
			}
			return parseRegexpQuery(body)
		case "query_string":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("query_string query must be an object")
			}
			return parseQueryStringQuery(body)
		case "simple_query_string":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("simple_query_string query must be an object")
			}
			return parseSimpleQueryStringQuery(body)
		case "match_phrase_prefix":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("match_phrase_prefix query must be an object")
			}
			return parseMatchPhrasePrefixQuery(body)
		case "geo_distance":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_distance query must be an object")
			}
			return parseGeoDistanceQuery(body)
		case "geo_bounding_box":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_bounding_box query must be an object")
			}
			return parseGeoBoundingBoxQuery(body)
		case "nested":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("nested query must be an object")
			}
			return parseNestedQuery(body)
		case "function_score":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("function_score query must be an object")
			}
			return parseFunctionScoreQuery(body)
		case "match_bool_prefix":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("match_bool_prefix query must be an object")
			}
			return parseMatchBoolPrefixQuery(body)
		case "terms_set":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("terms_set query must be an object")
			}
			return parseTermsSetQuery(body)
		case "geo_polygon":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_polygon query must be an object")
			}
			return parseGeoPolygonQuery(body)
		case "geo_shape":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_shape query must be an object")
			}
			return parseGeoShapeQuery(body)
		case "span_term":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_term query must be an object")
			}
			return parseSpanTermQuery(body)
		case "span_near":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_near query must be an object")
			}
			return parseSpanNearQuery(body)
		case "span_or":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_or query must be an object")
			}
			return parseSpanOrQuery(body)
		case "span_not":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_not query must be an object")
			}
			return parseSpanNotQuery(body)
		case "span_first":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_first query must be an object")
			}
			return parseSpanFirstQuery(body)
		case "span_containing":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_containing query must be an object")
			}
			return parseSpanContainingQuery(body)
		case "span_within":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_within query must be an object")
			}
			return parseSpanWithinQuery(body)
		case "span_multi":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("span_multi query must be an object")
			}
			return parseSpanMultiTermQuery(body)
		case "field_masking_span":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("field_masking_span query must be an object")
			}
			return parseFieldMaskingSpanQuery(body)
		case "script":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("script query must be an object")
			}
			return parseScriptQuery(body)
		case "script_score":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("script_score query must be an object")
			}
			return parseScriptScoreQuery(body)
		case "combined_fields":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("combined_fields query must be an object")
			}
			return parseCombinedFieldsQuery(body)
		case "more_like_this":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("more_like_this query must be an object")
			}
			return parseMoreLikeThisQuery(body)
		case "intervals":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("intervals query must be an object")
			}
			return parseIntervalQuery(body)
		case "wrapper":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("wrapper query must be an object")
			}
			return parseWrapperQuery(body)
		case "distance_feature":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("distance_feature query must be an object")
			}
			return parseDistanceFeatureQuery(body)
		case "rank_docs":
			return &StubQuery{TypeName: "rank_docs"}, nil
		case "random_sampling":
			return &StubQuery{TypeName: "random_sampling"}, nil
		case "knn":
			body, ok := value.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("knn query must be an object")
			}
			return parseKnnQuery(body)
		case "multi_term":
			return &StubQuery{TypeName: "multi_term"}, nil
		case "to_child_block_join":
			return &StubQuery{TypeName: "to_child_block_join"}, nil
		default:
			return nil, fmt.Errorf("unknown query type: %s", queryType)
		}
	}
	return nil, fmt.Errorf("empty query")
}
