package agg

import "fmt"

type Aggregation interface {
	Type() string
	Process(doc map[string]interface{})
	Result() map[string]interface{}
}

type NamedAgg struct {
	Name string
	Aggregation
}

func ParseAggregations(raw map[string]interface{}) ([]NamedAgg, error) {
	var result []NamedAgg
	for name, aggBody := range raw {
		aggMap, ok := aggBody.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("aggregation %q must be an object", name)
		}
		agg, err := parseOneAgg(aggMap)
		if err != nil {
			return nil, fmt.Errorf("aggregation %q: %w", name, err)
		}
		result = append(result, NamedAgg{Name: name, Aggregation: agg})
	}
	return result, nil
}

func parseOneAgg(body map[string]interface{}) (Aggregation, error) {
	metricsTypes := map[string]bool{
		"avg": true, "sum": true, "min": true, "max": true,
		"value_count": true, "cardinality": true, "stats": true,
	}
	for aggType, params := range body {
		if aggType == "aggs" || aggType == "aggregations" {
			continue
		}
		paramsMap, ok := params.(map[string]interface{})
		if !ok {
			continue
		}
		if metricsTypes[aggType] {
			field, _ := paramsMap["field"].(string)
			if field == "" {
				return nil, fmt.Errorf("%s aggregation requires 'field'", aggType)
			}
			return &MetricsAgg{AggType: aggType, Field: field}, nil
		}
		if aggType == "terms" {
			return parseTermsAgg(paramsMap)
		}
		if aggType == "date_histogram" {
			return parseDateHistogramAgg(paramsMap)
		}
		if aggType == "histogram" {
			return parseHistogramAgg(paramsMap)
		}
		if aggType == "filter" {
			return parseFilterAgg(paramsMap)
		}
		if aggType == "filters" {
			return parseFiltersAgg(paramsMap)
		}
		if aggType == "range" {
			return parseRangeAgg(paramsMap)
		}
		if aggType == "missing" {
			return parseMissingAgg(paramsMap)
		}
		if aggType == "global" {
			return parseGlobalAgg(paramsMap)
		}
		if aggType == "extended_stats" {
			return parseExtendedStatsAgg(paramsMap)
		}
		if aggType == "percentiles" {
			return parsePercentilesAgg(paramsMap)
		}
		if aggType == "top_hits" {
			return parseTopHitsAgg(paramsMap)
		}
		if aggType == "composite" {
			return parseCompositeAgg(paramsMap)
		}
		if aggType == "sampler" {
			return parseSamplerAgg(paramsMap)
		}
		if aggType == "weighted_avg" {
			return parseWeightedAvgAgg(paramsMap)
		}
		if aggType == "median_absolute_deviation" {
			return parseMedianAbsoluteDeviationAgg(paramsMap)
		}
		// Pipeline aggregations
		switch aggType {
		case "avg_bucket", "sum_bucket", "min_bucket", "max_bucket",
			"stats_bucket", "extended_stats_bucket", "percentiles_bucket":
			return parseBucketMetricPipeline(aggType, paramsMap)
		case "cumulative_sum":
			return parseCumulativeSumPipeline(paramsMap)
		case "serial_diff":
			return parseSerialDiffPipeline(paramsMap)
		case "bucket_script":
			return parseBucketScriptPipeline(paramsMap)
		}
		// Bucket aggregations
		switch aggType {
		case "date_range":
			return parseDateRangeAgg(paramsMap)
		case "ip_range":
			return parseIpRangeAgg(paramsMap)
		case "geo_distance":
			return parseGeoDistanceAggregation(paramsMap)
		case "geohash_grid":
			return parseGeoHashGridAgg(paramsMap)
		case "geotile_grid":
			return parseGeoTileGridAgg(paramsMap)
		case "nested":
			return parseNestedAgg(paramsMap)
		case "reverse_nested":
			return parseReverseNestedAgg(paramsMap)
		case "significant_terms":
			return parseSignificantTermsAgg(paramsMap)
		case "rare_terms":
			return parseRareTermsAgg(paramsMap)
		case "variable_width_histogram":
			return parseVariableWidthHistogramAgg(paramsMap)
		}
		// Metric aggregations
		switch aggType {
		case "geo_bounds":
			return parseGeoBoundsAgg(paramsMap)
		case "geo_centroid":
			return parseGeoCentroidAgg(paramsMap)
		case "percentile_ranks":
			return parsePercentileRanksAgg(paramsMap)
		case "scripted_metric":
			return parseScriptedMetricAgg(paramsMap)
		}
		return nil, fmt.Errorf("unsupported aggregation type: %q", aggType)
	}
	return nil, fmt.Errorf("no recognized aggregation type found")
}
