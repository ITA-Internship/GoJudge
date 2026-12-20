package httperr

import (
	"encoding/json"
	"net/http"
)

const (
	CodeUnauthorized       = "unauthorized"
	CodeForbidden          = "forbidden"
	CodeServiceUnavailable = "service_unavailable"
)

// Messages shared by several handlers.
const (
	MessageAuthenticationRequired = "Authentication required."
	MessageForbidden              = "You do not have permission to perform this action."
)

type envelope struct {
	Error body `json:"error"`
}

type body struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Write writes a JSON error response using the standard error envelope.
func Write(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{
		Error: body{
			Code:    code,
			Message: message,
		},
	})
}
