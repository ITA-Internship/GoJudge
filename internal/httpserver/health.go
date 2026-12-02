package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

// Health endpoint paths. They sit outside /api/v1 because they are
// operational, not part of the public API.
const (
	LivenessPath  = "/livez"
	ReadinessPath = "/readyz"
)

var (
	bodyAlive    = []byte(`{"status":"ok"}` + "\n")
	bodyReady    = []byte(`{"status":"ready"}` + "\n")
	bodyNotReady = []byte(`{"status":"not_ready"}` + "\n")
)

// ReadinessCheck reports whether a dependency the server needs is reachable,
// for example the database: pgxpool.Pool.Ping has this signature. It must
// return when ctx is done. A nil error means the dependency is ready. The
// error is logged, so it must not contain credentials.
type ReadinessCheck func(ctx context.Context) error

type namedCheck struct {
	name  string
	check ReadinessCheck
}

// Both health handlers are methods of Server, so they are registered the
// same way. Liveness uses no server state; readiness needs the lifecycle
// flag and the registered checks.

// handleLiveness reports that the process is running. It never checks
// dependencies, so a slow dependency cannot get the process restarted.
func (s *Server) handleLiveness(w http.ResponseWriter, _ *http.Request) {
	writeHealth(w, http.StatusOK, bodyAlive)
}

// handleReadiness returns 200 only while the server is serving and every
// registered readiness check passes within Config.ReadinessTimeout.
// Otherwise it returns 503. The body never says which check failed.
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	if !s.ready.Load() || !s.checksPass(r.Context()) {
		writeHealth(w, http.StatusServiceUnavailable, bodyNotReady)
		return
	}
	writeHealth(w, http.StatusOK, bodyReady)
}

// checksPass runs every registered check, logs each failure and reports
// whether all of them passed.
func (s *Server) checksPass(ctx context.Context) bool {
	s.checksMu.RLock()
	checks := slices.Clone(s.checks)
	s.checksMu.RUnlock()

	if len(checks) == 0 {
		return true
	}

	ctx, cancel := context.WithTimeout(ctx, s.cfg.ReadinessTimeout)
	defer cancel()

	ok := true
	for _, c := range checks {
		if err := c.check(ctx); err != nil {
			ok = false
			s.logger.WarnContext(ctx, "readiness check failed",
				slog.String("check", c.name),
				slog.String("error", err.Error()),
				slog.String("request_id", observability.RequestIDFromContext(ctx)),
			)
		}
	}
	return ok
}

func writeHealth(w http.ResponseWriter, status int, body []byte) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
