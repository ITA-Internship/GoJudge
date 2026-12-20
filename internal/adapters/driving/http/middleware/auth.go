package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/observability"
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

// Authenticate extracts the Bearer access token, authenticates the caller through
// the application service, and stores the resolved user in the request context.
func Authenticate(authenticator auth.Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken, reason, ok := extractBearerToken(r.Header.Get("Authorization"))
			if !ok {
				logAuthFailure(r.Context(), logger, reason)
				httperr.Write(w, http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired)
				return
			}

			u, err := authenticator.Authenticate(r.Context(), rawToken)
			if err != nil {
				status, code, message, reason := classifyAuthError(err)
				logAuthFailure(r.Context(), logger, reason)
				httperr.Write(w, status, code, message)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), u)))
		})
	}
}

func extractBearerToken(header string) (token string, reason string, ok bool) {
	if header == "" {
		return "", ReasonMissingToken, false
	}
	scheme, rest, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", ReasonInvalidScheme, false
	}
	token = strings.TrimSpace(rest)
	if token == "" || strings.ContainsAny(token, " \t") {
		return "", ReasonInvalidScheme, false
	}
	return token, "", true
}

func classifyAuthError(err error) (status int, code, message, reason string) {
	switch {
	case errors.Is(err, auth.ErrJWKSUnavailable):
		return http.StatusServiceUnavailable, httperr.CodeServiceUnavailable, "Authentication service unavailable.", ReasonJWKSUnavailable
	case errors.Is(err, auth.ErrProvisioningUnavailable):
		return http.StatusServiceUnavailable, httperr.CodeServiceUnavailable, "Authentication service unavailable.", ReasonProvisioningUnavailable
	case errors.Is(err, auth.ErrTokenExpired):
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonTokenExpired
	case errors.Is(err, auth.ErrInvalidSignature):
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonInvalidSignature
	case errors.Is(err, auth.ErrInvalidIssuer):
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonInvalidIssuer
	case errors.Is(err, auth.ErrInvalidAudience):
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonInvalidAudience
	case errors.Is(err, auth.ErrMissingSubject):
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonMissingSubject
	default:
		return http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired, ReasonInvalidToken
	}
}

func logAuthFailure(ctx context.Context, logger *slog.Logger, reason string) {
	if logger == nil {
		return
	}
	logger.WarnContext(ctx, "authentication failed",
		slog.String("reason_code", reason),
		slog.String("request_id", observability.RequestIDFromContext(ctx)),
	)
}
