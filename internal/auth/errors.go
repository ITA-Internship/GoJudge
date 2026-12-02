package auth

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	// ErrMissingSubject indicates that a validated token has no usable subject claim.
	ErrMissingSubject = errors.New("auth: token subject is missing or invalid")
	// ErrJWKSUnavailable indicates that signing keys cannot be fetched and no usable cached key exists.
	ErrJWKSUnavailable = errors.New("auth: signing keys unavailable")
)

const (
	ErrorCodeUnauthorized       = "unauthorized"
	ErrorCodeServiceUnavailable = "service_unavailable"
)

const (
	ReasonMissingToken            = "missing_token"
	ReasonInvalidScheme           = "invalid_scheme"
	ReasonTokenExpired            = "token_expired"
	ReasonInvalidSignature        = "invalid_signature"
	ReasonInvalidIssuer           = "invalid_issuer"
	ReasonInvalidAudience         = "invalid_audience"
	ReasonMissingSubject          = "missing_subject"
	ReasonInvalidToken            = "invalid_token"
	ReasonJWKSUnavailable         = "jwks_unavailable"
	ReasonProvisioningUnavailable = "provisioning_unavailable"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError writes a JSON error response using the standard error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}
