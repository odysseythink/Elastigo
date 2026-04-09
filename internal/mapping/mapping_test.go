package mapping

import (
	"testing"
)

func TestNewIndexMapping(t *testing.T) {
	m := NewIndexMapping()
	if m == nil {
		t.Fatal("NewIndexMapping returned nil")
	}
	if len(m.Fields) != 0 {
		t.Errorf("expected 0 fields, got %d", len(m.Fields))
	}
	if !m.Dynamic {
		t.Error("expected dynamic to be true by default")
	}
}

func TestAddField(t *testing.T) {
	m := NewIndexMapping()
	m.AddField("title", FieldDef{Type: FieldTypeText})
	m.AddField("count", FieldDef{Type: FieldTypeLong})

	fd, ok := m.GetField("title")
	if !ok {
		t.Fatal("field 'title' not found")
	}
	if fd.Type != FieldTypeText {
		t.Errorf("expected text, got %s", fd.Type)
	}

	fd, ok = m.GetField("count")
	if !ok {
		t.Fatal("field 'count' not found")
	}
	if fd.Type != FieldTypeLong {
		t.Errorf("expected long, got %s", fd.Type)
	}
}

func TestFromESMapping(t *testing.T) {
	raw := map[string]interface{}{
		"properties": map[string]interface{}{
			"title": map[string]interface{}{"type": "text"},
			"status": map[string]interface{}{"type": "keyword"},
			"price": map[string]interface{}{"type": "double"},
			"created_at": map[string]interface{}{"type": "date"},
		},
	}
	m, err := FromESMapping(raw)
	if err != nil {
		t.Fatalf("FromESMapping error: %v", err)
	}
	tests := []struct {
		field string
		want  FieldType
	}{
		{"title", FieldTypeText},
		{"status", FieldTypeKeyword},
		{"price", FieldTypeDouble},
		{"created_at", FieldTypeDate},
	}
	for _, tt := range tests {
		fd, ok := m.GetField(tt.field)
		if !ok {
			t.Errorf("field %q not found", tt.field)
			continue
		}
		if fd.Type != tt.want {
			t.Errorf("field %q type = %s, want %s", tt.field, fd.Type, tt.want)
		}
	}
}

func TestDynamicDetect(t *testing.T) {
	tests := []struct {
		value interface{}
		want  FieldType
	}{
		{"hello world", FieldTypeText},
		{float64(42), FieldTypeLong},
		{float64(3.14), FieldTypeDouble},
		{true, FieldTypeBoolean},
		{false, FieldTypeBoolean},
		{"2024-01-15T10:30:00Z", FieldTypeDate},
		{"2024-01-15", FieldTypeDate},
		{nil, FieldTypeKeyword},
	}
	for _, tt := range tests {
		got := DynamicDetect(tt.value)
		if got != tt.want {
			t.Errorf("DynamicDetect(%v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}

func TestToESMapping(t *testing.T) {
	m := NewIndexMapping()
	m.AddField("title", FieldDef{Type: FieldTypeText})
	m.AddField("count", FieldDef{Type: FieldTypeLong})

	raw := m.ToESMapping()
	props, ok := raw["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("expected properties map")
	}
	titleMap, ok := props["title"].(map[string]interface{})
	if !ok {
		t.Fatal("expected title map")
	}
	if titleMap["type"] != "text" {
		t.Errorf("expected text type, got %v", titleMap["type"])
	}
}
