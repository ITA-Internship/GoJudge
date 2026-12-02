package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }

// syncBuffer lets the server goroutines and the test share a log buffer.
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

func testConfig() Config {
	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	cfg.ShutdownTimeout = 2 * time.Second
	return cfg
}

// startServer runs s on a random loopback port and returns its base URL and
// a channel with Serve's result.
func startServer(t *testing.T, s *Server) (string, <-chan error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ln) }()
	t.Cleanup(func() { _ = s.Shutdown(context.Background()) })
	return "http://" + ln.Addr().String(), done
}

func do(t *testing.T, method, url string, header http.Header) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)

}

// findAccessLog returns the access-log entry whose request_id is id.
func findAccessLog(t *testing.T, raw, id string) map[string]any {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		var e map[string]any
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		if e["msg"] == "http request" && e["request_id"] == id {
			return e
		}
	}
	t.Fatalf("no access-log record with request_id %q in:\n%s", id, raw)
	return nil
}

// TestEndpoints_ThroughMiddleware starts the server on a real listener and
// checks every route, including chi's 404 and 405 responses, against the
// INF-07 middleware: X-Request-ID on the response, one access-log record with
// the same request_id, path and status, and no query string in the log.
// If AccessLog wrapped RequestID instead, request_id in the log would be ""
// and findAccessLog would fail.
func TestEndpoints_ThroughMiddleware(t *testing.T) {
	logs := &syncBuffer{}
	s, err := New(testConfig(), observability.NewLogger(logs, slog.LevelInfo))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// Registration point: a route added through Router() gets the same chain.
	s.Router().Get("/test/echo", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, observability.RequestIDFromContext(r.Context()))
	})
	base, _ := startServer(t, s)

	tests := []struct {
		name       string
		method     string
		target     string // path, optionally with a query string
		inboundID  string // X-Request-ID sent by the client; "" means none
		wantStatus int
		wantBody   string // substring; "" means not checked
		wantPath   string // path expected in the access log
	}{
		{"liveness", http.MethodGet, LivenessPath, "", http.StatusOK, `{"status":"ok"}`, LivenessPath},
		{"readiness", http.MethodGet, ReadinessPath, "", http.StatusOK, `{"status":"ready"}`, ReadinessPath},
		{"query string not logged", http.MethodGet, ReadinessPath + "?token=QUERY-SENTINEL", "", http.StatusOK, "", ReadinessPath},
		{"valid inbound id kept", http.MethodGet, LivenessPath, "probe-123", http.StatusOK, "", LivenessPath},
		{"registered route", http.MethodGet, "/test/echo", "echo-1", http.StatusOK, "echo-1", "/test/echo"},
		{"method not allowed", http.MethodPost, LivenessPath, "", http.StatusMethodNotAllowed, "", LivenessPath},
		{"unknown path", http.MethodGet, "/nope", "", http.StatusNotFound, "", "/nope"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var header http.Header
			if tc.inboundID != "" {
				header = http.Header{observability.RequestIDHeader: {tc.inboundID}}
			}
			resp, body := do(t, tc.method, base+tc.target, header)

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if tc.wantBody != "" && !strings.Contains(body, tc.wantBody) {
				t.Errorf("body = %q, want it to contain %q", body, tc.wantBody)
			}

			id := resp.Header.Get(observability.RequestIDHeader)
			if id == "" {
				t.Fatal("missing X-Request-ID response header")
			}
			if tc.inboundID != "" && id != tc.inboundID {
				t.Errorf("X-Request-ID = %q, want inbound %q", id, tc.inboundID)
			}

			entry := findAccessLog(t, logs.String(), id)
			if entry["status"] != float64(tc.wantStatus) {
				t.Errorf("logged status = %v, want %d", entry["status"], tc.wantStatus)
			}
			if entry["path"] != tc.wantPath {
				t.Errorf("logged path = %v, want %s", entry["path"], tc.wantPath)
			}
		})
	}

	if strings.Contains(logs.String(), "QUERY-SENTINEL") {
		t.Fatalf("query string leaked into access log: %s", logs.String())
	}
}

func TestHealth_ResponseHeaders(t *testing.T) {
	s, err := New(testConfig(), discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s.ready.Store(true)

	for _, path := range []string{LivenessPath, ReadinessPath} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

// TestReadiness covers the readiness decision: lifecycle state and
// registered dependency checks.
func TestReadiness(t *testing.T) {
	errDown := errors.New("connection refused")

	tests := []struct {
		name       string
		serving    bool
		checks     map[string]ReadinessCheck
		wantStatus int
		wantLogged string // check name expected in "readiness check failed"; "" means none
	}{
		{
			name:       "not serving yet",
			serving:    false,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "serving, no checks",
			serving:    true,
			wantStatus: http.StatusOK,
		},
		{
			name:    "serving, check passes",
			serving: true,
			checks: map[string]ReadinessCheck{
				"postgres": func(context.Context) error { return nil },
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "serving, check fails",
			serving: true,
			checks: map[string]ReadinessCheck{
				"postgres": func(context.Context) error { return errDown },
			},
			wantStatus: http.StatusServiceUnavailable,
			wantLogged: "postgres",
		},
		{
			name:    "serving, check exceeds ReadinessTimeout",
			serving: true,
			checks: map[string]ReadinessCheck{
				"slow": func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
			},
			wantStatus: http.StatusServiceUnavailable,
			wantLogged: "slow",
		},
		{
			name:    "not serving, check passes",
			serving: false,
			checks: map[string]ReadinessCheck{
				"postgres": func(context.Context) error { return nil },
			},
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logs := &syncBuffer{}
			cfg := testConfig()
			cfg.ReadinessTimeout = 50 * time.Millisecond
			s, err := New(cfg, observability.NewLogger(logs, slog.LevelInfo))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			for name, check := range tc.checks {
				s.AddReadinessCheck(name, check)
			}
			s.ready.Store(tc.serving)

			begin := time.Now()
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ReadinessPath, nil))

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if elapsed := time.Since(begin); elapsed > time.Second {
				t.Errorf("readiness took %s, ReadinessTimeout %s", elapsed, cfg.ReadinessTimeout)
			}
			body := rec.Body.String()
			if strings.Contains(body, "postgres") || strings.Contains(body, "refused") {
				t.Errorf("body leaks check details: %q", body)
			}
			raw := logs.String()
			if tc.wantLogged != "" &&
				(!strings.Contains(raw, `"msg":"readiness check failed"`) ||
					!strings.Contains(raw, `"check":"`+tc.wantLogged+`"`)) {
				t.Errorf("failed check %q not logged: %s", tc.wantLogged, raw)
			}
			if tc.wantLogged == "" && strings.Contains(raw, "readiness check failed") {
				t.Errorf("unexpected failure log: %s", raw)
			}
		})
	}
}

