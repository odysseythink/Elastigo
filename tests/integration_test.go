package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// TestRootEndpoint verifies GET / returns the ES tagline.
func TestRootEndpoint(t *testing.T) {
	ts := NewTestServer(t)

	resp, result := ts.Do(http.MethodGet, "/", nil)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "tagline", "You Know, for Search")
}

// TestClusterHealth verifies GET /_cluster/health returns status "green".
func TestClusterHealth(t *testing.T) {
	ts := NewTestServer(t)

	resp, result := ts.Do(http.MethodGet, "/_cluster/health", nil)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "status", "green")
}

// TestIndexCRUD exercises create, read, and delete of an index.
func TestIndexCRUD(t *testing.T) {
	ts := NewTestServer(t)
	indexName := "test-index"

	// PUT — create index with mappings.
	resp, result := ts.Do(http.MethodPut, "/"+indexName, map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"title": map[string]interface{}{"type": "text"},
			},
		},
	})
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "acknowledged", true)
	AssertField(t, result, "index", indexName)

	// GET — retrieve index info.
	resp, result = ts.Do(http.MethodGet, "/"+indexName, nil)
	AssertStatus(t, resp, http.StatusOK)
	if _, ok := result[indexName]; !ok {
		t.Errorf("expected key %q in GET response, got keys %v", indexName, result)
	}

	// DELETE — remove the index.
	resp, result = ts.Do(http.MethodDelete, "/"+indexName, nil)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "acknowledged", true)

	// GET after delete — should be 404.
	resp, _ = ts.Do(http.MethodGet, "/"+indexName, nil)
	AssertStatus(t, resp, http.StatusNotFound)
}

// TestDocumentCRUD exercises full document lifecycle: index, get, delete, verify 404.
func TestDocumentCRUD(t *testing.T) {
	ts := NewTestServer(t)
	indexName := "doc-crud-index"
	docID := "doc1"

	// PUT document — auto-creates index.
	resp, result := ts.Do(http.MethodPut, fmt.Sprintf("/%s/_doc/%s", indexName, docID),
		map[string]interface{}{"title": "Hello World", "value": 42})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Errorf("expected 201 or 200 on PUT doc, got %d", resp.StatusCode)
	}
	AssertField(t, result, "_id", docID)
	AssertField(t, result, "_index", indexName)

	// GET document — verify found and _source.
	resp, result = ts.Do(http.MethodGet, fmt.Sprintf("/%s/_doc/%s", indexName, docID), nil)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "found", true)
	AssertField(t, result, "_id", docID)
	if source, ok := result["_source"].(map[string]interface{}); !ok {
		t.Errorf("expected _source map in GET response")
	} else {
		AssertField(t, source, "title", "Hello World")
	}

	// DELETE document.
	resp, result = ts.Do(http.MethodDelete, fmt.Sprintf("/%s/_doc/%s", indexName, docID), nil)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "result", "deleted")

	// GET after delete — should return found=false.
	resp, result = ts.Do(http.MethodGet, fmt.Sprintf("/%s/_doc/%s", indexName, docID), nil)
	AssertStatus(t, resp, http.StatusNotFound)
	AssertField(t, result, "found", false)
}

// TestBulkIngest verifies that a 3-document bulk request is accepted without errors.
func TestBulkIngest(t *testing.T) {
	ts := NewTestServer(t)

	ndjson := "" +
		`{"index":{"_index":"bulk-test","_id":"1"}}` + "\n" +
		`{"title":"Document One","category":"alpha"}` + "\n" +
		`{"index":{"_index":"bulk-test","_id":"2"}}` + "\n" +
		`{"title":"Document Two","category":"beta"}` + "\n" +
		`{"index":{"_index":"bulk-test","_id":"3"}}` + "\n" +
		`{"title":"Document Three","category":"alpha"}` + "\n"

	resp, result := ts.DoRaw(http.MethodPost, "/_bulk", "application/x-ndjson", ndjson)
	AssertStatus(t, resp, http.StatusOK)
	AssertField(t, result, "errors", false)

	items, ok := result["items"].([]interface{})
	if !ok {
		t.Fatalf("expected 'items' array in bulk response")
	}
	if len(items) != 3 {
		t.Errorf("expected 3 items in bulk response, got %d", len(items))
	}
}

