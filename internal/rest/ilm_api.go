package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/ilm"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterILMAPI registers ILM policy management endpoints.
func RegisterILMAPI(router *server.Router, svc *ilm.Service) {
	// PUT /_ilm/policy/{name} — create or update an ILM policy
	router.HandleFunc(http.MethodPut, "/_ilm/policy/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")

		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request: "+err.Error())
			return
		}

		if err := svc.Put(name, raw); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	})

	// GET /_ilm/policy/{name} — get a specific ILM policy
	router.HandleFunc(http.MethodGet, "/_ilm/policy/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")
		policy, ok := svc.Get(name)
		if !ok {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception", "policy ["+name+"] does not exist")
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			name: map[string]interface{}{
				"policy": map[string]interface{}{
					"phases": policy.Phases,
				},
			},
		})
	})

	// DELETE /_ilm/policy/{name} — delete an ILM policy
	router.HandleFunc(http.MethodDelete, "/_ilm/policy/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := server.RouteParam(r, "name")
		if !svc.Delete(name) {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception", "policy ["+name+"] does not exist")
			return
		}
		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	})

	// GET /_ilm/policy — list all ILM policies
	router.HandleFunc(http.MethodGet, "/_ilm/policy", func(w http.ResponseWriter, r *http.Request) {
		policies := svc.List()
		result := make(map[string]interface{}, len(policies))
		for name, policy := range policies {
			result[name] = map[string]interface{}{
				"policy": map[string]interface{}{
					"phases": policy.Phases,
				},
			}
		}
		WriteJSON(w, http.StatusOK, result)
	})
}
