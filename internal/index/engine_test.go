package index

import (
	"testing"

	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/mapping"
)

func setupTestEngine(t *testing.T) *BlugeEngine {
	t.Helper()
	m := mapping.NewIndexMapping()
	m.AddField("title", mapping.FieldDef{Type: mapping.FieldTypeText})
	m.AddField("status", mapping.FieldDef{Type: mapping.FieldTypeKeyword})
	m.AddField("count", mapping.FieldDef{Type: mapping.FieldTypeLong})

	engine, err := NewBlugeEngine("", m, "") // empty path = in-memory, no translog
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	t.Cleanup(func() { engine.Close() })
	return engine
}

func TestEngineIndexAndGet(t *testing.T) {
	engine := setupTestEngine(t)

	doc := document.New("doc1", "test", map[string]interface{}{
		"title":  "Hello World",
		"status": "active",
		"count":  float64(10),
	})

	result, err := engine.Index(doc)
	if err != nil {
		t.Fatalf("index error: %v", err)
	}
	if result.ID != "doc1" {
		t.Errorf("expected ID doc1, got %s", result.ID)
	}
	if result.Version != 1 {
		t.Errorf("expected version 1, got %d", result.Version)
	}

	got, err := engine.Get("doc1")
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if got == nil {
		t.Fatal("expected document, got nil")
	}
	if got.ID != "doc1" {
		t.Errorf("expected ID doc1, got %s", got.ID)
	}
	if got.Source["title"] != "Hello World" {
		t.Errorf("expected title 'Hello World', got %v", got.Source["title"])
	}
}

func TestEngineDelete(t *testing.T) {
	engine := setupTestEngine(t)

	doc := document.New("doc1", "test", map[string]interface{}{"title": "test"})
	_, err := engine.Index(doc)
	if err != nil {
		t.Fatalf("index error: %v", err)
	}

	result, err := engine.Delete("doc1")
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}
	if !result.Found {
		t.Error("expected found=true")
	}

	got, err := engine.Get("doc1")
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if got != nil {
		t.Error("expected nil after delete")
	}
}

func TestEngineDocCount(t *testing.T) {
	engine := setupTestEngine(t)

	for i := 0; i < 5; i++ {
		doc := document.New("", "test", map[string]interface{}{"title": "test"})
		_, err := engine.Index(doc)
		if err != nil {
			t.Fatalf("index error: %v", err)
		}
	}

	count, err := engine.DocCount()
	if err != nil {
		t.Fatalf("doc count error: %v", err)
	}
	if count != 5 {
		t.Errorf("expected 5 docs, got %d", count)
	}
}
