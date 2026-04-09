package agg

import (
	"testing"
)

func TestParseAvgAggregation(t *testing.T) {
	raw := map[string]interface{}{
		"avg_price": map[string]interface{}{
			"avg": map[string]interface{}{"field": "price"},
		},
	}
	aggs, err := ParseAggregations(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(aggs) != 1 {
		t.Fatalf("expected 1 agg, got %d", len(aggs))
	}
	if aggs[0].Name != "avg_price" {
		t.Errorf("wrong name: %s", aggs[0].Name)
	}
	if aggs[0].Type() != "avg" {
		t.Errorf("wrong type: %s", aggs[0].Type())
	}
}

func TestMetricsAvg(t *testing.T) {
	a := &MetricsAgg{AggType: "avg", Field: "price"}
	for _, v := range []float64{10, 20, 30} {
		a.Process(map[string]interface{}{"price": v})
	}
	r := a.Result()
	if r["value"].(float64) != 20.0 {
		t.Errorf("expected 20, got %v", r["value"])
	}
}

func TestMetricsSum(t *testing.T) {
	a := &MetricsAgg{AggType: "sum", Field: "price"}
	for _, v := range []float64{10, 20, 30} {
		a.Process(map[string]interface{}{"price": v})
	}
	if a.Result()["value"].(float64) != 60.0 {
		t.Errorf("expected 60")
	}
}

func TestMetricsMinMax(t *testing.T) {
	min := &MetricsAgg{AggType: "min", Field: "price"}
	max := &MetricsAgg{AggType: "max", Field: "price"}
	for _, v := range []float64{30, 10, 20} {
		doc := map[string]interface{}{"price": v}
		min.Process(doc)
		max.Process(doc)
	}
	if min.Result()["value"].(float64) != 10.0 {
		t.Error("min wrong")
	}
	if max.Result()["value"].(float64) != 30.0 {
		t.Error("max wrong")
	}
}

func TestMetricsValueCount(t *testing.T) {
	a := &MetricsAgg{AggType: "value_count", Field: "price"}
	for _, v := range []float64{10, 20, 30} {
		a.Process(map[string]interface{}{"price": v})
	}
	if a.Result()["value"].(int64) != 3 {
		t.Errorf("expected 3")
	}
}

func TestMetricsStats(t *testing.T) {
	a := &MetricsAgg{AggType: "stats", Field: "price"}
	for _, v := range []float64{10, 20, 30} {
		a.Process(map[string]interface{}{"price": v})
	}
	r := a.Result()
	if r["count"].(int64) != 3 {
		t.Error("count wrong")
	}
	if r["avg"].(float64) != 20.0 {
		t.Error("avg wrong")
	}
	if r["sum"].(float64) != 60.0 {
		t.Error("sum wrong")
	}
	if r["min"].(float64) != 10.0 {
		t.Error("min wrong")
	}
	if r["max"].(float64) != 30.0 {
		t.Error("max wrong")
	}
}

func TestTermsAgg(t *testing.T) {
	a := &TermsAgg{Field: "category", Size: 10, buckets: make(map[string]int64)}
	docs := []map[string]interface{}{
		{"category": "electronics"},
		{"category": "electronics"},
		{"category": "furniture"},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) != 2 {
		t.Fatalf("expected 2 buckets, got %d", len(buckets))
	}
	if buckets[0]["key"] != "electronics" {
		t.Error("first bucket should be electronics")
	}
	if buckets[0]["doc_count"].(int64) != 2 {
		t.Error("electronics count should be 2")
	}
}

func TestDateHistogramAgg(t *testing.T) {
	a := &DateHistogramAgg{Field: "created", CalendarInterval: "month", buckets: make(map[string]int64)}
	docs := []map[string]interface{}{
		{"created": "2024-01-15T10:00:00Z"},
		{"created": "2024-01-20T10:00:00Z"},
		{"created": "2024-02-10T10:00:00Z"},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) != 2 {
		t.Fatalf("expected 2 month buckets, got %d", len(buckets))
	}
}

func TestHistogramAgg(t *testing.T) {
	a, _ := parseHistogramAgg(map[string]interface{}{"field": "price", "interval": float64(10)})
	for _, v := range []float64{5, 15, 25, 8, 12} {
		a.Process(map[string]interface{}{"price": v})
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) != 3 {
		t.Errorf("expected 3 buckets, got %d", len(buckets))
	}
}

func TestFilterAgg(t *testing.T) {
	a, _ := parseFilterAgg(map[string]interface{}{})
	a.Process(map[string]interface{}{"x": float64(1)})
	a.Process(map[string]interface{}{"x": float64(2)})
	r := a.Result()
	if r["doc_count"].(int64) != 2 {
		t.Error("expected 2")
	}
}

func TestMissingAgg(t *testing.T) {
	a, _ := parseMissingAgg(map[string]interface{}{"field": "price"})
	a.Process(map[string]interface{}{"price": float64(10)})
	a.Process(map[string]interface{}{"title": "no price"})
	a.Process(map[string]interface{}{"title": "also no price"})
	r := a.Result()
	if r["doc_count"].(int64) != 2 {
		t.Errorf("expected 2 missing, got %v", r["doc_count"])
	}
}

func TestGlobalAgg(t *testing.T) {
	a, _ := parseGlobalAgg(map[string]interface{}{})
	a.Process(map[string]interface{}{"x": float64(1)})
	a.Process(map[string]interface{}{"x": float64(2)})
	r := a.Result()
	if r["doc_count"].(int64) != 2 {
		t.Error("expected 2")
	}
}

func TestRangeAgg(t *testing.T) {
	a, _ := parseRangeAgg(map[string]interface{}{
		"field": "price",
		"ranges": []interface{}{
			map[string]interface{}{"to": float64(50)},
			map[string]interface{}{"from": float64(50), "to": float64(100)},
			map[string]interface{}{"from": float64(100)},
		},
	})
	for _, v := range []float64{25, 75, 150, 30, 80} {
		a.Process(map[string]interface{}{"price": v})
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) != 3 {
		t.Errorf("expected 3 range buckets, got %d", len(buckets))
	}
}

func TestExtendedStatsAgg(t *testing.T) {
	a, _ := parseExtendedStatsAgg(map[string]interface{}{"field": "price"})
	for _, v := range []float64{10, 20, 30} {
		a.Process(map[string]interface{}{"price": v})
	}
	r := a.Result()
	if r["count"].(int64) != 3 {
		t.Error("count wrong")
	}
	if r["avg"].(float64) != 20.0 {
		t.Error("avg wrong")
	}
	stdDev := r["std_deviation"].(float64)
	if stdDev < 8.0 || stdDev > 9.0 {
		t.Errorf("std_deviation ~8.16 expected, got %f", stdDev)
	}
}

func TestPercentilesAgg(t *testing.T) {
	a, _ := parsePercentilesAgg(map[string]interface{}{"field": "latency"})
	for i := 1; i <= 100; i++ {
		a.Process(map[string]interface{}{"latency": float64(i)})
	}
	r := a.Result()
	values := r["values"].(map[string]float64)
	if p50 := values["50.0"]; p50 < 45 || p50 > 55 {
		t.Errorf("p50 ~50, got %f", p50)
	}
	if p99 := values["99.0"]; p99 < 95 {
		t.Errorf("p99 ~99, got %f", p99)
	}
}

func TestTopHitsAgg(t *testing.T) {
	a, _ := parseTopHitsAgg(map[string]interface{}{"size": float64(2)})
	a.Process(map[string]interface{}{"title": "first"})
	a.Process(map[string]interface{}{"title": "second"})
	a.Process(map[string]interface{}{"title": "third"})
	r := a.Result()
	hits := r["hits"].(map[string]interface{})
	hitList := hits["hits"].([]map[string]interface{})
	if len(hitList) != 2 {
		t.Errorf("expected 2 top hits, got %d", len(hitList))
	}
}

func TestParseMultipleAggs(t *testing.T) {
	raw := map[string]interface{}{
		"avg_price": map[string]interface{}{"avg": map[string]interface{}{"field": "price"}},
		"total":     map[string]interface{}{"sum": map[string]interface{}{"field": "price"}},
	}
	aggs, err := ParseAggregations(raw)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(aggs) != 2 {
		t.Errorf("expected 2, got %d", len(aggs))
	}
}

// ---------------------------------------------------------------------------
// Pipeline aggregation tests
// ---------------------------------------------------------------------------

func TestAvgBucketPipeline(t *testing.T) {
	a, err := parseBucketMetricPipeline("avg_bucket", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	a.SetBucketValues([]float64{10, 20, 30})
	r := a.Result()
	if r["value"].(float64) != 20.0 {
		t.Errorf("expected avg 20, got %v", r["value"])
	}
}

func TestSumBucketPipeline(t *testing.T) {
	a, _ := parseBucketMetricPipeline("sum_bucket", nil)
	a.SetBucketValues([]float64{10, 20, 30})
	r := a.Result()
	if r["value"].(float64) != 60.0 {
		t.Errorf("expected sum 60, got %v", r["value"])
	}
}

func TestMinBucketPipeline(t *testing.T) {
	a, _ := parseBucketMetricPipeline("min_bucket", nil)
	a.SetBucketValues([]float64{30, 10, 20})
	r := a.Result()
	if r["value"].(float64) != 10.0 {
		t.Errorf("expected min 10, got %v", r["value"])
	}
}

func TestMaxBucketPipeline(t *testing.T) {
	a, _ := parseBucketMetricPipeline("max_bucket", nil)
	a.SetBucketValues([]float64{10, 30, 20})
	r := a.Result()
	if r["value"].(float64) != 30.0 {
		t.Errorf("expected max 30, got %v", r["value"])
	}
}

func TestCumulativeSumPipeline(t *testing.T) {
	a, err := parseCumulativeSumPipeline(nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	a.SetBucketValues([]float64{10, 20, 30})
	r := a.Result()
	vals := r["values"].([]float64)
	expected := []float64{10, 30, 60}
	for i, v := range expected {
		if vals[i] != v {
			t.Errorf("cumsum[%d]: expected %f got %f", i, v, vals[i])
		}
	}
}

func TestSerialDiffPipeline(t *testing.T) {
	a, err := parseSerialDiffPipeline(map[string]interface{}{"lag": float64(1)})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	a.SetBucketValues([]float64{10, 20, 30, 25})
	r := a.Result()
	vals := r["values"].([]interface{})
	if vals[0] != nil {
		t.Errorf("expected nil at index 0, got %v", vals[0])
	}
	checks := []float64{10, 10, -5}
	for i, expected := range checks {
		got, ok := vals[i+1].(float64)
		if !ok {
			t.Errorf("index %d: not float64", i+1)
			continue
		}
		if got != expected {
			t.Errorf("serial_diff[%d]: expected %f got %f", i+1, expected, got)
		}
	}
}

// ---------------------------------------------------------------------------
// Date range agg test
// ---------------------------------------------------------------------------

func TestDateRangeAgg(t *testing.T) {
	a, err := parseDateRangeAgg(map[string]interface{}{
		"field": "created",
		"ranges": []interface{}{
			map[string]interface{}{"to": "2024-06-01"},
			map[string]interface{}{"from": "2024-06-01"},
		},
	})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	docs := []map[string]interface{}{
		{"created": "2024-01-15"},
		{"created": "2024-05-20"},
		{"created": "2024-07-10"},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) != 2 {
		t.Fatalf("expected 2 buckets, got %d", len(buckets))
	}
	if buckets[0]["doc_count"].(int64) != 2 {
		t.Errorf("first bucket should have 2 docs, got %v", buckets[0]["doc_count"])
	}
	if buckets[1]["doc_count"].(int64) != 1 {
		t.Errorf("second bucket should have 1 doc, got %v", buckets[1]["doc_count"])
	}
}

// ---------------------------------------------------------------------------
// Geo agg tests
// ---------------------------------------------------------------------------

func TestGeoBoundsAgg(t *testing.T) {
	a, err := parseGeoBoundsAgg(map[string]interface{}{"field": "location"})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	docs := []map[string]interface{}{
		{"location": map[string]interface{}{"lat": float64(10), "lon": float64(20)}},
		{"location": map[string]interface{}{"lat": float64(30), "lon": float64(5)}},
		{"location": map[string]interface{}{"lat": float64(20), "lon": float64(40)}},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	bounds := r["bounds"].(map[string]interface{})
	topLeft := bounds["top_left"].(map[string]interface{})
	bottomRight := bounds["bottom_right"].(map[string]interface{})
	if topLeft["lat"].(float64) != 30 {
		t.Errorf("top_left lat should be 30, got %v", topLeft["lat"])
	}
	if topLeft["lon"].(float64) != 5 {
		t.Errorf("top_left lon should be 5, got %v", topLeft["lon"])
	}
	if bottomRight["lat"].(float64) != 10 {
		t.Errorf("bottom_right lat should be 10, got %v", bottomRight["lat"])
	}
	if bottomRight["lon"].(float64) != 40 {
		t.Errorf("bottom_right lon should be 40, got %v", bottomRight["lon"])
	}
}

func TestGeoCentroidAgg(t *testing.T) {
	a, err := parseGeoCentroidAgg(map[string]interface{}{"field": "location"})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	docs := []map[string]interface{}{
		{"location": map[string]interface{}{"lat": float64(10), "lon": float64(20)}},
		{"location": map[string]interface{}{"lat": float64(20), "lon": float64(40)}},
		{"location": map[string]interface{}{"lat": float64(30), "lon": float64(60)}},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	loc := r["location"].(map[string]interface{})
	if loc["lat"].(float64) != 20 {
		t.Errorf("centroid lat should be 20, got %v", loc["lat"])
	}
	if loc["lon"].(float64) != 40 {
		t.Errorf("centroid lon should be 40, got %v", loc["lon"])
	}
	if r["count"].(int64) != 3 {
		t.Errorf("count should be 3, got %v", r["count"])
	}
}

// ---------------------------------------------------------------------------
// Significance agg tests
// ---------------------------------------------------------------------------

func TestSignificantTermsAgg(t *testing.T) {
	a, err := parseSignificantTermsAgg(map[string]interface{}{"field": "tag", "size": float64(5)})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	docs := []map[string]interface{}{
		{"tag": "go"},
		{"tag": "go"},
		{"tag": "go"},
		{"tag": "java"},
		{"tag": "java"},
		{"tag": "rust"},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	if len(buckets) == 0 {
		t.Fatal("expected buckets")
	}
	// First bucket should be the most frequent term "go"
	if buckets[0]["key"] != "go" {
		t.Errorf("first bucket should be 'go', got %v", buckets[0]["key"])
	}
	// Check that score and bg_count fields exist
	if _, ok := buckets[0]["score"]; !ok {
		t.Error("expected 'score' field in significant_terms result")
	}
	if _, ok := buckets[0]["bg_count"]; !ok {
		t.Error("expected 'bg_count' field in significant_terms result")
	}
}

func TestRareTermsAgg(t *testing.T) {
	a, err := parseRareTermsAgg(map[string]interface{}{
		"field":         "tag",
		"max_doc_count": float64(1),
	})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	docs := []map[string]interface{}{
		{"tag": "go"},
		{"tag": "go"},
		{"tag": "go"},
		{"tag": "java"},
		{"tag": "rust"},
	}
	for _, d := range docs {
		a.Process(d)
	}
	r := a.Result()
	buckets := r["buckets"].([]map[string]interface{})
	// "go" has count 3, should NOT appear; "java" and "rust" have count 1
	if len(buckets) != 2 {
		t.Errorf("expected 2 rare buckets (java, rust), got %d", len(buckets))
	}
	for _, b := range buckets {
		if b["doc_count"].(int64) > 1 {
			t.Errorf("rare_terms bucket count %v exceeds max_doc_count 1", b["doc_count"])
		}
	}
}

// ---------------------------------------------------------------------------
// PercentileRanksAgg test
// ---------------------------------------------------------------------------

func TestPercentileRanksAgg(t *testing.T) {
	a, err := parsePercentileRanksAgg(map[string]interface{}{
		"field":  "latency",
		"values": []interface{}{float64(50), float64(75)},
	})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	// Feed values 1..100
	for i := 1; i <= 100; i++ {
		a.Process(map[string]interface{}{"latency": float64(i)})
	}
	r := a.Result()
	values := r["values"].(map[string]float64)
	// Exactly 50 values <= 50 out of 100 → 50%
	if v := values["50.0"]; v != 50.0 {
		t.Errorf("percentile rank for 50 should be 50%%, got %f", v)
	}
	// Exactly 75 values <= 75 out of 100 → 75%
	if v := values["75.0"]; v != 75.0 {
		t.Errorf("percentile rank for 75 should be 75%%, got %f", v)
	}
}

// ---------------------------------------------------------------------------
// NestedAgg test
// ---------------------------------------------------------------------------

func TestNestedAgg(t *testing.T) {
	a, err := parseNestedAgg(map[string]interface{}{"path": "items"})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	a.Process(map[string]interface{}{"items.name": "widget"})
	a.Process(map[string]interface{}{"items.name": "gadget"})
	a.Process(map[string]interface{}{"items.name": "gizmo"})
	r := a.Result()
	if r["doc_count"].(int64) != 3 {
		t.Errorf("expected doc_count 3, got %v", r["doc_count"])
	}
}
