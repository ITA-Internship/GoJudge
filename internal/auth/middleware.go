package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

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

func logAuthFailure(ctx context.Context, logger *slog.Logger, reason string) {
	if logger == nil {
		return
	}
	logger.WarnContext(ctx, "authentication failed",
		slog.String("reason_code", reason),
		slog.String("request_id", observability.RequestIDFromContext(ctx)),
	)
}

// Middleware validates the Bearer access token, provisions or loads the local user,
// and stores it in the request context before calling the next handler.
func Middleware(v TokenValidator, provisioner UserProvisioner, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken, reason, ok := extractBearerToken(r.Header.Get("Authorization"))
			if !ok {
				logAuthFailure(r.Context(), logger, reason)
				WriteError(w, http.StatusUnauthorized, ErrorCodeUnauthorized, "Authentication required.")
				return
			}

			claims, err := v.ValidateToken(r.Context(), rawToken)
			if err != nil {
				reason := classifyValidationError(err)
				logAuthFailure(r.Context(), logger, reason)
				if errors.Is(err, ErrJWKSUnavailable) {
					WriteError(w, http.StatusServiceUnavailable, ErrorCodeServiceUnavailable, "Authentication service unavailable.")
					return
				}
				WriteError(w, http.StatusUnauthorized, ErrorCodeUnauthorized, "Authentication required.")
				return
			}

			user, err := provisioner.Provision(r.Context(), claims)
			if err != nil {
				logAuthFailure(r.Context(), logger, ReasonProvisioningUnavailable)
				WriteError(w, http.StatusServiceUnavailable, ErrorCodeServiceUnavailable, "Authentication service unavailable.")
				return
			}

			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
		})
	}
}
