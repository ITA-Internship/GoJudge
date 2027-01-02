// Package app assembles the API server: it builds each feature from its adapters
// and core services. It is the only place where concrete implementations are
// chosen and connected to each other, so the command and the integration tests
// run the same application.
package app

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/userbridge"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/handlers"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/routes"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	coreuser "github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// NewServer builds the API server with all its routes and readiness checks.
// It does not listen. The caller owns pool and closes it.
func NewServer(serverCfg httpserver.Config, authCfg auth0.Config, pool *pgxpool.Pool, logger *slog.Logger) (*httpserver.Server, error) {
	authenticator, err := newAuthenticator(authCfg, pool)
	if err != nil {
		return nil, err
	}

	srv, err := httpserver.New(serverCfg, logger)
	if err != nil {
		return nil, err
	}
	srv.AddReadinessCheck("postgres", pool.Ping)
	routes.Register(srv.Router(), middleware.Authenticate(authenticator, logger), routes.Handlers{
		Me: http.HandlerFunc(handlers.MeHandler),
	})

	return srv, nil
}

// newAuthenticator builds the authentication chain: Auth0 token validation and
// user provisioning backed by PostgreSQL.
func newAuthenticator(cfg auth0.Config, pool *pgxpool.Pool) (auth.Authenticator, error) {
	jwks, err := auth0.NewJWKSProvider(cfg)
	if err != nil {
		return nil, err
	}
	validator, err := auth0.NewJWKSValidator(cfg, jwks)
	if err != nil {
		return nil, err
	}

	repo := userbridge.New(postgres.NewUserRepository(pool))
	return auth.NewService(validator, coreuser.NewUserProvisioner(repo))
}
