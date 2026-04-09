package rest

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sets Content-Type to application/json and writes the status code
// and JSON-encoded body.
func WriteJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteError writes an Elasticsearch-compatible error response.
func WriteError(w http.ResponseWriter, status int, errType, reason string) {
	body := map[string]interface{}{
		"error": map[string]interface{}{
			"root_cause": []interface{}{
				map[string]interface{}{
					"type":   errType,
					"reason": reason,
				},
			},
			"type":   errType,
			"reason": reason,
		},
		"status": status,
	}
	WriteJSON(w, status, body)
}

// WriteUnsupported writes a 501 Not Implemented response for unsupported features.
func WriteUnsupported(w http.ResponseWriter, feature string) {
	WriteError(w, http.StatusNotImplemented, "not_implemented_exception", feature+" is not supported")
}
