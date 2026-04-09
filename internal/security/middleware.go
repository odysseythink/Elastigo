package security

import (
	"encoding/json"
	"net/http"
)

// RBACMiddleware returns an http.Handler that enforces both authentication and
// role-based access control when store is non-nil.  If store is nil all
// requests pass through to next unchanged.
func RBACMiddleware(store *UserStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if store == nil {
			next.ServeHTTP(w, r)
			return
		}

		username, password, ok := r.BasicAuth()
		if !ok || !store.Authenticate(username, password) {
			w.Header().Set("Content-Type", "application/json; charset=UTF-8")
			w.Header().Set("WWW-Authenticate", `Basic realm="esgo"`)
			w.WriteHeader(http.StatusUnauthorized)
			body := map[string]interface{}{
				"error": map[string]interface{}{
					"root_cause": []map[string]interface{}{
						{
							"type":   "security_exception",
							"reason": "missing authentication credentials for REST request",
						},
					},
					"type":   "security_exception",
					"reason": "missing authentication credentials for REST request",
				},
				"status": http.StatusUnauthorized,
			}
			_ = json.NewEncoder(w).Encode(body)
			return
		}

		roles := store.GetRoles(username)
		permission := ResolvePermission(r.Method, r.URL.Path)
		if !UserHasPermission(roles, permission) {
			w.Header().Set("Content-Type", "application/json; charset=UTF-8")
			w.WriteHeader(http.StatusForbidden)
			body := map[string]interface{}{
				"error": map[string]interface{}{
					"type":   "security_exception",
					"reason": "action [" + permission + "] is unauthorized for user [" + username + "]",
				},
				"status": http.StatusForbidden,
			}
			_ = json.NewEncoder(w).Encode(body)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// AuthMiddleware returns an http.Handler that enforces basic authentication
// when store is non-nil. If store is nil, auth is disabled and all requests
// pass through to next.
func AuthMiddleware(store *UserStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if store == nil {
			next.ServeHTTP(w, r)
			return
		}

		username, password, ok := r.BasicAuth()
		if !ok || !store.Authenticate(username, password) {
			w.Header().Set("Content-Type", "application/json; charset=UTF-8")
			w.Header().Set("WWW-Authenticate", `Basic realm="esgo"`)
			w.WriteHeader(http.StatusUnauthorized)
			body := map[string]interface{}{
				"error": map[string]interface{}{
					"root_cause": []map[string]interface{}{
						{
							"type":   "security_exception",
							"reason": "missing authentication credentials for REST request",
						},
					},
					"type":   "security_exception",
					"reason": "missing authentication credentials for REST request",
				},
				"status": http.StatusUnauthorized,
			}
			_ = json.NewEncoder(w).Encode(body)
			return
		}

		next.ServeHTTP(w, r)
	})
}
