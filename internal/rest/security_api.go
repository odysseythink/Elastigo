package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/security"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterSecurityAPI registers the /_security/user endpoints.
func RegisterSecurityAPI(router *server.Router, store *security.UserStore) {
	// PUT /_security/user/{username}
	router.HandleFunc(http.MethodPut, "/_security/user/{username}", func(w http.ResponseWriter, r *http.Request) {
		username := server.RouteParam(r, "username")
		if username == "" {
			WriteError(w, http.StatusBadRequest, "illegal_argument_exception", "username is required")
			return
		}

		var body struct {
			Password string   `json:"password"`
			Roles    []string `json:"roles"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}
		if body.Password == "" {
			WriteError(w, http.StatusBadRequest, "illegal_argument_exception", "password is required")
			return
		}

		store.AddUser(username, body.Password, body.Roles)
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"created": true,
		})
	})

	// GET /_security/user/{username}
	router.HandleFunc(http.MethodGet, "/_security/user/{username}", func(w http.ResponseWriter, r *http.Request) {
		username := server.RouteParam(r, "username")
		u := store.GetUser(username)
		if u == nil {
			WriteError(w, http.StatusNotFound, "resource_not_found_exception", "user ["+username+"] not found")
			return
		}
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			username: map[string]interface{}{
				"username": u.Username,
				"roles":    u.Roles,
			},
		})
	})

	// DELETE /_security/user/{username}
	router.HandleFunc(http.MethodDelete, "/_security/user/{username}", func(w http.ResponseWriter, r *http.Request) {
		username := server.RouteParam(r, "username")
		found := store.DeleteUser(username)
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"found": found,
		})
	})

	// GET /_security/user
	router.HandleFunc(http.MethodGet, "/_security/user", func(w http.ResponseWriter, r *http.Request) {
		names := store.ListUsers()
		result := make(map[string]interface{}, len(names))
		for _, name := range names {
			u := store.GetUser(name)
			if u != nil {
				result[name] = map[string]interface{}{
					"username": u.Username,
					"roles":    u.Roles,
				}
			}
		}
		WriteJSON(w, http.StatusOK, result)
	})
}