func TestReadiness_CheckGetsDeadline(t *testing.T) {
	s, err := New(testConfig(), discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s.ready.Store(true)

	sawDeadline := false
	s.AddReadinessCheck("postgres", func(ctx context.Context) error {
		_, sawDeadline = ctx.Deadline()
		return nil
	})
	s.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, ReadinessPath, nil))

	if !sawDeadline {
		t.Fatal("check context has no deadline (ReadinessTimeout not applied)")
	}
}

func TestAddReadinessCheck_RejectsInvalid(t *testing.T) {
	tests := []struct {
		name      string
		checkName string
		check     ReadinessCheck
	}{
		{"empty name", "", func(context.Context) error { return nil }},
		{"nil function", "postgres", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(testConfig(), discardLogger())
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer func() {
				if recover() == nil {
					t.Fatal("AddReadinessCheck did not panic")
				}
			}()
			s.AddReadinessCheck(tc.checkName, tc.check)
		})
	}
}

func TestBaseContext_IsServerBaseContext(t *testing.T) {
	s, err := New(testConfig(), discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if s.httpSrv.BaseContext == nil {
		t.Fatal("BaseContext is not set")
	}
	if got := s.httpSrv.BaseContext(nil); got != s.baseCtx {
		t.Fatal("BaseContext does not return the server base context")
	}
}

// The two shutdown scenarios below are kept as separate tests: one drains a
// request that finishes, the other hits the deadline. Their setup and
// assertions differ too much to share a table.

func TestShutdown_GracefulWithinDeadline(t *testing.T) {
	cfg := testConfig()
	s, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	ctxErrDuringDrain := make(chan error, 1)
	s.Router().Get("/test/slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		// BaseContext must stay alive while requests drain.
		ctxErrDuringDrain <- r.Context().Err()
		w.WriteHeader(http.StatusOK)
	})
	base, serveDone := startServer(t, s)

	if resp, _ := do(t, http.MethodGet, base+ReadinessPath, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("readiness before shutdown = %d, want 200", resp.StatusCode)
	}

	inflight := make(chan int, 1)
	go func() {
		resp, err := http.Get(base + "/test/slow")
		if err != nil {
			inflight <- -1
			return
		}
		_ = resp.Body.Close()
		inflight <- resp.StatusCode
	}()
	<-started

	begin := time.Now()
	shutdownDone := make(chan error, 1)
	go func() { shutdownDone <- s.Shutdown(context.Background()) }()

	// During shutdown: not ready, both by flag and through the handler chain.
	waitFor(t, func() bool { return !s.Ready() })
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ReadinessPath, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness during shutdown = %d, want 503", rec.Code)
	}

	close(release)

	if err := <-shutdownDone; err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if elapsed := time.Since(begin); elapsed > cfg.ShutdownTimeout {
		t.Fatalf("shutdown took %s, deadline %s", elapsed, cfg.ShutdownTimeout)
	}
	if code := <-inflight; code != http.StatusOK {
		t.Fatalf("in-flight request = %d, want 200 (drained)", code)
	}
	if err := <-ctxErrDuringDrain; err != nil {
		t.Fatalf("request context cancelled while draining: %v", err)
	}
	if err := <-serveDone; err != nil {
		t.Fatalf("Serve returned %v after graceful shutdown, want nil", err)
	}
	if s.Ready() {
		t.Fatal("server still reports ready after shutdown")
	}
	if _, err := http.Get(base + LivenessPath); err == nil {
		t.Fatal("server still accepts connections after shutdown")
	}
}

func TestShutdown_DeadlineExceededIsSurfaced(t *testing.T) {
	cfg := testConfig()
	cfg.ShutdownTimeout = 100 * time.Millisecond
	s, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	handlerCtxDone := make(chan struct{})
	s.Router().Get("/test/stuck", func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(handlerCtxDone)
		case <-release:
		}
	})
	base, _ := startServer(t, s)

	go func() {
		if resp, err := http.Get(base + "/test/stuck"); err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-started

	begin := time.Now()
	err = s.Shutdown(context.Background())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(begin); elapsed > cfg.ShutdownTimeout+500*time.Millisecond {
		t.Fatalf("Shutdown took %s, deadline %s", elapsed, cfg.ShutdownTimeout)
	}
	if s.Ready() {
		t.Fatal("server reports ready after failed shutdown")
	}
	select {
	case <-handlerCtxDone:
	case <-time.After(time.Second):
		t.Fatal("long-running handler was not told to stop (BaseContext not cancelled)")
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met within 2s")
		}
		time.Sleep(5 * time.Millisecond)
	}
	
}
