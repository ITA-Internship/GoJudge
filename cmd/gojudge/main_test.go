package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/httpserver"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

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

func env(m map[string]string) httpserver.LookupFunc {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestRun_StartupErrors(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"zero shutdown timeout", map[string]string{httpserver.EnvShutdownTimeout: "0s"}, "ShutdownTimeout"},
		{"unparsable duration", map[string]string{httpserver.EnvReadTimeout: "fast"}, httpserver.EnvReadTimeout},
		{"address without port", map[string]string{httpserver.EnvAddr: "localhost"}, "not host:port"},
		{"no app variables", map[string]string{}, "DATABASE_URL, GOJUDGE_AUTH0_ISSUER, GOJUDGE_AUTH0_AUDIENCE, RABBITMQ_URL"},
		{"blank audience", map[string]string{
			envDatabaseURL:   "postgres://localhost/gojudge",
			envAuth0Issuer:   "https://tenant.example.com/",
			envAuth0Audience: "  ",
			envRabbitMQURL:   "amqp://gojudge:change-me@localhost:5672/",
		}, envAuth0Audience},
		{"issuer is not a URL", map[string]string{
			envDatabaseURL:   "postgres://localhost/gojudge",
			envAuth0Issuer:   "tenant.example.com",
			envAuth0Audience: "https://gojudge-api",
			envRabbitMQURL:   "amqp://gojudge:change-me@localhost:5672/",
		}, "issuer must be"},
		{"blank rabbitmq url", map[string]string{
			envDatabaseURL:   "postgres://localhost/gojudge",
			envAuth0Issuer:   "https://tenant.example.com/",
			envAuth0Audience: "https://gojudge-api",
			envRabbitMQURL:   "  ",
		}, envRabbitMQURL},
		{"invalid rabbitmq url scheme", map[string]string{
			envDatabaseURL:   "postgres://localhost/gojudge",
			envAuth0Issuer:   "https://tenant.example.com/",
			envAuth0Audience: "https://gojudge-api",
			envRabbitMQURL:   "http://localhost:5672/",
		}, "URL scheme must be amqp or amqps"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := run(context.Background(), env(tc.env), &syncBuffer{})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("run error = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

// serve is tested without run, so the lifecycle test needs no database.
func TestServe_StopsCleanlyOnCancel(t *testing.T) {
	out := &syncBuffer{}
	logger := observability.NewLogger(out, slog.LevelInfo)
	srv, err := httpserver.New(httpserver.DefaultConfig(), logger)
	if err != nil {
		t.Fatalf("httpserver.New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, srv, "127.0.0.1:0", logger) }()

	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(out.String(), "http server started") {
		if time.Now().After(deadline) {
			t.Fatalf("server did not start: %s", out.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(httpserver.DefaultShutdownTimeout):
		t.Fatal("serve did not return within the shutdown deadline")
	}
	if !strings.Contains(out.String(), "http server stopped") {
		t.Errorf("missing stop log line: %s", out.String())
	}
}
