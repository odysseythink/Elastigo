package sql

import "testing"

func TestTranslateSimpleSelect(t *testing.T) {
	result, err := Translate("SELECT * FROM my_index WHERE status='active'")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Query["term"] == nil {
		t.Fatalf("expected term query, got: %v", result.Query)
	}
	termQuery := result.Query["term"].(map[string]interface{})
	statusTerm := termQuery["status"].(map[string]interface{})
	if statusTerm["value"] != "active" {
		t.Errorf("expected value 'active', got '%v'", statusTerm["value"])
	}
}

func TestTranslateWithLimit(t *testing.T) {
	result, err := Translate("SELECT * FROM my_index LIMIT 50")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Size != 50 {
		t.Errorf("expected size 50, got %d", result.Size)
	}
	if result.Query["match_all"] == nil {
		t.Errorf("expected match_all query, got: %v", result.Query)
	}
}

func TestTranslateMatchAll(t *testing.T) {
	result, err := Translate("SELECT * FROM my_index")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Query["match_all"] == nil {
		t.Errorf("expected match_all query, got: %v", result.Query)
	}
	// Default size
	if result.Size != 10 {
		t.Errorf("expected default size 10, got %d", result.Size)
	}
}

func TestTranslateLike(t *testing.T) {
	result, err := Translate("SELECT * FROM my_index WHERE name LIKE '%john%'")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Query["wildcard"] == nil {
		t.Fatalf("expected wildcard query, got: %v", result.Query)
	}
	wq := result.Query["wildcard"].(map[string]interface{})
	nameWild := wq["name"].(map[string]interface{})
	if nameWild["value"] != "*john*" {
		t.Errorf("expected wildcard '*john*', got '%v'", nameWild["value"])
	}
}

func TestTranslateUnsupportedSQL(t *testing.T) {
	_, err := Translate("DELETE FROM my_index")
	if err == nil {
		t.Error("expected error for unsupported SQL")
	}
}
