package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name       string
		allowed    []user.Role
		caller     *user.User // nil: no user in the context
		wantStatus int
		wantCalled bool
	}{
		{
			name:       "administrator route, administrator",
			allowed:    []user.Role{user.RoleAdministrator},
			caller:     &user.User{ID: "u1", Role: user.RoleAdministrator},
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
		{
			name:       "administrator route, learner",
			allowed:    []user.Role{user.RoleAdministrator},
			caller:     &user.User{ID: "u2", Role: user.RoleLearner},
			wantStatus: http.StatusForbidden,
			wantCalled: false,
		},
		{
			name:       "administrator route, no user",
			allowed:    []user.Role{user.RoleAdministrator},
			caller:     nil,
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tt.caller != nil {
				req = req.WithContext(auth.WithUser(req.Context(), *tt.caller))
			}
			rec := httptest.NewRecorder()

			middleware.RequireRole(tt.allowed...)(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if called != tt.wantCalled {
				t.Errorf("handler called = %v, want %v", called, tt.wantCalled)
			}
		})
	}
}
