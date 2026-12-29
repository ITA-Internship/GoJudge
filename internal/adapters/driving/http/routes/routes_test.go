package routes_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/routes"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// fakeAuthenticator maps a raw token to a user, like the real authenticator
// does after it reads the role from PostgreSQL.
type fakeAuthenticator map[string]user.User

func (f fakeAuthenticator) Authenticate(_ context.Context, rawToken string) (user.User, error) {
	u, ok := f[rawToken]
	if !ok {
		return user.User{}, auth.ErrInvalidToken
	}

	return u, nil
}

// The default-denial policy is tested on the real server in internal/app.
func TestMeAccess(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	users := fakeAuthenticator{
		"learner-token": {ID: "u-learner", Role: user.RoleLearner},
		"admin-token":   {ID: "u-admin", Role: user.RoleAdministrator},
	}
	ok200 := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := chi.NewRouter()
	routes.Register(r, middleware.Authenticate(users, logger), routes.Handlers{Me: ok200})

	tests := []struct {
		name  string
		token string // "" means no Authorization header
		want  int
	}{
		{name: "anonymous", token: "", want: http.StatusUnauthorized},
		{name: "invalid token", token: "bad-token", want: http.StatusUnauthorized},
		{name: "learner", token: "learner-token", want: http.StatusOK},
		{name: "administrator", token: "admin-token", want: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestIsPublic(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		pattern string
		want    bool
	}{
		{name: "liveness", method: http.MethodGet, pattern: "/livez", want: true},
		{name: "readiness", method: http.MethodGet, pattern: "/readyz", want: true},
		{name: "protected route", method: http.MethodGet, pattern: "/api/v1/me", want: false},
		{name: "public path with another method", method: http.MethodPost, pattern: "/livez", want: false},
		{name: "path below a public route", method: http.MethodGet, pattern: "/livez/details", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routes.IsPublic(tt.method, tt.pattern); got != tt.want {
				t.Errorf("IsPublic(%q, %q) = %t, want %t", tt.method, tt.pattern, got, tt.want)
			}
		})
	}
}
