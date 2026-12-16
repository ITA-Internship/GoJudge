// Package routes registers API routes together with their access policy
// (SPEC-F01 FR-12, AC-17; F01-02b).
package routes

import (
	"errors"
	"fmt"
	"net/http"
)

// Access is the access policy of one route.
type Access string

const (
	// Public routes need no token.
	Public Access = "public"
	// Authenticated routes need a valid token; any role is enough.
	Authenticated Access = "authenticated"
	// Administrator routes need the administrator role.
	Administrator Access = "administrator"
)

// ErrNoPolicy means a route has no valid access policy.
var ErrNoPolicy = errors.New("routes: route has no access policy")

// Valid reports whether a is a known policy. The zero value "" is not valid,
// so a forgotten policy never means "open".
func (a Access) Valid() bool {
	switch a {
	case Public, Authenticated, Administrator:
		return true
	}
	return false
}

// Route is one API route with its access policy.
type Route struct {
	Method  string
	Pattern string
	Access  Access
	Handler http.Handler
}

// Validate checks that the route is complete and has a valid policy.
func (r Route) Validate() error {
	if r.Method == "" || r.Pattern == "" || r.Handler == nil {
		return fmt.Errorf("routes: incomplete route %q %q", r.Method, r.Pattern)
	}
	if !r.Access.Valid() {
		return fmt.Errorf("%w: %s %s", ErrNoPolicy, r.Method, r.Pattern)
	}
	return nil
}
