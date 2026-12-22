//go:build integration

package api_test

import (
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/app"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// testAPI is a running application with its own database and token issuer.
type testAPI struct {
	url  string
	idp  *fakeAuth0
	pool *pgxpool.Pool
}

// newTestAPI starts the application for one test. Everything it creates is
// removed when the test ends.
func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	pool := newTestDatabase(t)
	idp := newFakeAuth0(t)

	srv, err := app.NewServer(httpserver.DefaultConfig(),
		auth0.DefaultConfig(idp.issuer, audience), pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("build server: %v", err)
	}
	server := httptest.NewServer(srv.Handler())
	t.Cleanup(server.Close)

	return testAPI{url: server.URL, idp: idp, pool: pool}
}