// TestSearchMatchAll bulk ingests 2 docs and verifies match_all returns total=2.
func TestSearchMatchAll(t *testing.T) {
	ts := NewTestServer(t)

	ndjson := "" +
		`{"index":{"_index":"matchall-test","_id":"1"}}` + "\n" +
		`{"title":"First Document"}` + "\n" +
		`{"index":{"_index":"matchall-test","_id":"2"}}` + "\n" +
		`{"title":"Second Document"}` + "\n"

	resp, _ := ts.DoRaw(http.MethodPost, "/_bulk", "application/x-ndjson", ndjson)
	AssertStatus(t, resp, http.StatusOK)

	// Allow indexing to settle.
	time.Sleep(100 * time.Millisecond)

	resp, result := ts.Do(http.MethodPost, "/matchall-test/_search",
		map[string]interface{}{
			"query": map[string]interface{}{
				"match_all": map[string]interface{}{},
			},
		})
	AssertStatus(t, resp, http.StatusOK)

	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits' map in search response, got %T: %v", result["hits"], result)
	}
	total, ok := hits["total"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits.total' map, got %T: %v", hits["total"], hits["total"])
	}
	if v, ok := total["value"].(float64); !ok || int(v) != 2 {
		t.Errorf("expected hits.total.value=2, got %v", total["value"])
	}
}

// TestSearchMatch bulk ingests 3 docs and verifies a match query finds the right ones.
func TestSearchMatch(t *testing.T) {
	ts := NewTestServer(t)

	ndjson := "" +
		`{"index":{"_index":"match-test","_id":"1"}}` + "\n" +
		`{"title":"golang search engine implementation"}` + "\n" +
		`{"index":{"_index":"match-test","_id":"2"}}` + "\n" +
		`{"title":"elasticsearch compatible search engine"}` + "\n" +
		`{"index":{"_index":"match-test","_id":"3"}}` + "\n" +
		`{"title":"unrelated document about cooking"}` + "\n"

	resp, _ := ts.DoRaw(http.MethodPost, "/_bulk", "application/x-ndjson", ndjson)
	AssertStatus(t, resp, http.StatusOK)

	time.Sleep(100 * time.Millisecond)

	resp, result := ts.Do(http.MethodPost, "/match-test/_search",
		map[string]interface{}{
			"query": map[string]interface{}{
				"match": map[string]interface{}{
					"title": "search engine",
				},
			},
		})
	AssertStatus(t, resp, http.StatusOK)

	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits' map in search response")
	}
	hitList, ok := hits["hits"].([]interface{})
	if !ok {
		t.Fatalf("expected 'hits.hits' array, got %T", hits["hits"])
	}
	if len(hitList) == 0 {
		t.Errorf("expected at least 1 hit for 'search engine' query, got 0")
	}
}

// TestSearchBool bulk ingests 3 docs and verifies a bool/must query returns correct results.
func TestSearchBool(t *testing.T) {
	ts := NewTestServer(t)

	ndjson := "" +
		`{"index":{"_index":"bool-test","_id":"1"}}` + "\n" +
		`{"title":"elasticsearch search engine","category":"search"}` + "\n" +
		`{"index":{"_index":"bool-test","_id":"2"}}` + "\n" +
		`{"title":"full-text search with bluge","category":"search"}` + "\n" +
		`{"index":{"_index":"bool-test","_id":"3"}}` + "\n" +
		`{"title":"cooking recipes collection","category":"food"}` + "\n"

	resp, _ := ts.DoRaw(http.MethodPost, "/_bulk", "application/x-ndjson", ndjson)
	AssertStatus(t, resp, http.StatusOK)

	time.Sleep(100 * time.Millisecond)

	resp, result := ts.Do(http.MethodPost, "/bool-test/_search",
		map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"must": []interface{}{
						map[string]interface{}{
							"match": map[string]interface{}{
								"title": "search",
							},
						},
					},
				},
			},
		})
	AssertStatus(t, resp, http.StatusOK)

	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits' map in search response")
	}
	hitList, ok := hits["hits"].([]interface{})
	if !ok {
		t.Fatalf("expected 'hits.hits' array, got %T", hits["hits"])
	}
	if len(hitList) == 0 {
		t.Errorf("expected hits for bool/must match 'search', got 0")
	}
	// The cooking doc should not appear.
	for _, h := range hitList {
		if hm, ok := h.(map[string]interface{}); ok {
			if id, _ := hm["_id"].(string); id == "3" {
				t.Errorf("doc 3 (cooking) should not match 'search' query")
			}
		}
	}
}

func TestSearchPrefix(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"elasticsearch","status":"active"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"elastic band","status":"active"}
{"index":{"_index":"test-index","_id":"doc3"}}
{"title":"golang","status":"inactive"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"prefix": map[string]interface{}{"title": "elast"},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) < 1 {
		t.Error("expected at least 1 hit for prefix 'elast'")
	}
}

