package middleware

import (
	"net/http"
	"slices"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// Reason codes for denied authorisation (SPEC-F01 AC-19).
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
func RequireRole(roles ...user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := auth.UserFromContext(r.Context())
			if !ok {
				httperr.Write(w, http.StatusUnauthorized, httperr.CodeUnauthorized, "Authentication required.")
				return
			}
			if !hasRole(u.Role, roles) {
				httperr.Write(w, http.StatusForbidden, httperr.CodeForbidden, "You do not have permission to perform this action.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// hasRole reports whether role is one of allowed.
func hasRole(role user.Role, allowed []user.Role) bool {
	return slices.Contains(allowed, role)
}
