// Package routes mounts the API routes with their access policy
// (F01-02b, issue #86).
//
// The policy is deny by default: a route needs a valid token unless it is in
// PublicRoutes.
package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// Middleware is the usual net/http middleware shape.
type Middleware = func(http.Handler) http.Handler

// PublicRoutes is the explicit allow-list of routes that need no token
// (#86 AC-01). Every other route must require a valid token (#86 AC-05).
var PublicRoutes = []string{
	http.MethodGet + " " + httpserver.LivenessPath,
	http.MethodGet + " " + httpserver.ReadinessPath,
}

// IsPublic reports whether the route is in PublicRoutes.
func IsPublic(method, pattern string) bool {
	route := method + " " + pattern

	for _, public := range PublicRoutes {
		if route == public {
			return true
		}
	}

	return false
}

// Handlers are the API handlers that Register mounts.
type Handlers struct {
	Me http.Handler
}

// Register mounts the API routes on r.
//
// authenticate is middleware.Authenticate. It answers 401 when the token is
// missing or invalid and puts the user, with the role read from PostgreSQL,
// in the request context.
func Register(r chi.Router, authenticate Middleware, h Handlers) {
	// Any authenticated user, whatever the role.
	r.Group(func(r chi.Router) {
		r.Use(authenticate)

		r.Method(http.MethodGet, "/api/v1/me", h.Me)
	})

	// Administrator-only endpoints go into their own group once they exist:
	//
	//	r.Group(func(r chi.Router) {
	//		r.Use(authenticate)
	//		r.Use(middleware.RequireRole(logger, user.RoleAdministrator))
	//		...
	//	})
	//
	// Public endpoints are added to PublicRoutes and registered outside the
	// groups above.
}