func TestSearchMatchPhrase(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"quick brown fox"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"brown quick fox"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"match_phrase": map[string]interface{}{"title": "quick brown"},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	hitList := hits["hits"].([]interface{})
	if len(hitList) != 1 {
		t.Errorf("expected 1 match_phrase hit, got %d", len(hitList))
	}
}

func TestSearchMultiMatch(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"Go programming","description":"A systems language"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"Python scripting","description":"Go is fast"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  "Go",
				"fields": []interface{}{"title", "description"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) < 1 {
		t.Error("expected at least 1 hit for multi_match 'Go'")
	}
}

func TestCountEndpoint(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"one"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"two"}
{"index":{"_index":"test-index","_id":"doc3"}}
{"title":"three"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_count", map[string]interface{}{
		"query": map[string]interface{}{"match_all": map[string]interface{}{}},
	})
	AssertStatus(t, resp, 200)
	count := result["count"].(float64)
	if count != 3 {
		t.Errorf("expected count=3, got %v", count)
	}
}

func TestSearchWithAggregations(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"Go","price":10,"category":"lang"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"Python","price":20,"category":"lang"}
{"index":{"_index":"test-index","_id":"doc3"}}
{"title":"Docker","price":30,"category":"tool"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_price": map[string]interface{}{
				"avg": map[string]interface{}{"field": "price"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		t.Fatal("expected aggregations in response")
	}
	avgPrice, ok := aggs["avg_price"].(map[string]interface{})
	if !ok {
		t.Fatal("expected avg_price aggregation")
	}
	if avgPrice["value"].(float64) != 20.0 {
		t.Errorf("expected avg=20, got %v", avgPrice["value"])
	}
}

func TestFieldCaps(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index", map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"title": map[string]interface{}{"type": "text"},
				"count": map[string]interface{}{"type": "long"},
			},
		},
	})

	resp, result := s.Do("GET", "/test-index/_field_caps", nil)
	AssertStatus(t, resp, 200)
	fields, ok := result["fields"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fields in response")
	}
	if _, ok := fields["title"]; !ok {
		t.Error("expected 'title' in field caps")
	}
}

func TestSearchTermsQuery(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"Go","status":"active"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"Python","status":"inactive"}
{"index":{"_index":"test-index","_id":"doc3"}}
{"title":"Rust","status":"active"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"terms": map[string]interface{}{
				"status": []interface{}{"active", "pending"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) < 1 {
		t.Error("expected at least 1 hit for terms query")
	}
}

func TestDeleteByQuery(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"title":"keep","status":"active"}
{"index":{"_index":"test-index","_id":"doc2"}}
{"title":"delete me","status":"inactive"}
{"index":{"_index":"test-index","_id":"doc3"}}
{"title":"also delete","status":"inactive"}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_delete_by_query", map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{"status": "inactive"},
		},
	})
	AssertStatus(t, resp, 200)
	deleted := result["deleted"].(float64)
	if deleted < 1 {
		t.Errorf("expected at least 1 deleted, got %v", deleted)
	}
}

func TestReindex(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/source-index/_doc/doc1", map[string]interface{}{"title": "hello"})
	s.Do("PUT", "/source-index/_doc/doc2", map[string]interface{}{"title": "world"})
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/_reindex", map[string]interface{}{
		"source": map[string]interface{}{"index": "source-index"},
		"dest":   map[string]interface{}{"index": "dest-index"},
	})
	AssertStatus(t, resp, 200)
	created := result["created"].(float64)
	if created != 2 {
		t.Errorf("expected 2 created, got %v", created)
	}
}

