package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type contextKey string

const routeParamsKey contextKey = "routeParams"

// route holds a registered route pattern.
type route struct {
	method  string
	parts   []string
	handler http.Handler
}

// Router is a minimal HTTP router that supports {param} path parameters.
type Router struct {
	routes []route
}

// NewRouter creates an empty Router.
func NewRouter() *Router {
	return &Router{}
}

// Handle registers a handler for the given method and URL pattern.
// Patterns may include {param} segments, e.g. "/{index}/_doc/{id}".
func (r *Router) Handle(method, pattern string, handler http.Handler) {
	parts := splitPath(pattern)
	r.routes = append(r.routes, route{
		method:  method,
		parts:   parts,
		handler: handler,
	})
}

// HandleFunc registers a handler function.
func (r *Router) HandleFunc(method, pattern string, fn http.HandlerFunc) {
	r.Handle(method, pattern, fn)
}

// ServeHTTP dispatches the request to the matching handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	reqParts := splitPath(req.URL.Path)

	for _, rt := range r.routes {
		if rt.method != req.Method {
			continue
		}
		params, ok := matchParts(rt.parts, reqParts)
		if !ok {
			continue
		}
		ctx := context.WithValue(req.Context(), routeParamsKey, params)
		rt.handler.ServeHTTP(w, req.WithContext(ctx))
		return
	}

	// No match — return ES-style 404.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	body := map[string]interface{}{
		"error": map[string]interface{}{
			"root_cause": []interface{}{
				map[string]interface{}{
					"type":   "index_not_found_exception",
					"reason": "no handler found for uri [" + req.URL.Path + "] and method [" + req.Method + "]",
				},
			},
			"type":   "index_not_found_exception",
			"reason": "no handler found for uri [" + req.URL.Path + "] and method [" + req.Method + "]",
		},
		"status": 404,
	}
	_ = json.NewEncoder(w).Encode(body)
}

// RouteParam retrieves a path parameter from the request context.
func RouteParam(r *http.Request, name string) string {
	params, _ := r.Context().Value(routeParamsKey).(map[string]string)
	return params[name]
}

// splitPath splits a URL path into non-empty segments.
func splitPath(path string) []string {
	var parts []string
	for _, p := range strings.Split(path, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

// matchParts attempts to match request path parts against a route pattern.
// Returns extracted parameters and true on success.
func matchParts(pattern, reqParts []string) (map[string]string, bool) {
	if len(pattern) != len(reqParts) {
		return nil, false
	}
	params := make(map[string]string)
	for i, p := range pattern {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			name := p[1 : len(p)-1]
			params[name] = reqParts[i]
		} else if p != reqParts[i] {
			return nil, false
		}
	}
	return params, true
}
