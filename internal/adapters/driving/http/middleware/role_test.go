package middleware

import (
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

func TestRequireRole(t *testing.T) {
	admin := &user.User{ID: "admin-1", Role: user.RoleAdministrator}
	learner := &user.User{ID: "learner-1", Role: user.RoleLearner}
	adminOnly := []user.Role{user.RoleAdministrator}
	bothRoles := []user.Role{user.RoleLearner, user.RoleAdministrator}

	tests := []struct {
		name       string
		allowed    []user.Role
		caller     *user.User // nil: no user in the context
		target     string
		wantStatus int
		wantCode   string // "" when the request is allowed
		wantMsg    string
		wantReason string
		wantLevel  string
	}{
		{name: "administrator allowed", allowed: adminOnly, caller: admin, target: "/test", wantStatus: http.StatusOK},
		{name: "learner allowed by two roles", allowed: bothRoles, caller: learner, target: "/test", wantStatus: http.StatusOK},
		{
			name: "learner denied", allowed: adminOnly, caller: learner, target: "/test",
			wantStatus: http.StatusForbidden, wantCode: httperr.CodeForbidden, wantMsg: httperr.MessageForbidden, wantReason: ReasonRoleNotAllowed, wantLevel: "WARN",
		},
		{
			name: "role in query is ignored", allowed: adminOnly, caller: learner, target: "/test?role=administrator",
			wantStatus: http.StatusForbidden, wantCode: httperr.CodeForbidden, wantMsg: httperr.MessageForbidden, wantReason: ReasonRoleNotAllowed, wantLevel: "WARN",
		},
		{
			name: "user with unknown role denied", allowed: bothRoles, caller: &user.User{ID: "x-1", Role: "admin"}, target: "/test",
			wantStatus: http.StatusForbidden, wantCode: httperr.CodeForbidden, wantMsg: httperr.MessageForbidden, wantReason: ReasonRoleNotAllowed, wantLevel: "WARN",
		},
		{
			name: "user without ID denied", allowed: adminOnly, caller: &user.User{Role: user.RoleLearner}, target: "/test",
			wantStatus: http.StatusForbidden, wantCode: httperr.CodeForbidden, wantMsg: httperr.MessageForbidden, wantReason: ReasonRoleNotAllowed, wantLevel: "WARN",
		},
		{
			name: "no user", allowed: adminOnly, target: "/test",
			wantStatus: http.StatusUnauthorized, wantCode: httperr.CodeUnauthorized, wantMsg: httperr.MessageAuthenticationRequired, wantReason: ReasonNoAuthenticatedUser, wantLevel: "ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			logger := observability.NewLogger(&logBuf, slog.LevelDebug)

			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			req.Header.Set("Authorization", "Bearer secret-token")
			if tt.caller != nil {
				req = req.WithContext(auth.WithUser(req.Context(), *tt.caller))
			}
			rec := httptest.NewRecorder()

			handler := observability.RequestID(RequireRole(logger, tt.allowed...)(next))
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			assertNoSecretsInLogs(t, logBuf.String(), "secret-token", "Bearer")

			if tt.wantCode == "" {
				if !called {
					t.Error("handler was not called")
				}
				if logBuf.Len() != 0 {
					t.Errorf("unexpected log output: %s", logBuf.String())
				}
				return
			}

			if called {
				t.Error("handler was called for a denied request")
			}

			var body decodedErrorEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal body %q: %v", rec.Body.String(), err)
			}
			if body.Error.Code != tt.wantCode {
				t.Errorf("error code = %q, want %q", body.Error.Code, tt.wantCode)
			}
			if body.Error.Message != tt.wantMsg {
				t.Errorf("error message = %q, want %q", body.Error.Message, tt.wantMsg)
			}

			entry := decodeSingleLogLine(t, logBuf.String())
			if got := entry["msg"]; got != "authorization denied" {
				t.Errorf("msg = %v, want %q", got, "authorization denied")
			}
			if got := entry["level"]; got != tt.wantLevel {
				t.Errorf("level = %v, want %q", got, tt.wantLevel)
			}
			if got := entry["reason_code"]; got != tt.wantReason {
				t.Errorf("reason_code = %v, want %q", got, tt.wantReason)
			}
			if got := entry["request_id"]; got != rec.Header().Get(observability.RequestIDHeader) {
				t.Errorf("request_id = %v, want the response request ID", got)
			}
			userID, hasUserID := entry["user_id"]
			switch {
			case (tt.caller == nil || tt.caller.ID == "") && hasUserID:
				t.Errorf("user_id = %v, want no user_id field", userID)
			case tt.caller != nil && tt.caller.ID != "" && userID != tt.caller.ID:
				t.Errorf("user_id = %v, want %q", userID, tt.caller.ID)
			}
		})
	}
}

func TestRequireRole_AfterAuthenticate(t *testing.T) {
	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)
	authenticator := NewMockAuthenticator(t)
	authenticator.EXPECT().Authenticate(mock.Anything, "secret-token").
		Return(user.User{ID: "learner-1", Role: user.RoleLearner}, nil).Once()
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("handler was called for a learner")
	})
	handler := Authenticate(authenticator, logger)(RequireRole(logger, user.RoleAdministrator)(next))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	assertNoSecretsInLogs(t, logBuf.String(), "secret-token")

	entry := decodeSingleLogLine(t, logBuf.String())
	if entry["reason_code"] != ReasonRoleNotAllowed || entry["user_id"] != "learner-1" {
		t.Errorf("log entry = %v, want reason_code %q and user_id %q", entry, ReasonRoleNotAllowed, "learner-1")
	}
}

func TestRequireRole_NilLoggerDoesNotPanic(t *testing.T) {
	handler := RequireRole(nil, user.RoleAdministrator)(http.NotFoundHandler())
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireRole_PanicsOnBadWiring(t *testing.T) {
	tests := []struct {
		name  string
		roles []user.Role
	}{
		{name: "no roles"},
		{name: "unknown role", roles: []user.Role{"admin"}},
		{name: "empty role", roles: []user.Role{""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("RequireRole did not panic")
				}
			}()
			RequireRole(nil, tt.roles...)
		})
	}
}
