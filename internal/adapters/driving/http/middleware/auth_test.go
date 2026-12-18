package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

type stubAuthenticator struct {
	calls     int
	lastToken string
	user      user.User
	err       error
}

func (s *stubAuthenticator) Authenticate(_ context.Context, rawToken string) (user.User, error) {
	s.calls++
	s.lastToken = rawToken
	if s.err != nil {
		return user.User{}, s.err
	}
	return s.user, nil
}

type decodedErrorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func TestAuthenticate_ValidBearerToken(t *testing.T) {
	email := "learner@example.com"
	name := "Jane Learner"
	wantUser := user.User{
		ID:          "6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c",
		Email:       &email,
		DisplayName: &name,
		Role:        user.RoleLearner,
	}
	authenticator := &stubAuthenticator{user: wantUser}

	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)

	var gotUser user.User
	var hasUser bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, hasUser = auth.UserFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	handler := observability.RequestID(Authenticate(authenticator, logger)(next))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer fixture-access-token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !hasUser || gotUser != wantUser {
		t.Fatalf("context user = (%+v, %v), want (%+v, true)", gotUser, hasUser, wantUser)
	}
	if authenticator.calls != 1 || authenticator.lastToken != "fixture-access-token" {
		t.Fatalf("authenticator calls=%d token=%q, want 1 and fixture-access-token", authenticator.calls, authenticator.lastToken)
	}
	assertNoSecretsInLogs(t, logBuf.String(), "fixture-access-token", "Bearer ", email)
}

func TestAuthenticate_HeaderFailures(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		forbidden  string
		wantReason string
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantReason: ReasonMissingToken,
		},
		{
			name:       "non-bearer scheme",
			authHeader: "Basic dXNlcjpwYXNz",
			forbidden:  "dXNlcjpwYXNz",
			wantReason: ReasonInvalidScheme,
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer   ",
			wantReason: ReasonInvalidScheme,
		},
		{
			name:       "bearer token with whitespace",
			authHeader: "Bearer token part2",
			forbidden:  "token part2",
			wantReason: ReasonInvalidScheme,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			authenticator := &stubAuthenticator{}
			var logBuf bytes.Buffer
			logger := observability.NewLogger(&logBuf, slog.LevelDebug)

			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			handler := observability.RequestID(Authenticate(authenticator, logger)(next))

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
			if nextCalled || authenticator.calls != 0 {
				t.Fatalf("nextCalled=%v calls=%d, want false and 0", nextCalled, authenticator.calls)
			}

			var env decodedErrorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error.Code != httperr.CodeUnauthorized || env.Error.Message != "Authentication required." {
				t.Fatalf("error envelope = %+v, want unauthorized", env.Error)
			}

			entry := decodeSingleLogLine(t, logBuf.String())
			if got := entry["reason_code"]; got != tc.wantReason {
				t.Fatalf("reason_code = %v, want %q", got, tc.wantReason)
			}
			reqID := rec.Header().Get(observability.RequestIDHeader)
			if got := entry["request_id"]; got != reqID || reqID == "" {
				t.Fatalf("request_id = %v, want %q", got, reqID)
			}
			assertNoSecretsInLogs(t, logBuf.String(), tc.forbidden, "Bearer ")
		})
	}
}

func TestAuthenticate_ErrorMapping(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
		wantReason  string
	}{
		{
			name:        "expired token",
			err:         auth.ErrTokenExpired,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonTokenExpired,
		},
		{
			name:        "invalid signature",
			err:         auth.ErrInvalidSignature,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonInvalidSignature,
		},
		{
			name:        "invalid issuer",
			err:         auth.ErrInvalidIssuer,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonInvalidIssuer,
		},
		{
			name:        "invalid audience",
			err:         auth.ErrInvalidAudience,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonInvalidAudience,
		},
		{
			name:        "missing subject",
			err:         auth.ErrMissingSubject,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonMissingSubject,
		},
		{
			name:        "invalid token",
			err:         auth.ErrInvalidToken,
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonInvalidToken,
		},
		{
			name:        "unexpected error defaults to invalid token",
			err:         errors.New("raw parser detail secret"),
			wantStatus:  http.StatusUnauthorized,
			wantCode:    httperr.CodeUnauthorized,
			wantMessage: "Authentication required.",
			wantReason:  ReasonInvalidToken,
		},
		{
			name:        "JWKS unavailable",
			err:         auth.ErrJWKSUnavailable,
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    httperr.CodeServiceUnavailable,
			wantMessage: "Authentication service unavailable.",
			wantReason:  ReasonJWKSUnavailable,
		},
		{
			name:        "provisioning unavailable",
			err:         errors.Join(auth.ErrProvisioningUnavailable, errors.New("connection refused")),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    httperr.CodeServiceUnavailable,
			wantMessage: "Authentication service unavailable.",
			wantReason:  ReasonProvisioningUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			authenticator := &stubAuthenticator{err: tc.err}
			var logBuf bytes.Buffer
			logger := observability.NewLogger(&logBuf, slog.LevelDebug)

			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			handler := observability.RequestID(Authenticate(authenticator, logger)(next))

			rawTok := "opaque-bearer-token-value"
			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			req.Header.Set("Authorization", "Bearer "+rawTok)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if nextCalled {
				t.Fatal("next handler must not be called on authentication failure")
			}

			var env decodedErrorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error.Code != tc.wantCode || env.Error.Message != tc.wantMessage {
				t.Fatalf("error = %+v, want (%q, %q)", env.Error, tc.wantCode, tc.wantMessage)
			}

			entry := decodeSingleLogLine(t, logBuf.String())
			if got := entry["reason_code"]; got != tc.wantReason {
				t.Fatalf("reason_code = %v, want %q", got, tc.wantReason)
			}
			assertNoSecretsInLogs(t, logBuf.String(), rawTok, "Bearer ", "connection refused", "raw parser detail secret")
		})
	}
}

func TestAuthenticate_NilLoggerDoesNotPanic(t *testing.T) {
	authenticator := &stubAuthenticator{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rec := httptest.NewRecorder()

	Authenticate(authenticator, nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func decodeSingleLogLine(t *testing.T, raw string) map[string]any {
	t.Helper()

	line := strings.TrimSpace(raw)
	if line == "" {
		t.Fatal("expected structured log line, got empty output")
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("unmarshal log line %q: %v", line, err)
	}
	return entry
}

func assertNoSecretsInLogs(t *testing.T, logs string, forbidden ...string) {
	t.Helper()

	for _, secret := range forbidden {
		if secret != "" && strings.Contains(logs, secret) {
			t.Fatalf("sensitive value %q leaked into logs: %s", secret, logs)
		}
	}
}
