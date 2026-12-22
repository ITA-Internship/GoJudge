// Command gojudge runs the GoJudge HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/app"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "gojudge:", err)
		stop()
		os.Exit(1)
	}
}

// run starts the server and blocks until ctx is cancelled (SIGINT/SIGTERM)
// or the server fails. It returns any startup, serve or shutdown error.
func run(ctx context.Context, lookup httpserver.LookupFunc, out io.Writer) error {
	logger := observability.NewLogger(out, slog.LevelInfo)

	// Read all configuration first, so a bad environment fails before any
	// connection is opened.
	cfg, err := loadConfig(lookup)
	if err != nil {
		return err
	}

	// Shared resources are created here; package app assembles the server from them.
	pool, err := postgres.NewPool(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()

	srv, err := app.NewServer(cfg.Server, cfg.Auth0, pool, logger)
	if err != nil {
		return err
	}

	return serve(ctx, srv, cfg.Server.Addr, logger)
}

// serve listens on addr and runs srv until ctx is cancelled or the server fails.
func serve(ctx context.Context, srv *httpserver.Server, addr string, logger *slog.Logger) error {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	logger.Info("http server started", slog.String("addr", ln.Addr().String()))

	select {
	case err := <-serveErr:
		return err // Serve stopped on its own: a real failure.
	case <-ctx.Done():
	}

	logger.Info("http server shutting down")
	shutdownErr := srv.Shutdown(context.Background())
	err = errors.Join(shutdownErr, <-serveErr)
	if err == nil {
		logger.Info("http server stopped")
	}
	return err
}
