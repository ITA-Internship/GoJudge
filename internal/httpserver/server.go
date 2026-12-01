// Package httpserver provides the GoJudge HTTP server: configuration,
// chi routing, health endpoints, the INF-07 middleware chain and graceful
// shutdown.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/go-chi/chi/v5"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

// Server wraps http.Server with a chi router, readiness state and
// readiness checks.
type Server struct {
	cfg     Config
	logger  *slog.Logger
	router  chi.Router
	httpSrv *http.Server
	ready   atomic.Bool

	checksMu sync.RWMutex
	checks   []namedCheck

	// baseCtx is the parent of every request context. It is cancelled when
	// shutdown ends, so long-lived handlers are told to stop.
	baseCtx    context.Context
	cancelBase context.CancelFunc

	shutdownOnce sync.Once
	shutdownErr  error
}

// New validates cfg and builds a server with the INF-07 middleware and the
// health endpoints registered.
func New(cfg Config, logger *slog.Logger) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if logger == nil {
		return nil, errors.New("httpserver: logger must not be nil")
	}

	baseCtx, cancelBase := context.WithCancel(context.Background())
	s := &Server{
		cfg:        cfg,
		logger:     logger,
		router:     chi.NewRouter(),
		baseCtx:    baseCtx,
		cancelBase: cancelBase,
	}

	// Documented order (docs/architecture/logging.md): RequestID outside
	// AccessLog. chi applies Use in call order, the first one outermost, and
	// also wraps its 404 and 405 responses.
	s.router.Use(observability.RequestID)
	s.router.Use(observability.AccessLog(logger))

	s.router.Method(http.MethodGet, LivenessPath, livenessHandler())
	s.router.Method(http.MethodGet, ReadinessPath, s.readinessHandler())

	s.httpSrv = &http.Server{
		Addr:              cfg.Addr,
		Handler:           s.router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		BaseContext:       func(net.Listener) context.Context { return s.baseCtx },
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	return s, nil
}

// Router is the registration point for future endpoints (authentication,
// functional API). Register routes before Serve, for example
// srv.Router().Get("/api/v1/me", h). Every route runs inside the INF-07
// middleware chain. Extra middleware for a group of routes goes through
// Router().Group or Router().With; Router().Use must not be called here,
// because routes already exist.
func (s *Server) Router() chi.Router { return s.router }

// AddReadinessCheck registers a dependency check for GET /readyz, for example
// srv.AddReadinessCheck("postgres", pool.Ping). Call it before Serve.
func (s *Server) AddReadinessCheck(name string, check ReadinessCheck) {
	if name == "" || check == nil {
		panic("httpserver: readiness check needs a name and a function")
	}
	s.checksMu.Lock()
	defer s.checksMu.Unlock()
	s.checks = append(s.checks, namedCheck{name: name, check: check})
}

// Handler returns the full handler chain, for tests and embedding.
func (s *Server) Handler() http.Handler { return s.httpSrv.Handler }

// Ready reports whether the server is serving and not shutting down. It
// does not run the readiness checks.
func (s *Server) Ready() bool { return s.ready.Load() }

// Serve accepts connections on ln until Shutdown. It marks the server ready
// while serving. It returns nil after a graceful shutdown and the
// underlying error otherwise.
func (s *Server) Serve(ln net.Listener) error {
	s.ready.Store(true)
	defer s.ready.Store(false)

	err := s.httpSrv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("http server: %w", err)
}

// Shutdown marks the server not ready, stops accepting connections and
// waits for in-flight requests, bounded by Config.ShutdownTimeout (or ctx,
// whichever ends first). Request contexts stay valid while requests drain.
// When draining ends, or the deadline passes, the base context of all
// requests is cancelled; on a deadline the remaining connections are also
// closed and the deadline error is returned. Repeated calls return the
// first result.
func (s *Server) Shutdown(ctx context.Context) error {
	s.shutdownOnce.Do(func() {
		s.ready.Store(false)

		ctx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
		defer cancel()

		err := s.httpSrv.Shutdown(ctx)
		s.cancelBase()
		if err != nil {
			closeErr := s.httpSrv.Close()
			s.shutdownErr = fmt.Errorf("http server shutdown: %w", errors.Join(err, closeErr))
		}
	})
	return s.shutdownErr
}
