package app_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/routes"
	"github.com/ITA-Internship/GoJudge/internal/app"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// newRouter returns the router of the real server. The pool connects only on
// first use and the signing keys are fetched only for a token, so anonymous
// requests need neither PostgreSQL nor Auth0.
func newRouter(t *testing.T) chi.Router {
	t.Helper()

	pool, err := pgxpool.New(t.Context(), "postgres://127.0.0.1:1/unused?sslmode=disable")
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	srv, err := app.NewServer(httpserver.DefaultConfig(),
		auth0.DefaultConfig("https://auth.invalid/", "https://gojudge-api"),
		pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("build server: %v", err)
	}

	return srv.Router()
}

// TestDefaultDenial sends an anonymous request to every route of the server
// that is not in routes.PublicRoutes and expects 401 (#86 AC-02, AC-05). A new
// endpoint without authentication makes this test fail (#86 AC-06).
func TestDefaultDenial(t *testing.T) {
	r := newRouter(t)

	if !slices.Contains(routesOf(t, r), route{http.MethodGet, "/api/v1/me"}) {
		t.Fatal("GET /api/v1/me is not registered, so the walk does not see the API routes")
	}
	if open := openProtectedRoutes(t, r); len(open) > 0 {
		t.Errorf("routes reachable without a token: %v", open)
	}
}

// TestDefaultDenialCatchesForgottenRoute checks that TestDefaultDenial really
// fails for a route added to the server without authentication.
func TestDefaultDenialCatchesForgottenRoute(t *testing.T) {
	r := newRouter(t)
	r.Get("/api/v1/problems/{problemId}/forgotten", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	open := openProtectedRoutes(t, r)

	want := []route{{http.MethodGet, "/api/v1/problems/{problemId}/forgotten"}}
	if !slices.Equal(open, want) {
		t.Errorf("open routes = %v, want %v", open, want)
	}
}

// TestPublicRoutes checks that every allow-list entry is a route of the server
// that answers without a token (#86 AC-01).
func TestPublicRoutes(t *testing.T) {
	r := newRouter(t)

	var public []string
	for _, rt := range routesOf(t, r) {
		if !routes.IsPublic(rt.method, rt.pattern) {
			continue
		}
		public = append(public, rt.String())

		if got := anonymousStatus(r, rt); got == http.StatusUnauthorized || got == http.StatusForbidden {
			t.Errorf("public route %s answered %d", rt, got)
		}
	}

	want := slices.Sorted(slices.Values(routes.PublicRoutes))
	slices.Sort(public)
	if !slices.Equal(public, want) {
		t.Errorf("registered public routes = %v, want the allow-list %v", public, want)
	}
}

type route struct {
	method  string
	pattern string
}

func (r route) String() string { return r.method + " " + r.pattern }

// openProtectedRoutes returns the routes that are not in the allow-list and
// still answer an anonymous request with something other than 401.
func openProtectedRoutes(t *testing.T, r chi.Router) []route {
	t.Helper()

	var open []route
	for _, rt := range routesOf(t, r) {
		if !routes.IsPublic(rt.method, rt.pattern) && anonymousStatus(r, rt) != http.StatusUnauthorized {
			open = append(open, rt)
		}
	}

	return open
}

// routesOf lists every route registered on r.
func routesOf(t *testing.T, r chi.Router) []route {
	t.Helper()

	var all []route
	err := chi.Walk(r, func(method, pattern string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		all = append(all, route{method, pattern})
		return nil
	})
	if err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}

	return all
}

var urlParam = regexp.MustCompile(`\{[^}]*\}`)

// anonymousStatus calls the route without a token. URL parameters such as
// {problemId} are replaced by 1.
func anonymousStatus(h http.Handler, rt route) int {
	req := httptest.NewRequest(rt.method, urlParam.ReplaceAllString(rt.pattern, "1"), nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec.Code
}
