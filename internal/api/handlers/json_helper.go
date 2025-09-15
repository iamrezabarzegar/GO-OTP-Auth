package handlers

import (
	"encoding/json"
	"net/http"
)

// writeJSON is a helper for sending JSON responses.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// writeError is a helper for sending standardized error responses.
func writeError(w http.ResponseWriter, status int, message string) {
	errorResponse := map[string]string{"error": message}
	writeJSON(w, status, errorResponse)
}
