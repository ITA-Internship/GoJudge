# PostgreSQL & Migrations Workflow

## 1. Local Environment & Configuration

The data-access layer uses `pgx/v5/pgxpool` and expects standard PostgreSQL connection strings (`DSN`).

### Environment Variables

| Variable | Purpose | Example |
| :--- | :--- | :--- |
| `DATABASE_URL` | Primary DSN for the application and `migrate` CLI | `postgres://gojudge:gojudge@localhost:5432/gojudge?sslmode=disable` |
| `TEST_DATABASE_URL` | Isolated PostgreSQL DSN used by integration tests | `postgres://gojudge:gojudge@localhost:5432/gojudge_test?sslmode=disable` |

---

## 2. Database Migrations (`pressly/goose/v3`)

Per **ADR-003 / DEC-11**, `pressly/goose/v3` is the sole approved migration tool.

### Execution Commands

Run migrations using the CLI wrapper (`cmd/migrate`):

```bash
# Apply all pending migrations
DATABASE_URL="postgres://..." go run ./cmd/migrate -dir migrations up

# Roll back the most recent migration
DATABASE_URL="postgres://..." go run ./cmd/migrate -dir migrations down

# Check current migration status
DATABASE_URL="postgres://..." go run ./cmd/migrate -dir migrations status
```

Optional flags:

- `-dir <path>` — path to the migrations directory (default: `migrations`).
- `-timeout <duration>` — execution timeout (default: `30s`).

---

## 3. Code Generation (`sqlc`)

Query bindings are generated from `internal/adapters/driven/postgres/queries/` using `sqlc` (`sqlc.yaml`).

```bash
sqlc generate
```

- Generated files live in internal/adapters/driven/postgres/sqlcgen/ - do not edit them manually.
- Re-run sqlc generate whenever you add or modify .sql query file.

## 4. Running Tests

### Integration Tests

Integration tests are guarded by the `integration` build tag and require a running PostgreSQL instance via `TEST_DATABASE_URL`.

```bash
TEST_DATABASE_URL="postgres://..." go test -tags=integration -race -v ./internal/adapters/driven/postgres/...
```