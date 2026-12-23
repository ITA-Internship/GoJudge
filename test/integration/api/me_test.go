//go:build integration

// Package api_test holds end-to-end tests of the HTTP API: the real
// application against a real PostgreSQL.
package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// meResponse is the GET /api/v1/me body as a client sees it. It is declared here
// on purpose, so that renaming a JSON field in the handler fails the test.
type meResponse struct {
	ID          string  `json:"id"`
	Email       *string `json:"email"`
	DisplayName *string `json:"display_name"`
	Role        string  `json:"role"`
}

// apiError is a refusal returned by the API.
type apiError struct {
	Status int
	Code   string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("status %d, code %q", e.Status, e.Code)
}

// fetchMe calls GET /api/v1/me; an empty token sends no Authorization header.
// A response other than 200 is returned as *apiError. It never touches t, so it
// is safe to use from any goroutine.
func fetchMe(ctx context.Context, baseURL, token string) (meResponse, error) {
	var body meResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/me", nil)
	if err != nil {
		return body, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return body, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var envelope struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		// The status alone is already a useful failure, so a bad body is not fatal.
		_ = json.NewDecoder(res.Body).Decode(&envelope)
		return body, &apiError{Status: res.StatusCode, Code: envelope.Error.Code}
	}
	return body, json.NewDecoder(res.Body).Decode(&body)
}

// getMe is fetchMe for the test goroutine: it fails the test on any error.
func getMe(t *testing.T, baseURL, token string) meResponse {
	t.Helper()
	body, err := fetchMe(t.Context(), baseURL, token)
	if err != nil {
		t.Fatalf("GET /api/v1/me: %v", err)
	}
	return body
}

// Parallel first requests of one new user must end up with a single row
// (SPEC-F01, idempotent provisioning).
func TestMe_ConcurrentFirstRequestsCreateOneUser(t *testing.T) {
	// Arrange
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", nil)

	const requests = 10
	start := make(chan struct{})
	ids := make([]string, requests)
	errs := make([]error, requests)

	// Act
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			<-start // Wait, so that all requests are sent together.
			body, err := fetchMe(t.Context(), api.url, token)
			ids[i], errs[i] = body.ID, err
		})
	}
	close(start)
	wg.Wait()

	// Assert
	for i := range requests {
		if errs[i] != nil {
			t.Fatalf("request %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Errorf("request %d: id = %s, want %s", i, ids[i], ids[0])
		}
	}

	var count int
	if err := api.pool.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Errorf("users rows = %d, want 1", count)
	}
}

func TestMe_FirstRequestProvisionsLearner(t *testing.T) {
	// Arrange
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", map[string]any{
		"email": "alice@example.com",
		"name":  "Alice",
	})

	// Act
	first := getMe(t, api.url, token)
	second := getMe(t, api.url, token)

	// Assert
	if first.Role != "learner" {
		t.Errorf("role = %q, want learner", first.Role)
	}
	if first.Email == nil || *first.Email != "alice@example.com" {
		t.Errorf("email = %v, want alice@example.com", first.Email)
	}
	if first.DisplayName == nil || *first.DisplayName != "Alice" {
		t.Errorf("display_name = %v, want Alice", first.DisplayName)
	}
	if second.ID != first.ID {
		t.Errorf("second id = %s, want %s", second.ID, first.ID)
	}

	var count int
	if err := api.pool.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Errorf("users rows = %d, want 1", count)
	}
}

// The role comes from the users table, never from the token (SPEC-F01 AC-12).
// Which source is authoritative is still open there (OQ-1).
func TestMe_RoleComesFromDatabaseNotToken(t *testing.T) {
	api := newTestAPI(t)
	// Forged role claim (name taken from the SPK-02 spike; our tenant does not
	// issue it). It must not grant anything.
	token := api.idp.token(t, "auth0|mallory", map[string]any{
		"https://gojudge-api/roles": []string{"administrator"},
	})

	first := getMe(t, api.url, token)
	if first.Role != "learner" {
		t.Errorf("role with forged claim = %q, want learner", first.Role)
	}

	if _, err := api.pool.Exec(t.Context(),
		"UPDATE users SET role = 'administrator' WHERE id = $1", first.ID); err != nil {
		t.Fatalf("promote user: %v", err)
	}

	second := getMe(t, api.url, token)
	if second.Role != "administrator" {
		t.Errorf("role after database change = %q, want administrator", second.Role)
	}
}

