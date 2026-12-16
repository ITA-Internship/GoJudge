//go:build integration

package middleware_test

// Integration test: role resolution backed by PostgreSQL (F01-02a, issue #77).
//
// TODO(F01-02a): blocked until the team picks one user model
// (internal/core/user from PR #80 vs internal/domain/user from PR #74/#99).
// Plan: create a learner in the test database, call an administrator route
// through Authenticate + the role middleware -> 403; UPDATE the role to
// administrator -> the next request gets 200 (proves no role caching).
