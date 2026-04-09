package watcher

import "testing"

func TestPut(t *testing.T) {
	svc := NewService()
	raw := map[string]interface{}{
		"trigger": map[string]interface{}{
			"schedule": map[string]interface{}{"interval": "10m"},
		},
		"input": map[string]interface{}{
			"simple": map[string]interface{}{"payload": map[string]interface{}{"hello": "world"}},
		},
		"actions": map[string]interface{}{
			"log": map[string]interface{}{"logging": map[string]interface{}{"text": "watch triggered"}},
		},
	}

	w, err := svc.Put("my_watch", raw)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if w.ID != "my_watch" {
		t.Errorf("expected ID 'my_watch', got '%s'", w.ID)
	}
	if !w.Active {
		t.Error("expected watch to be active by default")
	}
}

func TestGet(t *testing.T) {
	svc := NewService()
	_, err := svc.Put("test_watch", map[string]interface{}{})
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	w, ok := svc.Get("test_watch")
	if !ok {
		t.Fatal("expected to find watch 'test_watch'")
	}
	if w.ID != "test_watch" {
		t.Errorf("expected ID 'test_watch', got '%s'", w.ID)
	}

	_, ok = svc.Get("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent watch")
	}
}

func TestDelete(t *testing.T) {
	svc := NewService()
	svc.Put("to_delete", map[string]interface{}{})

	deleted := svc.Delete("to_delete")
	if !deleted {
		t.Error("expected Delete to return true for existing watch")
	}

	deleted = svc.Delete("to_delete")
	if deleted {
		t.Error("expected Delete to return false for already-deleted watch")
	}

	_, ok := svc.Get("to_delete")
	if ok {
		t.Error("expected watch to be gone after delete")
	}
}

func TestActivate(t *testing.T) {
	svc := NewService()
	svc.Put("my_watch", map[string]interface{}{})

	// Deactivate
	w, err := svc.Activate("my_watch", false)
	if err != nil {
		t.Fatalf("Activate failed: %v", err)
	}
	if w.Active {
		t.Error("expected watch to be inactive")
	}

	// Reactivate
	w, err = svc.Activate("my_watch", true)
	if err != nil {
		t.Fatalf("Activate failed: %v", err)
	}
	if !w.Active {
		t.Error("expected watch to be active")
	}

	// Activate nonexistent
	_, err = svc.Activate("nonexistent", true)
	if err == nil {
		t.Error("expected error for nonexistent watch")
	}
}
