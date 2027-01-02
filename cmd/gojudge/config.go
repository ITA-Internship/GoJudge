package main

import (
	"fmt"
	"strings"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/rabbitmq"
	"github.com/ITA-Internship/GoJudge/internal/application/dispatch"
	"github.com/ITA-Internship/GoJudge/internal/httpserver"
)

// Environment variables required by the API, in addition to the optional
// GOJUDGE_HTTP_* ones read by httpserver.LoadConfig. See .env.example.
const (
	envDatabaseURL   = "DATABASE_URL" // shared with cmd/migrate
	envAuth0Issuer   = "GOJUDGE_AUTH0_ISSUER"
	envAuth0Audience = "GOJUDGE_AUTH0_AUDIENCE"
	envRabbitMQURL   = "RABBITMQ_URL"
)

// appConfig holds the configuration of every part of the API server.
type appConfig struct {
	Server   httpserver.Config
	Auth0    auth0.Config
	Postgres postgres.Config
	RabbitMQ rabbitmq.Config
	Dispatch dispatch.Config
}

// loadConfig reads the environment once and returns a validated configuration.
func loadConfig(lookup httpserver.LookupFunc) (appConfig, error) {
	server, err := httpserver.LoadConfig(lookup)
	if err != nil {
		return appConfig{}, err
	}

	// required collects every missing variable so they are reported at once.
	var missing []string
	required := func(name string) string {
		v, _ := lookup(name)
		v = strings.TrimSpace(v)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}

	dsn := required(envDatabaseURL)
	issuer := required(envAuth0Issuer)
	audience := required(envAuth0Audience)
	rmqURL := required(envRabbitMQURL)
	if len(missing) > 0 {
		return appConfig{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	cfg := appConfig{
		Server:   server,
		Auth0:    auth0.DefaultConfig(issuer, audience),
		Postgres: postgres.Config{DSN: dsn},
		RabbitMQ: rabbitmq.Config{URL: rmqURL},
		Dispatch: dispatch.DefaultConfig(),
	}
	if err := cfg.Auth0.Validate(); err != nil {
		return appConfig{}, err
	}
	if err := cfg.RabbitMQ.Validate(); err != nil {
		return appConfig{}, err
	}
	return cfg, nil
}
