package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/odysseythink/Elastigo/internal/config"
	"github.com/odysseythink/Elastigo/internal/rest"
	"github.com/odysseythink/Elastigo/internal/server"
)

// TestServer wraps a real server.Server and an httptest.Server for integration testing.
type TestServer struct {
	srv     *server.Server
	httpSrv *httptest.Server
}

// NewTestServer creates a TestServer with an in-memory (empty DataDir) configuration.
// It registers all handlers, starts an httptest.Server, and registers a cleanup
// function that closes everything when the test finishes.
func NewTestServer(t *testing.T) *TestServer {
	t.Helper()

	cfg := config.Config{
		HTTPPort:    0, // unused by httptest.Server
		DataDir:     "", // empty = in-memory bluge
		NodeName:    "test-node",
		ClusterName: "test-cluster",
	}

	srv := server.New(cfg)
	rest.RegisterClusterAPIWithConfig(srv.Router(), srv.Indices, cfg)
	rest.RegisterStubAPIs(srv.Router())
	rest.RegisterIndexAPI(srv.Router(), srv.Indices)
	rest.RegisterSearchAPI(srv.Router(), srv.Indices, srv.ScrollStore)
	rest.RegisterMSearchAPI(srv.Router(), srv.Indices, srv.ScrollStore)
	rest.RegisterMGetAPI(srv.Router(), srv.Indices)
	rest.RegisterScrollAPI(srv.Router(), srv.ScrollStore)
	rest.RegisterBulkAPI(srv.Router(), srv.Indices, srv.IngestService)
	rest.RegisterDocumentAPI(srv.Router(), srv.Indices, srv.IngestService)
	rest.RegisterCountAPI(srv.Router(), srv.Indices)
	rest.RegisterFieldCapsAPI(srv.Router(), srv.Indices)
	rest.RegisterAliasAPI(srv.Router(), srv.Indices)
	rest.RegisterReindexAPI(srv.Router(), srv.Indices)
	rest.RegisterUpdateByQueryAPI(srv.Router(), srv.Indices)
	rest.RegisterDeleteByQueryAPI(srv.Router(), srv.Indices)
	rest.RegisterTemplateAPI(srv.Router(), srv.Indices)
	rest.RegisterIngestAPI(srv.Router(), srv.IngestService)
	rest.RegisterCatAPI(srv.Router(), srv.Indices)
	rest.RegisterSnapshotAPI(srv.Router(), srv.Indices, srv.SnapshotService)
	rest.RegisterILMAPI(srv.Router(), srv.ILMService)
	rest.RegisterSecurityAPI(srv.Router(), srv.UserStore)
	rest.RegisterAnalyzeAPI(srv.Router(), srv.Indices)
	rest.RegisterWatcherAPI(srv.Router(), srv.WatcherService)
	rest.RegisterSQLAPI(srv.Router())

	httpSrv := httptest.NewServer(srv.Router())

	ts := &TestServer{
		srv:     srv,
		httpSrv: httpSrv,
	}

	t.Cleanup(func() {
		httpSrv.Close()
		srv.Indices.Close()
	})

	return ts
}

// URL returns the base URL of the test server.
func (ts *TestServer) URL() string {
	return ts.httpSrv.URL
}

// Do makes an HTTP request with a JSON body (or nil) and returns the response
// and a decoded map[string]interface{}.
func (ts *TestServer) Do(method, path string, body interface{}) (*http.Response, map[string]interface{}) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			panic(fmt.Sprintf("testutil: failed to marshal body: %v", err))
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, ts.URL()+path, bodyReader)
	if err != nil {
		panic(fmt.Sprintf("testutil: failed to create request: %v", err))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("testutil: request failed: %v", err))
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	return resp, result
}

// DoRaw makes an HTTP request with a raw string body and specified content type.
// This is useful for bulk NDJSON requests.
func (ts *TestServer) DoRaw(method, path, contentType, body string) (*http.Response, map[string]interface{}) {
	req, err := http.NewRequest(method, ts.URL()+path, strings.NewReader(body))
	if err != nil {
		panic(fmt.Sprintf("testutil: failed to create request: %v", err))
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("testutil: request failed: %v", err))
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	return resp, result
}

// AssertStatus fails the test if the response status code does not match expected.
func AssertStatus(t *testing.T, resp *http.Response, expected int) {
	t.Helper()
	if resp.StatusCode != expected {
		t.Errorf("expected status %d, got %d", expected, resp.StatusCode)
	}
}

// AssertField fails the test if the nested field at path does not equal expected.
// Path elements are dot-separated keys into the JSON map.
func AssertField(t *testing.T, result map[string]interface{}, path string, expected interface{}) {
	t.Helper()
	parts := strings.SplitN(path, ".", 2)
	v, ok := result[parts[0]]
	if !ok {
		t.Errorf("field %q not found in result %v", path, result)
		return
	}
	if len(parts) == 1 {
		// Compare by JSON round-trip to handle float64 vs int mismatches.
		gotJSON, _ := json.Marshal(v)
		wantJSON, _ := json.Marshal(expected)
		if string(gotJSON) != string(wantJSON) {
			t.Errorf("field %q: expected %v (%T), got %v (%T)", path, expected, expected, v, v)
		}
		return
	}
	nested, ok := v.(map[string]interface{})
	if !ok {
		t.Errorf("field %q: expected nested map at %q, got %T", path, parts[0], v)
		return
	}
	AssertField(t, nested, parts[1], expected)
}