// Every caller gets their own profile only.
func TestMe_ReturnsOnlyCallersOwnProfile(t *testing.T) {
	api := newTestAPI(t)
	aliceToken := api.idp.token(t, "auth0|alice", map[string]any{"email": "alice@example.com"})
	bobToken := api.idp.token(t, "auth0|bob", map[string]any{"email": "bob@example.com"})

	alice := getMe(t, api.url, aliceToken)
	bob := getMe(t, api.url, bobToken)
	// Ask again once two users are stored: a lookup that ignores the caller
	// would be invisible while the table has a single row.
	aliceAgain := getMe(t, api.url, aliceToken)

	if bob.ID == alice.ID {
		t.Errorf("second caller got the first caller's profile: both have id %s", bob.ID)
	}
	if bob.Email == nil || *bob.Email != "bob@example.com" {
		t.Errorf("second caller got a foreign or empty email: %s, want bob@example.com", valueOf(bob.Email))
	}
	if aliceAgain.ID != alice.ID {
		t.Errorf("first caller got another profile after a second user appeared: id %s, was %s",
			aliceAgain.ID, alice.ID)
	}
	if aliceAgain.Email == nil || *aliceAgain.Email != "alice@example.com" {
		t.Errorf("first caller got a foreign or empty email after a second user appeared: %s, want alice@example.com",
			valueOf(aliceAgain.Email))
	}
}

// A new claim value is stored, and a missing claim never erases a stored one.
func TestMe_ProfileFollowsTokenWithoutLosingData(t *testing.T) {
	api := newTestAPI(t)
	before := api.idp.token(t, "auth0|alice", map[string]any{"email": "old@example.com", "name": "Alice"})
	changed := api.idp.token(t, "auth0|alice", map[string]any{"email": "new@example.com"}) // no name

	getMe(t, api.url, before)
	updated := getMe(t, api.url, changed)

	// Read the table: the response alone would look right even if nothing was saved.
	var email, name *string
	err := api.pool.QueryRow(t.Context(),
		"SELECT email, display_name FROM users WHERE id = $1", updated.ID).Scan(&email, &name)
	if err != nil {
		t.Fatalf("read stored profile: %v", err)
	}

	if got := valueOf(email); got != "new@example.com" {
		t.Errorf("changed email was not saved: stored %s, want new@example.com", got)
	}
	if got := valueOf(name); got != "Alice" {
		t.Errorf("token without name erased or changed the stored one: %s, want Alice", got)
	}
}

// A request that fails authentication must not create a user.
func TestMe_UnauthenticatedRequestsCreateNoUser(t *testing.T) {
	api := newTestAPI(t)
	// A second issuer has its own key. Posing as the real one, it produces tokens
	// that are correct in everything but the signature.
	forger := newFakeAuth0(t)
	forger.issuer = api.idp.issuer

	tests := []struct{ name, token string }{
		{"no token", ""},
		{"forged signature", forger.token(t, "auth0|mallory", nil)},
	}
	for _, tc := range tests {
		_, err := fetchMe(t.Context(), api.url, tc.token)

		var refusal *apiError
		if !errors.As(err, &refusal) {
			t.Errorf("%s: request was not refused, error = %v", tc.name, err)
			continue
		}
		if refusal.Status != http.StatusUnauthorized || refusal.Code != "unauthorized" {
			t.Errorf("%s: got %v, want status 401 with code unauthorized", tc.name, refusal)
		}
	}

	var count int
	if err := api.pool.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 0 {
		t.Errorf("rejected requests created %d users, want 0", count)
	}
}

// valueOf renders an optional field for failure messages.
func valueOf(s *string) string {
	if s == nil {
		return "null"
	}
	return *s
}
