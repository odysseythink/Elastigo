package rest

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/odysseythink/Elastigo/internal/scroll"
	"github.com/odysseythink/Elastigo/internal/search"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterScrollAPI registers the scroll endpoints.
func RegisterScrollAPI(router *server.Router, scrollStore *scroll.Store) {
	router.HandleFunc(http.MethodPost, "/_search/scroll", handleScrollGet(scrollStore))
	router.HandleFunc(http.MethodDelete, "/_search/scroll", handleScrollDelete(scrollStore))
}

// handleScrollGet handles POST /_search/scroll — fetches the next batch of hits.
func handleScrollGet(scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if r.ContentLength != 0 || r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}

		scrollID := ""
		if body != nil {
			if v, ok := body["scroll_id"]; ok {
				if s, ok := v.(string); ok {
					scrollID = s
				}
			}
		}
		if scrollID == "" {
			scrollID = r.URL.Query().Get("scroll_id")
		}

		if scrollID == "" {
			WriteError(w, http.StatusBadRequest, "action_request_validation_exception", "scroll_id is required")
			return
		}

		ctx, ok := scrollStore.Get(scrollID)
		if !ok {
			WriteError(w, http.StatusNotFound, "search_context_missing_exception",
				"No search context found for id ["+scrollID+"]")
			return
		}

		// Extend TTL if scroll param is present.
		scrollParam := r.URL.Query().Get("scroll")
		if scrollParam == "" && body != nil {
			if v, ok := body["scroll"]; ok {
				if s, ok := v.(string); ok {
					scrollParam = s
				}
			}
		}
		if scrollParam != "" {
			if ttl, err := parseScrollDuration(scrollParam); err == nil {
				scrollStore.ExtendTTL(scrollID, ttl)
			}
		}

		batch := ctx.NextBatch()
		result := search.NewSearchResult(0, batch, int64(len(batch)))
		result.ScrollID = scrollID

		WriteJSON(w, http.StatusOK, result)
	}
}

// handleScrollDelete handles DELETE /_search/scroll — removes scroll context(s).
func handleScrollDelete(scrollStore *scroll.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)

		var ids []string
		if body != nil {
			if v, ok := body["scroll_id"]; ok {
				switch sv := v.(type) {
				case string:
					ids = append(ids, sv)
				case []interface{}:
					for _, item := range sv {
						if s, ok := item.(string); ok {
							ids = append(ids, s)
						}
					}
				}
			}
		}

		for _, id := range ids {
			scrollStore.Delete(id)
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"succeeded": true,
			"num_freed": len(ids),
		})
	}
}

// parseScrollDuration parses Elasticsearch-style time values like "1m", "5m", "1h", "30s".
func parseScrollDuration(s string) (time.Duration, error) {
	if len(s) == 0 {
		return 0, nil
	}
	unit := s[len(s)-1]
	value := s[:len(s)-1]
	var d time.Duration
	switch unit {
	case 's':
		d = time.Second
	case 'm':
		d = time.Minute
	case 'h':
		d = time.Hour
	default:
		return time.ParseDuration(s)
	}
	var n int
	_, err := parseIntString(value, &n)
	if err != nil {
		return 0, err
	}
	return time.Duration(n) * d, nil
}

func parseIntString(s string, out *int) (string, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return s, &parseError{s}
		}
		n = n*10 + int(ch-'0')
	}
	*out = n
	return s, nil
}

type parseError struct{ s string }

func (e *parseError) Error() string { return "invalid duration value: " + e.s }
