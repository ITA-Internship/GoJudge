package middleware

// Role-based authorisation middleware (F01-02a, issue #77).
//
// Requirements: SPEC-F01 FR-11, FR-12, FR-14, FR-16; AC-10, AC-11, AC-12,
// AC-14, AC-19. It runs after Authenticate and reads the user that
// Authenticate stored in the request context.
//
// TODO(F01-02a):
//   - add the 403 error code from SPEC-F01 §7.1 to httperr and to the
//     ErrorCode enum in api/openapi.yaml;
//   - define reason codes for denied requests (see the Reason* constants in
//     auth.go);
//   - decide the signature: allowed roles, logger;
//   - no authenticated user in the context -> 401;
//   - authenticated user without an allowed role -> 403;
//   - never read a role from the request, never cache roles;
//   - reject invalid wiring (no roles, unknown role) at start-up;
//   - log denials with reason code, request ID and user ID, never a token.
