// Package routes registers API routes together with their access policy
// (F01-02b, issue #86).
package routes

// Requirements: SPEC-F01 FR-12, AC-17; issue #86 AC-01..AC-06.
//
// TODO(F01-02b):
//   - inventory every route: health endpoints (internal/httpserver),
//     /api/v1/me, catalogue and problem details (public, SPEC-F02 FR-07);
//   - an access policy type whose zero value is rejected, never "open";
//   - a registrar that wraps each route with the middleware its policy
//     needs and refuses a route without a valid policy (not reachable);
//   - a check that walks all router routes (chi.Walk) and fails on any
//     route without a policy;
//   - wire it in cmd/gojudge/main.go and keep api/openapi.yaml in line
//     (security: [] for public operations).
