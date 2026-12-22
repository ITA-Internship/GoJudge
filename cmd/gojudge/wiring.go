// Wiring of the API server: this file builds each feature from its adapters and
// core services. It is the only place where concrete implementations are chosen
// and connected to each other.

package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/userbridge"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	coreuser "github.com/ITA-Internship/GoJudge/internal/core/user"
)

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
