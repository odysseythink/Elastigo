package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouterExactMatch(t *testing.T) {
	r := NewRouter()
	called := false
	r.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, req *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if !called {
		t.Fatal("expected handler to be called")
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestRouterParamMatch(t *testing.T) {
	r := NewRouter()
	var gotParam string
	r.HandleFunc(http.MethodGet, "/{index}", func(w http.ResponseWriter, req *http.Request) {
		gotParam = RouteParam(req, "index")
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/myindex", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	if gotParam != "myindex" {
		t.Fatalf("expected param 'myindex', got %q", gotParam)
	}
}

func TestRouterMultiParam(t *testing.T) {
	r := NewRouter()
	var idx, id string
	r.HandleFunc(http.MethodGet, "/{index}/_doc/{id}", func(w http.ResponseWriter, req *http.Request) {
		idx = RouteParam(req, "index")
		id = RouteParam(req, "id")
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/logs/_doc/abc123", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	if idx != "logs" {
		t.Fatalf("expected index 'logs', got %q", idx)
	}
	if id != "abc123" {
		t.Fatalf("expected id 'abc123', got %q", id)
	}
}

func TestRouterNotFound(t *testing.T) {
	r := NewRouter()
	r.HandleFunc(http.MethodGet, "/exists", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/notfound", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}