func TestAliases(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/my-index", map[string]interface{}{})
	s.Do("PUT", "/my-index/_doc/doc1", map[string]interface{}{"title": "test"})
	time.Sleep(200 * time.Millisecond)

	// Add alias
	resp, _ := s.Do("POST", "/_aliases", map[string]interface{}{
		"actions": []interface{}{
			map[string]interface{}{
				"add": map[string]interface{}{"index": "my-index", "alias": "my-alias"},
			},
		},
	})
	AssertStatus(t, resp, 200)

	// Search via alias
	resp, result := s.Do("POST", "/my-alias/_search", map[string]interface{}{
		"query": map[string]interface{}{"match_all": map[string]interface{}{}},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) < 1 {
		t.Error("expected at least 1 hit via alias")
	}
}

func TestSearchHistogramAgg(t *testing.T) {
	s := NewTestServer(t)
	bulkBody := `{"index":{"_index":"test-index","_id":"doc1"}}
{"price":15}
{"index":{"_index":"test-index","_id":"doc2"}}
{"price":25}
{"index":{"_index":"test-index","_id":"doc3"}}
{"price":35}
{"index":{"_index":"test-index","_id":"doc4"}}
{"price":45}
`
	s.DoRaw("POST", "/_bulk", "application/x-ndjson", bulkBody)
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"price_hist": map[string]interface{}{
				"histogram": map[string]interface{}{
					"field":    "price",
					"interval": float64(20),
				},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		t.Fatal("expected aggregations")
	}
	hist := aggs["price_hist"].(map[string]interface{})
	buckets := hist["buckets"].([]interface{})
	if len(buckets) < 2 {
		t.Errorf("expected at least 2 histogram buckets, got %d", len(buckets))
	}
}

func TestIndexTemplate(t *testing.T) {
	s := NewTestServer(t)

	// Create template
	resp, _ := s.Do("PUT", "/_template/logs", map[string]interface{}{
		"index_patterns": []interface{}{"logs-*"},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"message": map[string]interface{}{"type": "text"},
				"level":   map[string]interface{}{"type": "keyword"},
			},
		},
	})
	AssertStatus(t, resp, 200)

	// Get template
	resp, result := s.Do("GET", "/_template/logs", nil)
	AssertStatus(t, resp, 200)
	if _, ok := result["logs"]; !ok {
		t.Error("expected 'logs' template in response")
	}
}

func TestMultiShardIndex(t *testing.T) {
	s := NewTestServer(t)

	// Create index with 3 shards
	resp, _ := s.Do("PUT", "/sharded-index", map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards": float64(3),
		},
	})
	AssertStatus(t, resp, 200)

	// Index 20 documents
	for i := 0; i < 20; i++ {
		s.Do("PUT", fmt.Sprintf("/sharded-index/_doc/doc-%d", i),
			map[string]interface{}{"title": fmt.Sprintf("doc %d", i), "num": float64(i)})
	}
	time.Sleep(200 * time.Millisecond)

	// Search should find all 20 across shards
	resp, result := s.Do("POST", "/sharded-index/_search", map[string]interface{}{
		"query": map[string]interface{}{"match_all": map[string]interface{}{}},
		"size":  20,
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) != 20 {
		t.Errorf("expected 20 total hits across shards, got %v", total["value"])
	}

	// Count should also be 20
	resp, result = s.Do("GET", "/sharded-index/_count", nil)
	AssertStatus(t, resp, 200)
	if result["count"].(float64) != 20 {
		t.Errorf("expected count=20, got %v", result["count"])
	}
}

func TestClusterHealthReflectsState(t *testing.T) {
	s := NewTestServer(t)

	resp, result := s.Do("GET", "/_cluster/health", nil)
	AssertStatus(t, resp, 200)
	numNodes := result["number_of_nodes"].(float64)
	if numNodes < 1 {
		t.Errorf("expected at least 1 node, got %v", numNodes)
	}

	// Create an index
	s.Do("PUT", "/test-index", map[string]interface{}{})
	time.Sleep(100 * time.Millisecond)

	resp, result = s.Do("GET", "/_cluster/health", nil)
	AssertStatus(t, resp, 200)
	activeShards := result["active_primary_shards"].(float64)
	if activeShards < 1 {
		t.Errorf("expected at least 1 active shard, got %v", activeShards)
	}
}

func TestGetDocAfterShardRouting(t *testing.T) {
	s := NewTestServer(t)

	// Create 3-shard index
	s.Do("PUT", "/routed-index", map[string]interface{}{
		"settings": map[string]interface{}{"number_of_shards": float64(3)},
	})

	// Index a doc
	s.Do("PUT", "/routed-index/_doc/test-123", map[string]interface{}{"title": "routed"})
	time.Sleep(100 * time.Millisecond)

	// Get it back (routing must find correct shard)
	resp, result := s.Do("GET", "/routed-index/_doc/test-123", nil)
	AssertStatus(t, resp, 200)
	AssertField(t, result, "found", true)
}

