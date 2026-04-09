package index

import (
	"testing"

	"github.com/odysseythink/Elastigo/internal/mapping"
)

func TestIndicesServiceCreateAndGet(t *testing.T) {
	svc := NewIndicesService("")
	m := mapping.NewIndexMapping()
	m.AddField("title", mapping.FieldDef{Type: mapping.FieldTypeText})
	err := svc.Create("test-index", m)
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	engine, ok := svc.Get("test-index")
	if !ok {
		t.Fatal("index not found")
	}
	if engine == nil {
		t.Fatal("engine is nil")
	}
	svc.Close()
}

func TestIndicesServiceCreateDuplicate(t *testing.T) {
	svc := NewIndicesService("")
	err := svc.Create("test-index", mapping.NewIndexMapping())
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	err = svc.Create("test-index", mapping.NewIndexMapping())
	if err == nil {
		t.Fatal("expected error on duplicate create")
	}
	svc.Close()
}

func TestIndicesServiceDelete(t *testing.T) {
	svc := NewIndicesService("")
	err := svc.Create("test-index", mapping.NewIndexMapping())
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	err = svc.Delete("test-index")
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}
	_, ok := svc.Get("test-index")
	if ok {
		t.Fatal("index should not exist after delete")
	}
	svc.Close()
}

func TestIndicesServiceList(t *testing.T) {
	svc := NewIndicesService("")
	for _, name := range []string{"idx-a", "idx-b", "idx-c"} {
		err := svc.Create(name, mapping.NewIndexMapping())
		if err != nil {
			t.Fatalf("create error: %v", err)
		}
	}
	names := svc.List()
	if len(names) != 3 {
		t.Errorf("expected 3 indices, got %d", len(names))
	}
	svc.Close()
}

func TestIndicesServiceExists(t *testing.T) {
	svc := NewIndicesService("")
	svc.Create("test-index", mapping.NewIndexMapping())
	if !svc.Exists("test-index") {
		t.Error("expected index to exist")
	}
	if svc.Exists("nonexistent") {
		t.Error("expected index to not exist")
	}
	svc.Close()
}
