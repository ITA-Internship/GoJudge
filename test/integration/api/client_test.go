//go:build integration

package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httputil"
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

// meResult is whatever the API answered, success or refusal.
type meResult struct {
	Status  int
	Profile meResponse // filled on 200
	Code    string     // error code, filled otherwise
	Raw     string     // status line, headers and body, for leak checks
}

// callMe calls GET /api/v1/me; an empty token sends no Authorization header.
// An error means the call itself failed, not that the API refused it. It never
// touches t, so it is safe to use from any goroutine.
func callMe(ctx context.Context, baseURL, token string) (meResult, error) {
	var result meResult
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/me", nil)
	if err != nil {
		return result, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	// DumpResponse reads the body and puts it back, so it can still be decoded.
	dump, err := httputil.DumpResponse(res, true)
	if err != nil {
		return result, err
	}
	result.Status, result.Raw = res.StatusCode, string(dump)

	if res.StatusCode == http.StatusOK {
		return result, json.NewDecoder(res.Body).Decode(&result.Profile)
	}
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	// The status alone is already a useful answer, so a bad body is not fatal.
	_ = json.NewDecoder(res.Body).Decode(&envelope)
	result.Code = envelope.Error.Code
	return result, nil
}

// getMe expects success and returns the profile. Use it only from the test
// goroutine.
func getMe(t *testing.T, baseURL, token string) meResponse {
	t.Helper()
	result, err := callMe(t.Context(), baseURL, token)
	if err != nil {
		t.Fatalf("GET /api/v1/me: %v", err)
	}
	if result.Status != http.StatusOK {
		t.Fatalf("GET /api/v1/me: status %d, code %q", result.Status, result.Code)
	}
	return result.Profile
}

// valueOf renders an optional field for failure messages.
func valueOf(s *string) string {
	if s == nil {
		return "null"
	}
	return *s
}
