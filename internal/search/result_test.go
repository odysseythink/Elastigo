package search

import (
	"encoding/json"
	"testing"
)

func TestNewSearchResult(t *testing.T) {
	score := 1.5
	hits := []Hit{
		{
			Index:  "test-index",
			ID:     "doc1",
			Score:  &score,
			Source: map[string]interface{}{"title": "hello"},
		},
	}
	result := NewSearchResult(10, hits, 1)

	if result.Took != 10 {
		t.Errorf("expected took=10, got %d", result.Took)
	}
	if result.TimedOut {
		t.Error("expected timed_out=false")
	}
	if result.Shards.Total != 1 {
		t.Errorf("expected shards.total=1, got %d", result.Shards.Total)
	}
	if result.Shards.Successful != 1 {
		t.Errorf("expected shards.successful=1, got %d", result.Shards.Successful)
	}
	if result.Hits.Total.Value != 1 {
		t.Errorf("expected hits.total.value=1, got %d", result.Hits.Total.Value)
	}
	if result.Hits.Total.Relation != "eq" {
		t.Errorf("expected hits.total.relation=eq, got %q", result.Hits.Total.Relation)
	}
	if result.Hits.MaxScore == nil || *result.Hits.MaxScore != score {
		t.Errorf("expected max_score=%v", score)
	}
	if len(result.Hits.Hits) != 1 {
		t.Errorf("expected 1 hit, got %d", len(result.Hits.Hits))
	}
}

func TestSearchResultJSONMarshaling(t *testing.T) {
	score := 1.0
	hits := []Hit{
		{
			Index:  "my-index",
			ID:     "abc",
			Score:  &score,
			Source: map[string]interface{}{"field": "value"},
		},
	}
	result := NewSearchResult(5, hits, 1)

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if _, ok := out["took"]; !ok {
		t.Error("expected 'took' field in JSON")
	}
	if _, ok := out["timed_out"]; !ok {
		t.Error("expected 'timed_out' field in JSON")
	}
	if _, ok := out["_shards"]; !ok {
		t.Error("expected '_shards' field in JSON")
	}
	if _, ok := out["hits"]; !ok {
		t.Error("expected 'hits' field in JSON")
	}

	hitsObj, ok := out["hits"].(map[string]interface{})
	if !ok {
		t.Fatal("hits must be an object")
	}
	if _, ok := hitsObj["total"]; !ok {
		t.Error("expected hits.total")
	}
	if _, ok := hitsObj["hits"]; !ok {
		t.Error("expected hits.hits")
	}
}

func TestNewSearchResultEmpty(t *testing.T) {
	result := NewSearchResult(0, []Hit{}, 0)
	if result.Hits.MaxScore != nil {
		t.Error("expected nil max_score for empty hits")
	}
	if result.Hits.Total.Value != 0 {
		t.Errorf("expected total=0, got %d", result.Hits.Total.Value)
	}
}
