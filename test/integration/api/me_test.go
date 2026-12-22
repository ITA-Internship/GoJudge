//go:build integration

// Package api_test holds end-to-end tests of the HTTP API: the real
// application against a real PostgreSQL.
package api_test

import (
	"context"
	"encoding/json"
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

// fetchMe calls GET /api/v1/me and expects a successful response. It never
// touches t, so it is safe to use from any goroutine.
func fetchMe(ctx context.Context, baseURL, token string) (meResponse, error) {
	var body meResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/me", nil)
	if err != nil {
		return body, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return body, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return body, fmt.Errorf("status = %d, want 200", res.StatusCode)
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
