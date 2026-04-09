package document

import (
	"strings"
	"testing"
)

func TestParseBulkRequest(t *testing.T) {
	body := `{"index":{"_index":"test","_id":"1"}}
{"title":"hello","status":"active"}
{"index":{"_index":"test","_id":"2"}}
{"title":"world","status":"inactive"}
{"delete":{"_index":"test","_id":"3"}}
`
	actions, err := ParseBulkRequest(strings.NewReader(body), "")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(actions) != 3 {
		t.Fatalf("expected 3 actions, got %d", len(actions))
	}

	if actions[0].Action != "index" {
		t.Errorf("expected action[0]='index', got %q", actions[0].Action)
	}
	if actions[0].Index != "test" {
		t.Errorf("expected index='test', got %q", actions[0].Index)
	}
	if actions[0].ID != "1" {
		t.Errorf("expected id='1', got %q", actions[0].ID)
	}
	if actions[0].Source["title"] != "hello" {
		t.Errorf("expected title='hello', got %v", actions[0].Source["title"])
	}

	if actions[2].Action != "delete" {
		t.Errorf("expected action[2]='delete', got %q", actions[2].Action)
	}
	if actions[2].Source != nil {
		t.Error("expected nil source for delete action")
	}
}

func TestParseBulkRequestWithDefaultIndex(t *testing.T) {
	body := `{"index":{"_id":"1"}}
{"title":"hello"}
{"index":{"_id":"2"}}
{"title":"world"}
`
	actions, err := ParseBulkRequest(strings.NewReader(body), "default-index")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(actions) != 2 {
		t.Fatalf("expected 2 actions, got %d", len(actions))
	}
	for i, a := range actions {
		if a.Index != "default-index" {
			t.Errorf("action[%d]: expected index='default-index', got %q", i, a.Index)
		}
	}
}

func TestParseBulkRequestCreateAction(t *testing.T) {
	body := `{"create":{"_index":"test","_id":"42"}}
{"name":"new doc","value":123}
`
	actions, err := ParseBulkRequest(strings.NewReader(body), "")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(actions))
	}
	if actions[0].Action != "create" {
		t.Errorf("expected action='create', got %q", actions[0].Action)
	}
	if actions[0].ID != "42" {
		t.Errorf("expected id='42', got %q", actions[0].ID)
	}
	if actions[0].Source["name"] != "new doc" {
		t.Errorf("expected name='new doc', got %v", actions[0].Source["name"])
	}
}
