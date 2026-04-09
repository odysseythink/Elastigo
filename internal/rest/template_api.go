package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterTemplateAPI registers index template endpoints.
func RegisterTemplateAPI(router *server.Router, indices *index.IndicesService) {
	// PUT /_template/{name} — create/update template
	router.HandleFunc(http.MethodPut, "/_template/{name}", handlePutTemplate(indices))
	// GET /_template/{name} — get template
	router.HandleFunc(http.MethodGet, "/_template/{name}", handleGetTemplate(indices))
	// DELETE /_template/{name} — delete template
	router.HandleFunc(http.MethodDelete, "/_template/{name}", handleDeleteTemplate(indices))
}

// handlePutTemplate handles PUT /_template/{name}.
func handlePutTemplate(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		tmpl := &index.IndexTemplate{}

		// Parse index_patterns.
		if patternsRaw, ok := body["index_patterns"]; ok {
			switch v := patternsRaw.(type) {
			case []interface{}:
				for _, p := range v {
					if s, ok := p.(string); ok {
						tmpl.IndexPatterns = append(tmpl.IndexPatterns, s)
					}
				}
			case string:
				tmpl.IndexPatterns = []string{v}
			}
		}

		// Parse order.
		if orderRaw, ok := body["order"]; ok {
			if f, ok := orderRaw.(float64); ok {
				tmpl.Order = int(f)
			}
		}

		// Parse mappings.
		if mappingsRaw, ok := body["mappings"]; ok {
			if mappingsMap, ok := mappingsRaw.(map[string]interface{}); ok {
				m, err := mapping.FromESMapping(mappingsMap)
				if err != nil {
					WriteError(w, http.StatusBadRequest, "mapper_parsing_exception", err.Error())
					return
				}
				tmpl.Mappings = m
			}
		}

		indices.PutTemplate(name, tmpl)

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}

// handleGetTemplate handles GET /_template/{name}.
func handleGetTemplate(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")

		tmpl, ok := indices.GetTemplate(name)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_template_missing_exception",
				"index_template ["+name+"] missing")
			return
		}

		resp := map[string]interface{}{
			"index_patterns": tmpl.IndexPatterns,
			"order":          tmpl.Order,
		}
		if tmpl.Mappings != nil {
			resp["mappings"] = tmpl.Mappings.ToESMapping()
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			name: resp,
		})
	}
}

// handleDeleteTemplate handles DELETE /_template/{name}.
func handleDeleteTemplate(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")

		if !indices.DeleteTemplate(name) {
			WriteError(w, http.StatusNotFound, "index_template_missing_exception",
				"index_template ["+name+"] missing")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}
