package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/analysis"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterAnalyzeAPI registers the _analyze endpoints.
func RegisterAnalyzeAPI(router *server.Router, indices *index.IndicesService) {
	// POST/GET /_analyze
	router.HandleFunc(http.MethodPost, "/_analyze", handleAnalyze(indices))
	router.HandleFunc(http.MethodGet, "/_analyze", handleAnalyze(indices))
	// POST/GET /{index}/_analyze
	router.HandleFunc(http.MethodPost, "/{index}/_analyze", handleAnalyze(indices))
	router.HandleFunc(http.MethodGet, "/{index}/_analyze", handleAnalyze(indices))
}

func handleAnalyze(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Text     string `json:"text"`
			Analyzer string `json:"analyzer"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		analyzerName := body.Analyzer
		if analyzerName == "" {
			analyzerName = "standard"
		}

		var tokens []analysis.Token

		// If an index was specified in the URL, look up the analyzer in its registry.
		indexName := server.RouteParam(r, "index")
		if indexName != "" && indices != nil {
			if si, ok := indices.Get(indexName); ok {
				if reg := si.AnalyzerRegistry(); reg != nil {
					if a, ok := reg.Get(analyzerName); ok {
						tokens = a.Analyze(body.Text)
						WriteJSON(w, http.StatusOK, map[string]interface{}{"tokens": tokens})
						return
					}
				}
			}
		}

		// Fall back to built-in analyzers.
		tokens = analysis.Analyze(body.Text, analyzerName)

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"tokens": tokens,
		})
	}
}
