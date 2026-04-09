package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterAliasAPI registers alias management endpoints.
func RegisterAliasAPI(router *server.Router, indices *index.IndicesService) {
	// POST /_aliases — bulk alias operations
	router.HandleFunc(http.MethodPost, "/_aliases", handleBulkAliasOps(indices))

	// GET /{index}/_alias — list aliases for an index
	router.HandleFunc(http.MethodGet, "/{index}/_alias", handleGetAliases(indices))

	// PUT /{index}/_alias/{alias} — add a single alias
	router.HandleFunc(http.MethodPut, "/{index}/_alias/{alias}", handlePutAlias(indices))

	// DELETE /{index}/_alias/{alias} — remove a single alias
	router.HandleFunc(http.MethodDelete, "/{index}/_alias/{alias}", handleDeleteAlias(indices))
}

// handleBulkAliasOps handles POST /_aliases.
// Body: {"actions": [{"add": {"index": "...", "alias": "..."}}, {"remove": {"alias": "..."}}]}
func handleBulkAliasOps(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Actions []map[string]map[string]string `json:"actions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		for _, action := range body.Actions {
			if params, ok := action["add"]; ok {
				alias := params["alias"]
				indexName := params["index"]
				if alias == "" || indexName == "" {
					WriteError(w, http.StatusBadRequest, "parse_exception", "add action requires index and alias")
					return
				}
				if err := indices.AddAlias(alias, indexName); err != nil {
					WriteError(w, http.StatusNotFound, "index_not_found_exception", err.Error())
					return
				}
			} else if params, ok := action["remove"]; ok {
				alias := params["alias"]
				if alias == "" {
					WriteError(w, http.StatusBadRequest, "parse_exception", "remove action requires alias")
					return
				}
				if err := indices.RemoveAlias(alias); err != nil {
					WriteError(w, http.StatusNotFound, "aliases_not_found_exception", err.Error())
					return
				}
			} else {
				WriteError(w, http.StatusBadRequest, "parse_exception", "unknown action in aliases request")
				return
			}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}

// handleGetAliases handles GET /{index}/_alias.
func handleGetAliases(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")

		if !indices.Exists(indexName) {
			WriteError(w, http.StatusNotFound, "index_not_found_exception",
				"no such index ["+indexName+"]")
			return
		}

		aliases := indices.GetAliases(indexName)
		aliasMap := make(map[string]interface{}, len(aliases))
		for _, a := range aliases {
			aliasMap[a] = map[string]interface{}{}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			indexName: map[string]interface{}{
				"aliases": aliasMap,
			},
		})
	}
}

// handlePutAlias handles PUT /{index}/_alias/{alias}.
func handlePutAlias(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		alias := server.RouteParam(r, "alias")

		if err := indices.AddAlias(alias, indexName); err != nil {
			WriteError(w, http.StatusNotFound, "index_not_found_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}

// handleDeleteAlias handles DELETE /{index}/_alias/{alias}.
func handleDeleteAlias(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		alias := server.RouteParam(r, "alias")

		if err := indices.RemoveAlias(alias); err != nil {
			WriteError(w, http.StatusNotFound, "aliases_not_found_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{"acknowledged": true})
	}
}
