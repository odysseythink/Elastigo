package ilm

import (
	"encoding/json"
	"testing"
)

func TestILMPutAndGet(t *testing.T) {
	svc := NewService()

	raw := []byte(`{
		"policy": {
			"phases": {
				"hot": {
					"actions": {
						"rollover": {"max_age": "7d"}
					}
				},
				"delete": {
					"min_age": "30d",
					"actions": {
						"delete": {}
					}
				}
			}
		}
	}`)

	if err := svc.Put("my-policy", raw); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	policy, ok := svc.Get("my-policy")
	if !ok {
		t.Fatal("Get: policy not found after Put")
	}
	if policy.ID != "my-policy" {
		t.Errorf("expected ID 'my-policy', got %q", policy.ID)
	}

	hotPhase, ok := policy.Phases["hot"]
	if !ok {
		t.Fatal("expected 'hot' phase to be present")
	}
	if _, ok := hotPhase.Actions["rollover"]; !ok {
		t.Error("expected 'rollover' action in hot phase")
	}

	deletePhase, ok := policy.Phases["delete"]
	if !ok {
		t.Fatal("expected 'delete' phase to be present")
	}
	if deletePhase.MinAge != "30d" {
		t.Errorf("expected min_age '30d', got %q", deletePhase.MinAge)
	}
	if _, ok := deletePhase.Actions["delete"]; !ok {
		t.Error("expected 'delete' action in delete phase")
	}
}

func TestILMPutInvalidJSON(t *testing.T) {
	svc := NewService()
	err := svc.Put("bad", []byte(`not-json`))
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestILMDelete(t *testing.T) {
	svc := NewService()

	raw := []byte(`{"policy": {"phases": {"hot": {"actions": {}}}}}`)
	if err := svc.Put("to-delete", raw); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// Verify it exists.
	if _, ok := svc.Get("to-delete"); !ok {
		t.Fatal("policy should exist before delete")
	}

	// Delete it.
	if !svc.Delete("to-delete") {
		t.Fatal("Delete should return true for existing policy")
	}

	// Verify it is gone.
	if _, ok := svc.Get("to-delete"); ok {
		t.Fatal("policy should be gone after delete")
	}

	// Deleting again should return false.
	if svc.Delete("to-delete") {
		t.Fatal("Delete should return false for missing policy")
	}
}

func TestILMList(t *testing.T) {
	svc := NewService()

	policyIDs := []string{"policy-a", "policy-b", "policy-c"}
	for _, id := range policyIDs {
		raw, _ := json.Marshal(map[string]interface{}{
			"policy": map[string]interface{}{
				"phases": map[string]interface{}{
					"hot": map[string]interface{}{"actions": map[string]interface{}{}},
				},
			},
		})
		if err := svc.Put(id, raw); err != nil {
			t.Fatalf("Put(%s) failed: %v", id, err)
		}
	}

	list := svc.List()
	if len(list) != len(policyIDs) {
		t.Errorf("expected %d policies, got %d", len(policyIDs), len(list))
	}
	for _, id := range policyIDs {
		if _, ok := list[id]; !ok {
			t.Errorf("expected policy %q in list", id)
		}
	}
}
