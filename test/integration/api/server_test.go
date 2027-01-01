//go:build integration

package api_test

import (
	"bytes"
	"log/slog"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/rabbitmq"
	"github.com/ITA-Internship/GoJudge/internal/app"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
	"github.com/ITA-Internship/GoJudge/internal/observability"
	"github.com/ITA-Internship/GoJudge/test/integration/testdb"
)

// testAPI is a running application with its own database and token issuer.
type testAPI struct {
	url    string
	idp    *fakeAuth0
	pool   *pgxpool.Pool
	logs   *syncBuffer
	server *httptest.Server
}

// newTestAPI starts the application for one test. Everything it creates is
// removed when the test ends.
func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	pool := testdb.New(t)
	idp := newFakeAuth0(t)

	rmqURL := os.Getenv("TEST_RABBITMQ_URL")
	if rmqURL == "" {
		t.Fatal("TEST_RABBITMQ_URL is required for integration tests")
	}
	rmqCfg := rabbitmq.Config{URL: rmqURL}

	logs := &syncBuffer{}
	logger := observability.NewLogger(logs, slog.LevelDebug)
	authCfg := auth0.DefaultConfig(idp.issuer, audience)
	authCfg.AllowInsecureHTTPForTesting = true // The fake issuer is a local http server.
	srv, err := app.NewServer(httpserver.DefaultConfig(), authCfg, pool, rmqCfg, logger)
	if err != nil {
		t.Fatalf("build server: %v", err)
	}
	server := httptest.NewServer(srv.Handler())
	t.Cleanup(server.Close)

	return testAPI{url: server.URL, idp: idp, pool: pool, logs: logs, server: server}
}

// syncBuffer collects log output: server goroutines write it, the test reads it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
