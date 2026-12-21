package routes_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/routes"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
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

var ok200 = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

// newAPI builds the router the way the server does: health routes from
// httpserver, then the API routes from routes.Register.
func newAPI() *chi.Mux {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	users := fakeAuthenticator{
		"learner-token": {ID: "u-learner", Role: user.RoleLearner},
		"admin-token":   {ID: "u-admin", Role: user.RoleAdministrator},
	}
	authenticate := middleware.Authenticate(users, logger)

	r := chi.NewRouter()
	r.Get(httpserver.LivenessPath, ok200)
	r.Get(httpserver.ReadinessPath, ok200)

	routes.Register(r, authenticate, routes.Handlers{Me: ok200})

	return r
}

func TestMeAccess(t *testing.T) {
	r := newAPI()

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
			got := statusOf(r, http.MethodGet, "/api/v1/me", tt.token)

			if got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPublicRoutesNeedNoToken(t *testing.T) {
	r := newAPI()

	for _, route := range routesOf(t, r) {
		if !routes.IsPublic(route.method, route.pattern) {
			continue
		}

		got := statusOf(r, route.method, examplePath(route.pattern), "")

		if got == http.StatusUnauthorized {
			t.Errorf("public route %s %s answered 401", route.method, route.pattern)
		}
	}
}

// TestDefaultDenial sends an anonymous request to every route that is not in
// PublicRoutes and expects 401 (#86 AC-02, AC-05). A new endpoint registered
// outside the authenticated group makes this test fail (#86 AC-06).
func TestDefaultDenial(t *testing.T) {
	r := newAPI()

	if open := openProtectedRoutes(t, r); len(open) > 0 {
		t.Errorf("routes reachable without a token: %v", open)
	}
}

// TestDefaultDenialCatchesForgottenRoute checks that the test above really
// fails for a route added outside the authenticated group.
func TestDefaultDenialCatchesForgottenRoute(t *testing.T) {
	r := newAPI()
	r.Get("/api/v1/forgotten", ok200)

	open := openProtectedRoutes(t, r)

	if len(open) != 1 || open[0] != "GET /api/v1/forgotten" {
		t.Errorf("open routes = %v, want [GET /api/v1/forgotten]", open)
	}
}

// openProtectedRoutes returns the routes that are not in PublicRoutes and
// still answer an anonymous request with something other than 401.
func openProtectedRoutes(t *testing.T, r *chi.Mux) []string {
	t.Helper()

	var open []string

	for _, route := range routesOf(t, r) {
		if routes.IsPublic(route.method, route.pattern) {
			continue
		}

		got := statusOf(r, route.method, examplePath(route.pattern), "")

		if got != http.StatusUnauthorized {
			open = append(open, route.method+" "+route.pattern)
		}
	}

	return open
}

type routeInfo struct {
	method  string
	pattern string
}

// routesOf lists every route registered on r.
func routesOf(t *testing.T, r chi.Routes) []routeInfo {
	t.Helper()

	var all []routeInfo

	visit := func(method, pattern string, _ http.Handler, _ ...routes.Middleware) error {
		all = append(all, routeInfo{method: method, pattern: pattern})
		return nil
	}

	if err := chi.Walk(r, visit); err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}

	return all
}

var urlParam = regexp.MustCompile(`\{[^}]*\}`)

// examplePath turns a pattern such as /problems/{id} into /problems/1.
func examplePath(pattern string) string {
	return urlParam.ReplaceAllString(pattern, "1")
}

func statusOf(r http.Handler, method, path, token string) int {
	req := httptest.NewRequest(method, path, nil)

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	return rec.Code
}
