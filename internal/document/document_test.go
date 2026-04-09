package document

import (
	"testing"

	"github.com/odysseythink/Elastigo/internal/mapping"
)

func TestNewDocument(t *testing.T) {
	source := map[string]interface{}{
		"title": "Hello World",
		"count": float64(42),
	}
	doc := New("doc1", "test-index", source)

	if doc.ID != "doc1" {
		t.Errorf("expected ID 'doc1', got %s", doc.ID)
	}
	if doc.Index != "test-index" {
		t.Errorf("expected Index 'test-index', got %s", doc.Index)
	}
	if doc.Source["title"] != "Hello World" {
		t.Errorf("expected title 'Hello World', got %v", doc.Source["title"])
	}
}

func TestDocumentAutoID(t *testing.T) {
	doc := New("", "test-index", map[string]interface{}{"title": "test"})
	if doc.ID == "" {
		t.Error("expected auto-generated ID")
	}
	if len(doc.ID) < 20 {
		t.Errorf("expected UUID-length ID, got length %d", len(doc.ID))
	}
}

func TestFlattenSource(t *testing.T) {
	source := map[string]interface{}{
		"name":  "test",
		"price": float64(9.99),
		"meta": map[string]interface{}{
			"author": "alice",
			"tags":   []interface{}{"go", "search"},
		},
	}

	flat := FlattenSource(source)

	tests := map[string]interface{}{
		"name":        "test",
		"price":       float64(9.99),
		"meta.author": "alice",
	}
	for k, want := range tests {
		got, ok := flat[k]
		if !ok {
			t.Errorf("missing flattened key %q", k)
			continue
		}
		if got != want {
			t.Errorf("flat[%q] = %v, want %v", k, got, want)
		}
	}
}

func TestToBlugeFields(t *testing.T) {
	source := map[string]interface{}{
		"title":  "Hello World",
		"count":  float64(42),
		"active": true,
	}
	m := mapping.NewIndexMapping()
	m.AddField("title", mapping.FieldDef{Type: mapping.FieldTypeText})
	m.AddField("count", mapping.FieldDef{Type: mapping.FieldTypeLong})
	m.AddField("active", mapping.FieldDef{Type: mapping.FieldTypeBoolean})

	doc := New("doc1", "test-index", source)
	fields := doc.ToBlugeFields(m)

	if len(fields) == 0 {
		t.Fatal("expected non-empty fields")
	}

	fieldNames := make(map[string]bool)
	for _, f := range fields {
		fieldNames[f.Name] = true
	}
	for _, name := range []string{"title", "count", "active"} {
		if !fieldNames[name] {
			t.Errorf("missing field %q in Bluge fields", name)
		}
	}
}
