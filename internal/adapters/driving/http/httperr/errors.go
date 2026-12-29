package httperr

import (
	"encoding/json/v2"
	"net/http"
)

const (
	CodeUnauthorized         = "unauthorized"
	CodeForbidden            = "forbidden"
	CodeServiceUnavailable   = "service_unavailable"
	CodeValidation           = "validation_error"
	CodeNotFound             = "not_found"
	CodeSubmissionInProgress = "submission_in_progress"
	CodePayloadTooLarge      = "payload_too_large"
	CodeInternal             = "internal_error"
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
	_ = json.MarshalWrite(w, envelope{
		Error: body{
			Code:    code,
			Message: message,
		},
	})
}
