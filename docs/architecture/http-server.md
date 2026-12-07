# HTTP server

Package: `internal/httpserver`. Entry point: `cmd/gojudge`. It uses `net/http`, the `chi` v5 router ([ADR-005](adr/ADR-005.md)) and `internal/observability`.

## Starting and stopping

````bash
go run ./cmd/gojudge
````

The server logs `http server started` with the listen address. It stops on SIGINT (Ctrl+C) or SIGTERM:

1. Readiness switches to `503` at once.
2. The listener is closed. In-flight requests are allowed to finish, and their contexts stay valid while they do.
3. When draining ends, the base context of all requests (`http.Server.BaseContext`) is cancelled.
4. If requests do not finish within `GOJUDGE_HTTP_SHUTDOWN_TIMEOUT`, the base context is cancelled so long-running handlers can stop, the remaining connections are closed, and the process exits with code 1 and the error.

Invalid configuration or a listen failure (for example, the port is in use) stops startup with exit code 1.

## Configuration

Configuration is read from environment variables. An unset variable uses its default. A set variable, even an empty one, must be valid, otherwise startup fails and every invalid value is listed. Durations use Go syntax (`500ms`, `5s`, `1m`) and must be greater than zero.

| Variable | Default | Meaning |
|---|---|---|
| `GOJUDGE_HTTP_ADDR` | `:8080` | Listen address, `host:port`. `:8080` listens on all interfaces. |
| `GOJUDGE_HTTP_READ_HEADER_TIMEOUT` | `5s` | Time allowed to read request headers. Must not exceed the read timeout. |
| `GOJUDGE_HTTP_READ_TIMEOUT` | `15s` | Time allowed to read the whole request. |
| `GOJUDGE_HTTP_WRITE_TIMEOUT` | `15s` | Time allowed to write the response. |
| `GOJUDGE_HTTP_IDLE_TIMEOUT` | `60s` | How long an idle keep-alive connection is kept. |
| `GOJUDGE_HTTP_SHUTDOWN_TIMEOUT` | `10s` | Graceful-shutdown deadline. |
| `GOJUDGE_HTTP_READINESS_TIMEOUT` | `2s` | Time limit for all readiness checks of one `/readyz` request. |

No configuration value is a secret.

## Health endpoints

| Endpoint | Status | Body | Meaning |
|---|---|---|---|
| `GET /livez` | `200` | `{"status":"ok"}` | The process is running. Never checks dependencies. |
| `GET /readyz` | `200` | `{"status":"ready"}` | The server is accepting requests and every registered readiness check passed. |
| `GET /readyz` | `503` | `{"status":"not_ready"}` | Not serving yet, shutting down, or a readiness check failed or timed out. |

Readiness runs every check registered with `AddReadinessCheck`, within `GOJUDGE_HTTP_READINESS_TIMEOUT`. Each failure is logged as `readiness check failed` with the fields `check` and `error`; the response body never says which check failed. Check errors are logged, so they must not contain credentials.

No check is registered yet, because the repository has no database pool. When INF-05 adds the PostgreSQL pool, register it in `cmd/gojudge`:

```go
srv.AddReadinessCheck("postgres", pool.Ping) // pgxpool.Pool.Ping(ctx) error
```

Until then, readiness reflects the HTTP server lifecycle only, and a `200` does not mean PostgreSQL, Auth0, RabbitMQ or the judge are healthy.

Responses carry `Content-Type: application/json` and `Cache-Control: no-store`. Other methods return `405`.

## Middleware

Every handler, including the health endpoints and chi's own `404` and `405` responses, runs inside the INF-07 chain in the documented order ([logging.md](logging.md#middleware-order)). chi applies `Use` in call order, the first one outermost:

```go
router.Use(observability.RequestID)
router.Use(observability.AccessLog(logger))
```

So every health request gets an `X-Request-ID` response header and one access-log line with the same `request_id` and the status. Query strings, headers, cookies and bodies are not logged.

## Adding endpoints

Register routes on `srv.Router()` (a `chi.Router`) before the server starts:

```go
srv, err := httpserver.New(cfg, logger)
// ...
srv.Router().Route("/api/v1", func(r chi.Router) {
	r.Get("/me", meHandler)
})
```

Registered routes get the same middleware. `/livez` and `/readyz` are reserved. Do not call `Router().Use` from outside the package: chi panics when middleware is added after routes. For middleware that applies to some routes only, use `Group`, `Route` or `With`.

New handlers will live in `internal/adapters/driving/http/handlers` (hexagonal layout requested in the ST-04 review). The health handlers stay in `internal/httpserver` for now.

## Tests

`internal/httpserver/*_test.go` and `cmd/gojudge/main_test.go`, run with `go test -race ./...`.
