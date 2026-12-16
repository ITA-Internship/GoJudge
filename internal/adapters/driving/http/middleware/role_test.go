package middleware_test

// Unit tests for the role middleware (F01-02a, issue #77).
//
// TODO(F01-02a): table-driven test with httptest and a next handler that
// records whether it was called. Put the user into the context with
// auth.WithUser; no real Auth0 is needed. Cases:
//   - administrator route, administrator         -> 200, handler called
//   - administrator route, learner               -> 403, handler not called
//   - administrator route, learner, ?role=administrator -> 403 (AC-12)
//   - administrator route, unknown role in the DB -> 403
//   - no user in the context                     -> 401
//   - route for both roles, learner              -> 200
// Also check: the error code in the body, reason_code in the log, and that
// the Authorization header value never appears in the log.
// Also: invalid wiring (no roles, unknown role) fails at start-up.
