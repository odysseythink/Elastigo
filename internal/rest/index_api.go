package rest

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/analysis"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterIndexAPI registers the index management endpoints.
func RegisterIndexAPI(router *server.Router, indices *index.IndicesService) {
	// GET /{index}/_mapping — more specific, must be before GET /{index}
	router.HandleFunc(http.MethodGet, "/{index}/_mapping", handleGetMapping(indices))

	// PUT /{index} — create index
	router.HandleFunc(http.MethodPut, "/{index}", handleCreateIndex(indices))
	// GET /{index} — get index info
	router.HandleFunc(http.MethodGet, "/{index}", handleGetIndex(indices))
	// DELETE /{index} — delete index
	router.HandleFunc(http.MethodDelete, "/{index}", handleDeleteIndex(indices))
	// HEAD /{index} — exists check
	router.HandleFunc(http.MethodHead, "/{index}", handleHeadIndex(indices))
}

// handleCreateIndex handles PUT /{index}.
func handleCreateIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		// Parse optional request body for mappings and settings.
		m := mapping.NewIndexMapping()
		numShards := 0    // 0 means use default
		numReplicas := -1 // -1 means use default
		var customAnalyzers map[string]analysis.CustomAnalyzerConfig
		if r.ContentLength != 0 {
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
				if mappingsRaw, ok := body["mappings"]; ok {
					if mappingsMap, ok := mappingsRaw.(map[string]interface{}); ok {
						parsed, err := mapping.FromESMapping(mappingsMap)
						if err != nil {
							WriteError(w, http.StatusBadRequest, "mapper_parsing_exception", err.Error())
							return
						}
						m = parsed
					}
				}
				if settingsRaw, ok := body["settings"]; ok {
					if settingsMap, ok := settingsRaw.(map[string]interface{}); ok {
						// Parse shard/replica settings from index sub-key or top-level.
						if indexSettings, ok := settingsMap["index"].(map[string]interface{}); ok {
							if v, ok := indexSettings["number_of_shards"]; ok {
								if n, ok := toInt(v); ok && n > 0 {
									numShards = n
								}
							}
							if v, ok := indexSettings["number_of_replicas"]; ok {
								if n, ok := toInt(v); ok && n >= 0 {
									numReplicas = n
								}
							}
						} else {
							if v, ok := settingsMap["number_of_shards"]; ok {
								if n, ok := toInt(v); ok && n > 0 {
									numShards = n
								}
							}
							if v, ok := settingsMap["number_of_replicas"]; ok {
								if n, ok := toInt(v); ok && n >= 0 {
									numReplicas = n
								}
							}
						}
						// Parse settings.analysis.analyzer for custom analyzer definitions.
						customAnalyzers = parseAnalysisSettings(settingsMap)
					}
				}
			}
		}

		// If numReplicas was not specified in the request, use the service default.
		if numReplicas < 0 {
			numReplicas = indices.DefaultReplicas
		}

		if err := indices.CreateWithShardsAndReplicas(indexName, m, numShards, numReplicas); err != nil {
			WriteError(w, http.StatusBadRequest, "resource_already_exists_exception", err.Error())
			return
		}

		// Register custom analyzers on the newly created index.
		if len(customAnalyzers) > 0 {
			if si, ok := indices.Get(indexName); ok {
				reg := analysis.NewRegistry()
				for name, cfg := range customAnalyzers {
					reg.RegisterCustom(name, cfg)
				}
				si.SetAnalyzerRegistry(reg)
			}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"acknowledged":        true,
			"shards_acknowledged": true,
			"index":               indexName,
		})
	}
}

// handleGetIndex handles GET /{index}.
func handleGetIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		si, ok := indices.Get(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		m := si.Mapping()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			indexName: map[string]interface{}{
				"aliases":  map[string]interface{}{},
				"mappings": m.ToESMapping(),
				"settings": map[string]interface{}{
					"index": map[string]interface{}{
						"number_of_shards":   fmt.Sprintf("%d", si.NumShards()),
						"number_of_replicas": "0",
					},
				},
			},
		})
	}
}

// handleDeleteIndex handles DELETE /{index}.
func handleDeleteIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		if err := indices.Delete(indexName); err != nil {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"acknowledged": true,
		})
	}
}

// handleHeadIndex handles HEAD /{index}.
func handleHeadIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		if !indices.Exists(indexName) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// parseAnalysisSettings extracts custom analyzer configs from a settings map.
// It looks for settings["analysis"]["analyzer"] (or settings["index"]["analysis"]["analyzer"]).
func parseAnalysisSettings(settingsMap map[string]interface{}) map[string]analysis.CustomAnalyzerConfig {
	result := make(map[string]analysis.CustomAnalyzerConfig)

	var analysisCfg map[string]interface{}
	// Check settings.analysis first.
	if a, ok := settingsMap["analysis"].(map[string]interface{}); ok {
		analysisCfg = a
	} else if idxSettings, ok := settingsMap["index"].(map[string]interface{}); ok {
		// Check settings.index.analysis.
		if a, ok := idxSettings["analysis"].(map[string]interface{}); ok {
			analysisCfg = a
		}
	}
	if analysisCfg == nil {
		return result
	}

	analyzerDefs, ok := analysisCfg["analyzer"].(map[string]interface{})
	if !ok {
		return result
	}

	for name, defRaw := range analyzerDefs {
		def, ok := defRaw.(map[string]interface{})
		if !ok {
			continue
		}
		cfg := analysis.CustomAnalyzerConfig{}
		if tok, ok := def["tokenizer"].(string); ok {
			cfg.Tokenizer = tok
		}
		if cfs, ok := def["char_filter"].([]interface{}); ok {
			for _, cf := range cfs {
				if s, ok := cf.(string); ok {
					cfg.CharFilters = append(cfg.CharFilters, s)
				}
			}
		}
		if tfs, ok := def["filter"].([]interface{}); ok {
			for _, tf := range tfs {
				if s, ok := tf.(string); ok {
					cfg.TokenFilters = append(cfg.TokenFilters, s)
				}
			}
		}
		result[name] = cfg
	}
	return result
}

// handleGetMapping handles GET /{index}/_mapping.
func handleGetMapping(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		m, ok := indices.GetMapping(indexName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			indexName: map[string]interface{}{
				"mappings": m.ToESMapping(),
			},
		})
	}
}
