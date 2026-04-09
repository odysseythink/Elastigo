package script

import "testing"

func TestEvalFieldAccess(t *testing.T) {
	doc := map[string]interface{}{"price": float64(100)}
	result, err := Eval("doc['price'].value", doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != float64(100) {
		t.Errorf("expected 100, got %v", result)
	}
}

func TestEvalArithmetic(t *testing.T) {
	doc := map[string]interface{}{"price": float64(100), "quantity": float64(5)}
	tests := []struct {
		expr string
		want float64
	}{
		{"doc['price'].value * 2", 200},
		{"doc['price'].value + doc['quantity'].value", 105},
		{"doc['price'].value - 10", 90},
		{"doc['price'].value / 4", 25},
	}
	for _, tt := range tests {
		r, err := Eval(tt.expr, doc, nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.expr, err)
		}
		if r != tt.want {
			t.Errorf("%s = %v, want %v", tt.expr, r, tt.want)
		}
	}
}

func TestEvalComparison(t *testing.T) {
	doc := map[string]interface{}{"price": float64(100), "status": "active"}
	tests := []struct {
		expr string
		want bool
	}{
		{"doc['price'].value > 50", true},
		{"doc['price'].value < 50", false},
		{"doc['price'].value >= 100", true},
		{"doc['price'].value == 100", true},
		{"doc['status'].value == 'active'", true},
	}
	for _, tt := range tests {
		r, err := Eval(tt.expr, doc, nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.expr, err)
		}
		if r != tt.want {
			t.Errorf("%s = %v, want %v", tt.expr, r, tt.want)
		}
	}
}

func TestEvalWithParams(t *testing.T) {
	doc := map[string]interface{}{"price": float64(100)}
	params := map[string]interface{}{"factor": float64(1.5)}
	r, err := Eval("doc['price'].value * params.factor", doc, params)
	if err != nil {
		t.Fatal(err)
	}
	if r != float64(150) {
		t.Errorf("expected 150, got %v", r)
	}
}

func TestEvalBooleanLogic(t *testing.T) {
	doc := map[string]interface{}{"price": float64(100), "active": true}
	r, err := Eval("doc['price'].value > 50 && doc['active'].value == true", doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r != true {
		t.Errorf("expected true")
	}
}

func TestEvalLiterals(t *testing.T) {
	r, _ := Eval("42", nil, nil)
	if r != float64(42) {
		t.Errorf("expected 42")
	}
	r, _ = Eval("true", nil, nil)
	if r != true {
		t.Errorf("expected true")
	}
}

func TestEvalMissingField(t *testing.T) {
	// Should not crash on missing fields
	r, _ := Eval("doc['missing'].value", map[string]interface{}{}, nil)
	_ = r // nil or zero is fine
}
