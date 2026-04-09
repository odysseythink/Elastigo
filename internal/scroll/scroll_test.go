package scroll

import (
	"testing"
	"time"

	"github.com/odysseythink/Elastigo/internal/search"
)

func makeHits(n int) []search.Hit {
	hits := make([]search.Hit, n)
	for i := range hits {
		hits[i] = search.Hit{Index: "test", ID: string(rune('a' + i))}
	}
	return hits
}

func TestScrollStoreCreateAndGet(t *testing.T) {
	store := NewStore()
	defer store.Close()

	hits := makeHits(2)
	id := store.Create(hits, 2, time.Minute)

	ctx, ok := store.Get(id)
	if !ok {
		t.Fatal("expected to find scroll context")
	}

	batch := ctx.NextBatch()
	if len(batch) != 2 {
		t.Fatalf("expected first batch of 2, got %d", len(batch))
	}

	batch = ctx.NextBatch()
	if len(batch) != 0 {
		t.Fatalf("expected second batch of 0, got %d", len(batch))
	}
}

func TestScrollStorePagination(t *testing.T) {
	store := NewStore()
	defer store.Close()

	hits := makeHits(10)
	id := store.Create(hits, 3, time.Minute)

	ctx, ok := store.Get(id)
	if !ok {
		t.Fatal("expected to find scroll context")
	}

	expected := []int{3, 3, 3, 1, 0}
	for i, wantLen := range expected {
		batch := ctx.NextBatch()
		if len(batch) != wantLen {
			t.Fatalf("batch %d: expected %d hits, got %d", i+1, wantLen, len(batch))
		}
	}
}

func TestScrollStoreDelete(t *testing.T) {
	store := NewStore()
	defer store.Close()

	hits := makeHits(5)
	id := store.Create(hits, 5, time.Minute)

	store.Delete(id)

	_, ok := store.Get(id)
	if ok {
		t.Fatal("expected scroll context to be deleted")
	}
}

func TestScrollStoreExpiry(t *testing.T) {
	store := NewStore()
	defer store.Close()

	hits := makeHits(3)
	id := store.Create(hits, 3, 50*time.Millisecond)

	// Verify it exists before expiry.
	_, ok := store.Get(id)
	if !ok {
		t.Fatal("expected scroll context to exist before expiry")
	}

	time.Sleep(100 * time.Millisecond)
	store.Cleanup()

	_, ok = store.Get(id)
	if ok {
		t.Fatal("expected scroll context to be gone after expiry and cleanup")
	}
}
