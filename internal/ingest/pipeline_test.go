package ingest

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Individual processor tests
// ---------------------------------------------------------------------------

func TestSetProcessor(t *testing.T) {
	p := &SetProcessor{Field: "status", Value: "active"}
	doc := map[string]interface{}{"name": "alice"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["status"] != "active" {
		t.Errorf("expected doc[status]=%q, got %v", "active", doc["status"])
	}
}

func TestRemoveProcessor(t *testing.T) {
	p := &RemoveProcessor{Field: "secret"}
	doc := map[string]interface{}{"name": "alice", "secret": "password"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := doc["secret"]; ok {
		t.Error("expected 'secret' to be removed")
	}
}

func TestRenameProcessor(t *testing.T) {
	p := &RenameProcessor{Field: "old_name", TargetField: "new_name"}
	doc := map[string]interface{}{"old_name": "alice"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := doc["old_name"]; ok {
		t.Error("expected 'old_name' to be removed")
	}
	if doc["new_name"] != "alice" {
		t.Errorf("expected doc[new_name]=%q, got %v", "alice", doc["new_name"])
	}
}

func TestRenameProcessorMissingField(t *testing.T) {
	p := &RenameProcessor{Field: "nonexistent", TargetField: "other"}
	doc := map[string]interface{}{}
	if err := p.Execute(doc); err == nil {
		t.Error("expected error for missing field")
	}
}

func TestLowercaseProcessor(t *testing.T) {
	p := &LowercaseProcessor{Field: "name"}
	doc := map[string]interface{}{"name": "ALICE"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["name"] != "alice" {
		t.Errorf("expected 'alice', got %v", doc["name"])
	}
}

func TestUppercaseProcessor(t *testing.T) {
	p := &UppercaseProcessor{Field: "name"}
	doc := map[string]interface{}{"name": "alice"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["name"] != "ALICE" {
		t.Errorf("expected 'ALICE', got %v", doc["name"])
	}
}

func TestTrimProcessor(t *testing.T) {
	p := &TrimProcessor{Field: "name"}
	doc := map[string]interface{}{"name": "  alice  "}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["name"] != "alice" {
		t.Errorf("expected 'alice', got %v", doc["name"])
	}
}

func TestConvertProcessor(t *testing.T) {
	tests := []struct {
		name       string
		targetType string
		input      interface{}
		want       interface{}
	}{
		{"integer", "integer", "42", float64(42)},
		{"long", "long", "99", float64(99)},
		{"float", "float", "3.14", float64(3.14)},
		{"double", "double", "2.718", float64(2.718)},
		{"string", "string", 123, "123"},
		{"boolean true", "boolean", "true", true},
		{"boolean false", "boolean", "false", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := &ConvertProcessor{Field: "val", TargetType: tc.targetType}
			doc := map[string]interface{}{"val": tc.input}
			if err := p.Execute(doc); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if doc["val"] != tc.want {
				t.Errorf("expected %v (%T), got %v (%T)", tc.want, tc.want, doc["val"], doc["val"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Pipeline execution test
// ---------------------------------------------------------------------------

func TestPipelineExecution(t *testing.T) {
	pipeline := &Pipeline{
		ID: "test-pipeline",
		Processors: []Processor{
			&SetProcessor{Field: "env", Value: "production"},
			&LowercaseProcessor{Field: "name"},
		},
	}

	doc := map[string]interface{}{"name": "ALICE"}
	if err := pipeline.Execute(doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["env"] != "production" {
		t.Errorf("expected env=production, got %v", doc["env"])
	}
	if doc["name"] != "alice" {
		t.Errorf("expected name=alice, got %v", doc["name"])
	}
}

// ---------------------------------------------------------------------------
// ParsePipeline test
// ---------------------------------------------------------------------------

func TestParsePipeline(t *testing.T) {
	raw := map[string]interface{}{
		"description": "my pipeline",
		"processors": []interface{}{
			map[string]interface{}{
				"set": map[string]interface{}{
					"field": "status",
					"value": "active",
				},
			},
			map[string]interface{}{
				"lowercase": map[string]interface{}{
					"field": "name",
				},
			},
		},
	}

	p, err := ParsePipeline("my-pipeline", raw)
	if err != nil {
		t.Fatalf("ParsePipeline error: %v", err)
	}
	if p.ID != "my-pipeline" {
		t.Errorf("expected id=my-pipeline, got %q", p.ID)
	}
	if p.Description != "my pipeline" {
		t.Errorf("expected description, got %q", p.Description)
	}
	if len(p.Processors) != 2 {
		t.Fatalf("expected 2 processors, got %d", len(p.Processors))
	}
	if p.Processors[0].Type() != "set" {
		t.Errorf("expected processor[0] type=set, got %q", p.Processors[0].Type())
	}
	if p.Processors[1].Type() != "lowercase" {
		t.Errorf("expected processor[1] type=lowercase, got %q", p.Processors[1].Type())
	}

	// Execute to verify correctness end-to-end.
	doc := map[string]interface{}{"name": "WORLD"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("unexpected error executing parsed pipeline: %v", err)
	}
	if doc["status"] != "active" {
		t.Errorf("expected status=active, got %v", doc["status"])
	}
	if doc["name"] != "world" {
		t.Errorf("expected name=world, got %v", doc["name"])
	}
}

// ---------------------------------------------------------------------------
// Service test
// ---------------------------------------------------------------------------

func TestPipelineService(t *testing.T) {
	svc := NewService()

	raw := map[string]interface{}{
		"description": "my pipeline",
		"processors": []interface{}{
			map[string]interface{}{
				"set": map[string]interface{}{
					"field": "processed",
					"value": true,
				},
			},
		},
	}

	// Put
	if err := svc.Put("pipe1", raw); err != nil {
		t.Fatalf("Put error: %v", err)
	}

	// Get
	p, ok := svc.Get("pipe1")
	if !ok {
		t.Fatal("expected to find pipe1")
	}
	if p.ID != "pipe1" {
		t.Errorf("expected id=pipe1, got %q", p.ID)
	}

	// Execute
	doc := map[string]interface{}{"name": "test"}
	if err := p.Execute(doc); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	if doc["processed"] != true {
		t.Errorf("expected processed=true, got %v", doc["processed"])
	}

	// List
	all := svc.List()
	if len(all) != 1 {
		t.Errorf("expected 1 pipeline, got %d", len(all))
	}

	// Delete
	if !svc.Delete("pipe1") {
		t.Error("expected Delete to return true")
	}
	if _, ok := svc.Get("pipe1"); ok {
		t.Error("expected pipeline to be gone after delete")
	}
	if svc.Delete("pipe1") {
		t.Error("expected Delete to return false for missing pipeline")
	}
}
