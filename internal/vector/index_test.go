package vector

import (
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	// Identical vectors → similarity = 1.0
	a := []float32{1, 2, 3}
	got := CosineSimilarity(a, a)
	if math.Abs(float64(got)-1.0) > 1e-5 {
		t.Errorf("identical vectors: want 1.0, got %v", got)
	}

	// Orthogonal vectors → similarity = 0.0
	x := []float32{1, 0}
	y := []float32{0, 1}
	got = CosineSimilarity(x, y)
	if math.Abs(float64(got)) > 1e-5 {
		t.Errorf("orthogonal vectors: want 0.0, got %v", got)
	}
}

func TestEuclideanDistance(t *testing.T) {
	// [0,0,0] → [3,4,0] should be 5.0
	a := []float32{0, 0, 0}
	b := []float32{3, 4, 0}
	got := EuclideanDistance(a, b)
	if math.Abs(float64(got)-5.0) > 1e-5 {
		t.Errorf("want 5.0, got %v", got)
	}
}

func TestDotProduct(t *testing.T) {
	// [1,2,3]·[4,5,6] = 4+10+18 = 32
	a := []float32{1, 2, 3}
	b := []float32{4, 5, 6}
	got := DotProduct(a, b)
	if math.Abs(float64(got)-32.0) > 1e-4 {
		t.Errorf("want 32, got %v", got)
	}
}

func TestVectorIndexAddAndSearch(t *testing.T) {
	vi := NewVectorIndex(3, "cosine")

	// doc1 is very similar to query
	vi.Add("doc1", []float32{1, 0, 0})
	// doc2 is somewhat similar
	vi.Add("doc2", []float32{1, 1, 0})
	// doc3 is orthogonal
	vi.Add("doc3", []float32{0, 0, 1})

	query := []float32{1, 0, 0}
	results := vi.Search(query, 2)

	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if results[0].DocID != "doc1" {
		t.Errorf("want doc1 first, got %s", results[0].DocID)
	}
	if results[1].DocID != "doc2" {
		t.Errorf("want doc2 second, got %s", results[1].DocID)
	}
}

func TestVectorIndexDelete(t *testing.T) {
	vi := NewVectorIndex(2, "cosine")
	vi.Add("a", []float32{1, 0})
	vi.Add("b", []float32{0, 1})

	vi.Delete("a")

	results := vi.Search([]float32{1, 0}, 10)
	if len(results) != 1 {
		t.Fatalf("want 1 result after delete, got %d", len(results))
	}
	if results[0].DocID != "b" {
		t.Errorf("want b, got %s", results[0].DocID)
	}
}

func TestVectorIndexUpdate(t *testing.T) {
	vi := NewVectorIndex(2, "cosine")
	vi.Add("doc1", []float32{0, 1}) // initially points in y direction
	vi.Add("doc1", []float32{1, 0}) // update to x direction

	query := []float32{1, 0}
	results := vi.Search(query, 1)
	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	if math.Abs(float64(results[0].Score)-1.0) > 1e-5 {
		t.Errorf("want score 1.0 after update, got %v", results[0].Score)
	}
}

func TestVectorIndexCount(t *testing.T) {
	vi := NewVectorIndex(2, "cosine")
	if vi.Count() != 0 {
		t.Errorf("want 0, got %d", vi.Count())
	}
	vi.Add("a", []float32{1, 0})
	vi.Add("b", []float32{0, 1})
	if vi.Count() != 2 {
		t.Errorf("want 2, got %d", vi.Count())
	}
	vi.Delete("a")
	if vi.Count() != 1 {
		t.Errorf("want 1 after delete, got %d", vi.Count())
	}
}