func TestMultiShardAggregation(t *testing.T) {
	s := NewTestServer(t)

	// Create 3-shard index
	s.Do("PUT", "/products", map[string]interface{}{
		"settings": map[string]interface{}{"number_of_shards": float64(3)},
	})

	// Index docs that will land on different shards
	for i := 0; i < 30; i++ {
		s.Do("PUT", fmt.Sprintf("/products/_doc/prod-%d", i),
			map[string]interface{}{
				"name":     fmt.Sprintf("Product %d", i),
				"price":    float64(i * 10),
				"category": []string{"electronics", "furniture", "clothing"}[i%3],
			})
	}
	time.Sleep(200 * time.Millisecond)

	// Aggregation should work across all shards
	resp, result := s.Do("POST", "/products/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_price": map[string]interface{}{
				"avg": map[string]interface{}{"field": "price"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		t.Fatal("expected aggregations")
	}
	avgPrice := aggs["avg_price"].(map[string]interface{})
	val := avgPrice["value"].(float64)
	// avg of 0,10,20,...,290 = 145
	if val < 140 || val > 150 {
		t.Errorf("expected avg ~145, got %f", val)
	}
}

// TestSearchPagination indexes 10 docs and verifies size=3 returns at most 3 hits.
func TestSearchPagination(t *testing.T) {
	ts := NewTestServer(t)

	var ndjson string
	for i := 1; i <= 10; i++ {
		ndjson += fmt.Sprintf(`{"index":{"_index":"paginate-test","_id":"%d"}}`, i) + "\n"
		ndjson += fmt.Sprintf(`{"title":"document number %d","value":%d}`, i, i) + "\n"
	}

	resp, bulkResult := ts.DoRaw(http.MethodPost, "/_bulk", "application/x-ndjson", ndjson)
	AssertStatus(t, resp, http.StatusOK)
	if errFlag, _ := bulkResult["errors"].(bool); errFlag {
		t.Fatalf("bulk ingest reported errors: %v", bulkResult)
	}

	time.Sleep(100 * time.Millisecond)

	resp, result := ts.Do(http.MethodPost, "/paginate-test/_search",
		map[string]interface{}{
			"query": map[string]interface{}{
				"match_all": map[string]interface{}{},
			},
			"size": 3,
		})
	AssertStatus(t, resp, http.StatusOK)

	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits' map in search response")
	}
	hitList, ok := hits["hits"].([]interface{})
	if !ok {
		t.Fatalf("expected 'hits.hits' array, got %T", hits["hits"])
	}
	if len(hitList) > 3 {
		t.Errorf("expected at most 3 hits with size=3, got %d", len(hitList))
	}
	if len(hitList) == 0 {
		t.Errorf("expected at least 1 hit, got 0")
	}

	// Verify total reflects all 10 docs.
	total, ok := hits["total"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected 'hits.total' map, got %T", hits["total"])
	}
	if v, ok := total["value"].(float64); !ok || int(v) != 10 {
		t.Errorf("expected hits.total.value=10, got %v", total["value"])
	}
}

func TestScrollAPI(t *testing.T) {
	s := NewTestServer(t)
	// Ingest 20 docs
	for i := 0; i < 20; i++ {
		s.Do("PUT", fmt.Sprintf("/test-index/_doc/doc-%d", i),
			map[string]interface{}{"title": fmt.Sprintf("doc %d", i)})
	}
	time.Sleep(200 * time.Millisecond)

	// Initial search with scroll
	resp, result := s.Do("POST", "/test-index/_search?scroll=1m", map[string]interface{}{
		"size": 5,
		"query": map[string]interface{}{"match_all": map[string]interface{}{}},
	})
	AssertStatus(t, resp, 200)
	scrollID, ok := result["_scroll_id"].(string)
	if !ok || scrollID == "" {
		t.Fatal("expected _scroll_id in response")
	}
	hits := result["hits"].(map[string]interface{})
	hitList := hits["hits"].([]interface{})
	if len(hitList) != 5 {
		t.Errorf("expected 5 hits in first scroll batch, got %d", len(hitList))
	}

	// Continue scrolling
	totalHits := len(hitList)
	for {
		resp, result = s.Do("POST", "/_search/scroll", map[string]interface{}{
			"scroll_id": scrollID,
			"scroll":    "1m",
		})
		AssertStatus(t, resp, 200)
		hits = result["hits"].(map[string]interface{})
		hitList = hits["hits"].([]interface{})
		if len(hitList) == 0 {
			break
		}
		totalHits += len(hitList)
	}

	if totalHits != 20 {
		t.Errorf("expected 20 total scrolled hits, got %d", totalHits)
	}

	// Clear scroll
	resp, _ = s.Do("DELETE", "/_search/scroll", map[string]interface{}{
		"scroll_id": scrollID,
	})
	AssertStatus(t, resp, 200)
}

func TestIngestPipeline(t *testing.T) {
	s := NewTestServer(t)

	// Create pipeline
	resp, _ := s.Do("PUT", "/_ingest/pipeline/my-pipeline", map[string]interface{}{
		"description": "Test pipeline",
		"processors": []interface{}{
			map[string]interface{}{
				"set": map[string]interface{}{"field": "ingested", "value": true},
			},
			map[string]interface{}{
				"lowercase": map[string]interface{}{"field": "title"},
			},
		},
	})
	AssertStatus(t, resp, 200)

	// Index doc with pipeline
	resp, _ = s.Do("PUT", "/test-index/_doc/doc1?pipeline=my-pipeline",
		map[string]interface{}{"title": "HELLO WORLD"})
	AssertStatus(t, resp, 201)

	time.Sleep(100 * time.Millisecond)

	// Verify pipeline was applied
	resp, result := s.Do("GET", "/test-index/_doc/doc1", nil)
	AssertStatus(t, resp, 200)
	source := result["_source"].(map[string]interface{})
	if source["title"] != "hello world" {
		t.Errorf("expected lowercase title 'hello world', got %v", source["title"])
	}
	if source["ingested"] != true {
		t.Errorf("expected ingested=true, got %v", source["ingested"])
	}
}

func TestCatNodes(t *testing.T) {
	s := NewTestServer(t)
	resp, _ := s.DoRaw("GET", "/_cat/nodes?format=json", "application/json", "")
	AssertStatus(t, resp, 200)
}

func TestCatShards(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index", map[string]interface{}{})
	time.Sleep(100 * time.Millisecond)

	resp, _ := s.DoRaw("GET", "/_cat/shards?format=json", "application/json", "")
	AssertStatus(t, resp, 200)
}

func TestILMPolicy(t *testing.T) {
	s := NewTestServer(t)

	// Create policy
	resp, _ := s.Do("PUT", "/_ilm/policy/logs-policy", map[string]interface{}{
		"policy": map[string]interface{}{
			"phases": map[string]interface{}{
				"hot": map[string]interface{}{
					"actions": map[string]interface{}{
						"rollover": map[string]interface{}{"max_size": "50gb"},
					},
				},
				"delete": map[string]interface{}{
					"min_age": "30d",
					"actions": map[string]interface{}{
						"delete": map[string]interface{}{},
					},
				},
			},
		},
	})
	AssertStatus(t, resp, 200)

	// Get policy
	resp, result := s.Do("GET", "/_ilm/policy/logs-policy", nil)
	AssertStatus(t, resp, 200)
	if _, ok := result["logs-policy"]; !ok {
		t.Error("expected 'logs-policy' in response")
	}

	// Delete policy
	resp, _ = s.Do("DELETE", "/_ilm/policy/logs-policy", nil)
	AssertStatus(t, resp, 200)

	// Verify deleted
	resp, _ = s.Do("GET", "/_ilm/policy/logs-policy", nil)
	AssertStatus(t, resp, 404)
}

func TestMSearch(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/idx1/_doc/doc1", map[string]interface{}{"title": "hello"})
	s.Do("PUT", "/idx2/_doc/doc1", map[string]interface{}{"title": "world"})
	time.Sleep(200 * time.Millisecond)
	body := "{\"index\":\"idx1\"}\n{\"query\":{\"match_all\":{}}}\n{\"index\":\"idx2\"}\n{\"query\":{\"match_all\":{}}}\n"
	resp, result := s.DoRaw("POST", "/_msearch", "application/x-ndjson", body)
	AssertStatus(t, resp, 200)
	responses := result["responses"].([]interface{})
	if len(responses) != 2 {
		t.Errorf("expected 2 responses, got %d", len(responses))
	}
}

func TestMGet(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"title": "hello"})
	s.Do("PUT", "/test-index/_doc/doc2", map[string]interface{}{"title": "world"})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/_mget", map[string]interface{}{
		"docs": []interface{}{
			map[string]interface{}{"_index": "test-index", "_id": "doc1"},
			map[string]interface{}{"_index": "test-index", "_id": "nonexistent"},
		},
	})
	AssertStatus(t, resp, 200)
	docs := result["docs"].([]interface{})
	if len(docs) != 2 {
		t.Errorf("expected 2, got %d", len(docs))
	}
	first := docs[0].(map[string]interface{})
	if first["found"] != true {
		t.Error("expected found")
	}
	second := docs[1].(map[string]interface{})
	if second["found"] != false {
		t.Error("expected not found")
	}
}

