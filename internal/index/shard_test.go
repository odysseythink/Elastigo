package index

import (
	"fmt"
	"testing"

	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/mapping"
)

func newTestMapping() *mapping.IndexMapping {
	return mapping.NewIndexMapping()
}

// TestShardRouting verifies that routeToShard is deterministic and returns a
// value in [0, numShards).
func TestShardRouting(t *testing.T) {
	numShards := 5
	ids := []string{"doc-1", "doc-2", "abc", "hello-world", "user:42"}

	for _, id := range ids {
		s1 := routeToShard(id, numShards)
		s2 := routeToShard(id, numShards)
		if s1 != s2 {
			t.Errorf("non-deterministic routing for %q: got %d then %d", id, s1, s2)
		}
		if s1 < 0 || s1 >= numShards {
			t.Errorf("shard index %d out of range [0, %d) for id %q", s1, numShards, id)
		}
	}
}

// TestShardRoutingDistribution verifies that 300 docs spread across 3 shards
// such that each shard receives at least 30 documents.
func TestShardRoutingDistribution(t *testing.T) {
	numShards := 3
	counts := make([]int, numShards)
	total := 300

	for i := 0; i < total; i++ {
		id := fmt.Sprintf("doc-%d", i)
		shard := routeToShard(id, numShards)
		counts[shard]++
	}

	for i, c := range counts {
		if c < 30 {
			t.Errorf("shard %d got only %d docs (expected >= 30)", i, c)
		}
	}
}

// TestShardedIndexCreateAndIndex verifies basic creation and document indexing.
func TestShardedIndexCreateAndIndex(t *testing.T) {
	m := newTestMapping()
	si, err := NewShardedIndex("test-index", "", m, 3)
	if err != nil {
		t.Fatalf("NewShardedIndex: %v", err)
	}
	defer si.Close()

	doc := &document.Document{
		ID:     "doc-1",
		Source: map[string]interface{}{"title": "hello"},
	}

	result, err := si.Index(doc)
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if result.ID != "doc-1" {
		t.Errorf("expected ID doc-1, got %s", result.ID)
	}
	if result.Result != "created" {
		t.Errorf("expected result=created, got %s", result.Result)
	}
}

// TestShardedIndexGetAndDelete indexes a document, retrieves it, deletes it,
// and verifies it is no longer present.
func TestShardedIndexGetAndDelete(t *testing.T) {
	m := newTestMapping()
	si, err := NewShardedIndex("test-index", "", m, 3)
	if err != nil {
		t.Fatalf("NewShardedIndex: %v", err)
	}
	defer si.Close()

	doc := &document.Document{
		ID:     "doc-get-delete",
		Source: map[string]interface{}{"field": "value"},
	}

	if _, err := si.Index(doc); err != nil {
		t.Fatalf("Index: %v", err)
	}

	got, err := si.Get("doc-get-delete")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got == nil {
		t.Fatal("expected document, got nil")
	}
	if got.ID != "doc-get-delete" {
		t.Errorf("expected ID doc-get-delete, got %s", got.ID)
	}

	delResult, err := si.Delete("doc-get-delete")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !delResult.Found {
		t.Error("expected Found=true on delete")
	}

	gone, err := si.Get("doc-get-delete")
	if err != nil {
		t.Fatalf("Get after delete: %v", err)
	}
	if gone != nil {
		t.Error("expected nil after delete, got a document")
	}
}

// TestShardedIndexDocCount indexes 10 documents and verifies the total count.
func TestShardedIndexDocCount(t *testing.T) {
	m := newTestMapping()
	si, err := NewShardedIndex("test-index", "", m, 3)
	if err != nil {
		t.Fatalf("NewShardedIndex: %v", err)
	}
	defer si.Close()

	for i := 0; i < 10; i++ {
		doc := &document.Document{
			ID:     fmt.Sprintf("count-doc-%d", i),
			Source: map[string]interface{}{"n": i},
		}
		if _, err := si.Index(doc); err != nil {
			t.Fatalf("Index doc %d: %v", i, err)
		}
	}

	count, err := si.DocCount()
	if err != nil {
		t.Fatalf("DocCount: %v", err)
	}
	if count != 10 {
		t.Errorf("expected DocCount=10, got %d", count)
	}
}

// TestShardedIndexUpdate indexes a document, updates it, and verifies the new value.
func TestShardedIndexUpdate(t *testing.T) {
	m := newTestMapping()
	si, err := NewShardedIndex("test-index", "", m, 3)
	if err != nil {
		t.Fatalf("NewShardedIndex: %v", err)
	}
	defer si.Close()

	doc := &document.Document{
		ID:     "doc-update",
		Source: map[string]interface{}{"status": "old"},
	}
	if _, err := si.Index(doc); err != nil {
		t.Fatalf("Index: %v", err)
	}

	updateResult, err := si.Update("doc-update", map[string]interface{}{"status": "new"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updateResult.Result != "updated" {
		t.Errorf("expected result=updated, got %s", updateResult.Result)
	}

	got, err := si.Get("doc-update")
	if err != nil {
		t.Fatalf("Get after update: %v", err)
	}
	if got == nil {
		t.Fatal("expected document after update, got nil")
	}
	if got.Source["status"] != "new" {
		t.Errorf("expected status=new, got %v", got.Source["status"])
	}
}

// TestShardedIndexShards verifies that Shards() returns the correct number of engines.
func TestShardedIndexShards(t *testing.T) {
	m := newTestMapping()

	for _, n := range []int{1, 3, 5} {
		si, err := NewShardedIndex("test-index", "", m, n)
		if err != nil {
			t.Fatalf("NewShardedIndex(numShards=%d): %v", n, err)
		}

		shards := si.Shards()
		if len(shards) != n {
			t.Errorf("numShards=%d: expected %d shards, got %d", n, n, len(shards))
		}
		if si.NumShards() != n {
			t.Errorf("NumShards() expected %d, got %d", n, si.NumShards())
		}

		si.Close()
	}
}
