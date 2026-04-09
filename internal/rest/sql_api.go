package rest

import (
	"encoding/json"
	"net/http"

	essql "github.com/odysseythink/Elastigo/internal/sql"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterSQLAPI registers the _sql endpoints.
func RegisterSQLAPI(router *server.Router) {
	// POST /_sql — execute SQL (returns translate result as a placeholder)
	router.HandleFunc(http.MethodPost, "/_sql", handleSQLExecute())
	// POST /_sql/translate — translate SQL to query DSL
	router.HandleFunc(http.MethodPost, "/_sql/translate", handleSQLTranslate())
}

func handleSQLExecute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		result, err := essql.Translate(body.Query)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "sql_illegal_argument_exception", err.Error())
			return
		}

		// Return a minimal response indicating the translated query
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"columns": []interface{}{},
			"rows":    []interface{}{},
			"query":   result.Query,
		})
	}
}

func handleSQLTranslate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		result, err := essql.Translate(body.Query)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "sql_illegal_argument_exception", err.Error())
			return
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"size":  result.Size,
			"query": result.Query,
		})
	}
}