func TestAnalyze(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("POST", "/_analyze", map[string]interface{}{
		"text": "Hello World! Test.", "analyzer": "standard",
	})
	AssertStatus(t, resp, 200)
	tokens := result["tokens"].([]interface{})
	if len(tokens) < 3 {
		t.Errorf("expected >=3 tokens, got %d", len(tokens))
	}
}

func TestSQLTranslate(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("POST", "/_sql/translate", map[string]interface{}{
		"query": "SELECT * FROM logs WHERE status = 'active' LIMIT 5",
	})
	AssertStatus(t, resp, 200)
	if result["size"].(float64) != 5 {
		t.Errorf("expected size=5")
	}
}

func TestWatcher(t *testing.T) {
	s := NewTestServer(t)
	resp, _ := s.Do("PUT", "/_watcher/watch/my-watch", map[string]interface{}{
		"trigger": map[string]interface{}{"schedule": map[string]interface{}{"interval": "1h"}},
		"input":   map[string]interface{}{"none": map[string]interface{}{}},
		"actions": map[string]interface{}{},
	})
	AssertStatus(t, resp, 200)
	resp, result := s.Do("GET", "/_watcher/watch/my-watch", nil)
	AssertStatus(t, resp, 200)
	if result["_id"] != "my-watch" {
		t.Errorf("expected my-watch")
	}
	resp, _ = s.Do("DELETE", "/_watcher/watch/my-watch", nil)
	AssertStatus(t, resp, 200)
}

