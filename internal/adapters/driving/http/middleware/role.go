package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

// Reason codes for denied authorization (SPEC-F01 FR-17, AC-19).
const (
	ReasonNoAuthenticatedUser = "no_authenticated_user"
	ReasonRoleNotAllowed      = "role_not_allowed"
)

// RequireRole lets a request through only when the authenticated user holds
// one of roles (SPEC-F01 FR-11, FR-12). It must run after Authenticate,
// which stores the user, with the role read from PostgreSQL, in the request
// context.
//
//   - no user in the context: 401 unauthorized;
//   - a role that is not allowed: 403 forbidden.
//
// Every denial is logged with a reason code and, when known, the user ID: a
// missing user at ERROR (Authenticate is not in front), a role that is not
// allowed at WARN. A nil logger disables logging.
//
// RequireRole panics when roles is empty or contains an unknown role, so that a
// wiring mistake stops the application at start-up.
func RequireRole(logger *slog.Logger, roles ...user.Role) func(http.Handler) http.Handler {
	mustBeKnownRoles(roles)
	allowed := slices.Clone(roles)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := auth.UserFromContext(r.Context())
			if !ok {
				// Authenticate rejects such requests itself, so reaching this point
				// means Authenticate is missing in front of RequireRole.
				logDenied(r.Context(), logger, slog.LevelError, ReasonNoAuthenticatedUser)
				httperr.Write(w, http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired)
				return
			}
			if !slices.Contains(allowed, u.Role) {
				logDenied(r.Context(), logger, slog.LevelWarn, ReasonRoleNotAllowed, userIDAttrs(u.ID)...)
				httperr.Write(w, http.StatusForbidden, httperr.CodeForbidden, httperr.MessageForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func mustBeKnownRoles(roles []user.Role) {
	if len(roles) == 0 {
		panic("middleware: RequireRole needs at least one role")
	}
	for _, role := range roles {
		if !role.Valid() {
			panic(fmt.Sprintf("middleware: RequireRole: unknown role %q", role))
		}
	}
}

func userIDAttrs(id string) []slog.Attr {
	if id == "" {
		return nil
	}
	return []slog.Attr{slog.String("user_id", id)}
}

func logDenied(ctx context.Context, logger *slog.Logger, level slog.Level, reason string, attrs ...slog.Attr) {
	if logger == nil {
		return
	}
	attrs = append([]slog.Attr{
		slog.String("reason_code", reason),
		slog.String("request_id", observability.RequestIDFromContext(ctx)),
	}, attrs...)
	logger.LogAttrs(ctx, level, "authorization denied", attrs...)
}
