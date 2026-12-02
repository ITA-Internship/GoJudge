package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		code    string
		message string
	}{
		{
			name:    "unauthorized",
			status:  http.StatusUnauthorized,
			code:    ErrorCodeUnauthorized,
			message: "Authentication required.",
		},
		{
			name:    "service unavailable",
			status:  http.StatusServiceUnavailable,
			code:    ErrorCodeServiceUnavailable,
			message: "Authentication service unavailable.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteError(rec, tc.status, tc.code, tc.message)

			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want %q", got, "application/json")
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want %q", got, "no-store")
			}

			var body errorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode JSON body: %v", err)
			}
			if body.Error.Code != tc.code {
				t.Fatalf("error.code = %q, want %q", body.Error.Code, tc.code)
			}
			if body.Error.Message != tc.message {
				t.Fatalf("error.message = %q, want %q", body.Error.Message, tc.message)
			}
		})
	}
}