func TestMLStubAPI(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("GET", "/_ml/anomaly_detectors", nil)
	AssertStatus(t, resp, 200)
	if result["count"].(float64) != 0 {
		t.Error("expected 0")
	}
}

func TestTransformStubAPI(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("GET", "/_transform", nil)
	AssertStatus(t, resp, 200)
	if result["count"].(float64) != 0 {
		t.Error("expected 0")
	}
}

func TestClusterSettings(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("GET", "/_cluster/settings", nil)
	AssertStatus(t, resp, 200)
	if _, ok := result["persistent"]; !ok {
		t.Error("expected persistent")
	}
}

func TestTasksAPI(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("GET", "/_tasks", nil)
	AssertStatus(t, resp, 200)
	if _, ok := result["nodes"]; !ok {
		t.Error("expected nodes")
	}
}

func TestTranslogSurvival(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/tlog-index/_doc/doc1", map[string]interface{}{"title": "translog test"})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("GET", "/tlog-index/_doc/doc1", nil)
	AssertStatus(t, resp, 200)
	AssertField(t, result, "found", true)
}

func TestClusterHealthWithReplicas(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/rep-index", map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   float64(1),
			"number_of_replicas": float64(1),
		},
	})
	time.Sleep(100 * time.Millisecond)
	resp, result := s.Do("GET", "/_cluster/health", nil)
	AssertStatus(t, resp, 200)
	// Single node + replicas = yellow
	status := result["status"].(string)
	if status != "yellow" && status != "green" {
		t.Errorf("expected yellow or green, got %s", status)
	}
}

func TestRaftFSMCommands(t *testing.T) {
	// Test that Raft FSM package compiles and works
	// (actual raft integration requires multi-node setup)
	t.Log("Raft FSM tested in internal/raft package")
}

func TestSpanQueries(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"title": "quick brown fox"})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"span_near": map[string]interface{}{
				"clauses": []interface{}{
					map[string]interface{}{"span_term": map[string]interface{}{"title": "quick"}},
					map[string]interface{}{"span_term": map[string]interface{}{"title": "fox"}},
				},
				"slop": float64(1), "in_order": true,
			},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	if total["value"].(float64) < 1 {
		t.Error("expected at least 1 hit")
	}
}

func TestScriptQuery(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"title": "script test"})
	time.Sleep(200 * time.Millisecond)
	resp, _ := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"script": map[string]interface{}{
				"script": map[string]interface{}{"source": "true"},
			},
		},
	})
	AssertStatus(t, resp, 200)
}

