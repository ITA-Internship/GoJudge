//go:build integration

// Package api_test holds end-to-end tests of the HTTP API: the real
// application against a real PostgreSQL.
package api_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/app"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// meResponse is the GET /api/v1/me body as a client sees it. It is declared here
// on purpose, so that renaming a JSON field in the handler fails the test.
type meResponse struct {
	ID          string  `json:"id"`
	Email       *string `json:"email"`
	DisplayName *string `json:"display_name"`
	Role        string  `json:"role"`
}

// getMe calls GET /api/v1/me with the token and expects a successful response.
func getMe(t *testing.T, baseURL, token string) meResponse {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, baseURL+"/api/v1/me", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/v1/me: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}

	var body meResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return body
}

func TestMe_FirstRequestProvisionsLearner(t *testing.T) {
	// Arrange
	pool := newTestDatabase(t)
	idp := newFakeAuth0(t)
	srv, err := app.NewServer(httpserver.DefaultConfig(),
		auth0.DefaultConfig(idp.issuer, audience), pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("build server: %v", err)
	}
	api := httptest.NewServer(srv.Handler())
	t.Cleanup(api.Close)
	token := idp.token(t, "auth0|alice", "alice@example.com", "Alice")

	// Act
	first := getMe(t, api.URL, token)
	second := getMe(t, api.URL, token)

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
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Errorf("users rows = %d, want 1", count)
	}
}