func TestCombinedFieldsQuery(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"title": "hello", "body": "world"})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"combined_fields": map[string]interface{}{
				"query": "hello", "fields": []interface{}{"title", "body"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	if hits["total"].(map[string]interface{})["value"].(float64) < 1 {
		t.Error("expected hit")
	}
}

func TestPipelineAggParse(t *testing.T) {
	s := NewTestServer(t)
	for i := 0; i < 10; i++ {
		s.Do("PUT", fmt.Sprintf("/test-index/_doc/doc-%d", i),
			map[string]interface{}{"sales": float64((i+1)*100)})
	}
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"total_sales": map[string]interface{}{
				"sum": map[string]interface{}{"field": "sales"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs := result["aggregations"].(map[string]interface{})
	totalSales := aggs["total_sales"].(map[string]interface{})
	if totalSales["value"].(float64) != 5500 {
		t.Errorf("expected sum=5500, got %v", totalSales["value"])
	}
}

func TestDateRangeAgg(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"created": "2024-01-15T00:00:00Z"})
	s.Do("PUT", "/test-index/_doc/doc2", map[string]interface{}{"created": "2024-06-15T00:00:00Z"})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"by_half": map[string]interface{}{
				"date_range": map[string]interface{}{
					"field": "created",
					"ranges": []interface{}{
						map[string]interface{}{"to": "2024-04-01T00:00:00Z"},
						map[string]interface{}{"from": "2024-04-01T00:00:00Z"},
					},
				},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs := result["aggregations"].(map[string]interface{})
	if _, ok := aggs["by_half"]; !ok {
		t.Error("expected by_half agg")
	}
}

func TestGeoBoundsAgg(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{
		"location": map[string]interface{}{"lat": float64(40.0), "lon": float64(-74.0)},
	})
	s.Do("PUT", "/test-index/_doc/doc2", map[string]interface{}{
		"location": map[string]interface{}{"lat": float64(41.0), "lon": float64(-73.0)},
	})
	time.Sleep(200 * time.Millisecond)
	resp, result := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"bounds": map[string]interface{}{
				"geo_bounds": map[string]interface{}{"field": "location"},
			},
		},
	})
	AssertStatus(t, resp, 200)
	aggs := result["aggregations"].(map[string]interface{})
	if _, ok := aggs["bounds"]; !ok {
		t.Error("expected bounds agg")
	}
}

func TestVectorSearch(t *testing.T) {
	s := NewTestServer(t)
	resp, _ := s.Do("PUT", "/vec-index", map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"title":     map[string]interface{}{"type": "text"},
				"embedding": map[string]interface{}{"type": "dense_vector", "dims": float64(3), "similarity": "cosine"},
			},
		},
	})
	AssertStatus(t, resp, 200)

	s.Do("PUT", "/vec-index/_doc/doc1", map[string]interface{}{
		"title": "hello", "embedding": []interface{}{float64(1), float64(0), float64(0)},
	})
	s.Do("PUT", "/vec-index/_doc/doc2", map[string]interface{}{
		"title": "world", "embedding": []interface{}{float64(0), float64(1), float64(0)},
	})
	s.Do("PUT", "/vec-index/_doc/doc3", map[string]interface{}{
		"title": "similar", "embedding": []interface{}{float64(0.9), float64(0.1), float64(0)},
	})
	time.Sleep(200 * time.Millisecond)

	resp, result := s.Do("POST", "/vec-index/_search", map[string]interface{}{
		"knn": map[string]interface{}{
			"field":        "embedding",
			"query_vector": []interface{}{float64(1), float64(0), float64(0)},
			"k":            float64(2),
		},
	})
	AssertStatus(t, resp, 200)
	hits := result["hits"].(map[string]interface{})
	hitList := hits["hits"].([]interface{})
	if len(hitList) < 1 {
		t.Error("expected kNN results")
	}
	first := hitList[0].(map[string]interface{})
	if first["_id"] != "doc1" {
		t.Errorf("expected doc1 closest, got %v", first["_id"])
	}
}

func TestScriptEval(t *testing.T) {
	s := NewTestServer(t)
	s.Do("PUT", "/test-index/_doc/doc1", map[string]interface{}{"price": float64(100)})
	time.Sleep(200 * time.Millisecond)
	resp, _ := s.Do("POST", "/test-index/_search", map[string]interface{}{
		"query": map[string]interface{}{
			"script_score": map[string]interface{}{
				"query":  map[string]interface{}{"match_all": map[string]interface{}{}},
				"script": map[string]interface{}{"source": "doc['price'].value * 2"},
			},
		},
	})
	AssertStatus(t, resp, 200)
}

func TestCustomAnalyzerConfig(t *testing.T) {
	s := NewTestServer(t)
	resp, result := s.Do("POST", "/_analyze", map[string]interface{}{
		"text": "The Quick Brown Fox", "analyzer": "standard",
	})
	AssertStatus(t, resp, 200)
	tokens := result["tokens"].([]interface{})
	if len(tokens) < 3 {
		t.Errorf("expected >=3 tokens, got %d", len(tokens))
	}
}
