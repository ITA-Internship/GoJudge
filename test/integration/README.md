# Integration tests

End-to-end tests of the HTTP API: the real application (`internal/app`) and a real
PostgreSQL. Auth0 is replaced by a local token issuer inside the tests, so no
Auth0 account or secrets are needed.

Files have the `integration` build tag, so a plain `go test ./...` skips them.
CI runs them on every pull request.

Tests of a single adapter do not belong here; they stay next to the adapter.

## Run locally

Run all commands from the repository root.

### Once

1. Start PostgreSQL in the local cluster: see
   [infra/k8s/postgres/README.md](../../infra/k8s/postgres/README.md).
2. Create the test database:

```bash
kubectl -n gojudge exec postgres-0 -- sh -c 'createdb -U $POSTGRES_USER gojudge_test'
```

### Every time

1. If the cluster is stopped, start it:

```bash
k3d cluster start gojudge
```

2. In a second terminal, forward the port and leave it running:

```bash
kubectl -n gojudge port-forward svc/postgres 5432:5432
```

If port 5432 is busy (for example, by a locally installed PostgreSQL), forward
another one (`port-forward svc/postgres 15432:5432`) and use it in
`TEST_DATABASE_URL` below.

3. Set `TEST_DATABASE_URL` from `.env` and run the tests.

PowerShell:

```powershell
Get-Content .env | Where-Object { $_ -match '^\s*[^#\s][^=]*=' } | ForEach-Object { $n, $v = $_ -split '=', 2; Set-Item "Env:$($n.Trim())" $v.Trim() }
$env:TEST_DATABASE_URL = "postgres://$($env:POSTGRES_USER):$($env:POSTGRES_PASSWORD)@localhost:5432/gojudge_test?sslmode=disable"
go test -tags=integration -count=1 -v ./test/integration/...
```

bash:

```bash
set -a; . ./.env; set +a
export TEST_DATABASE_URL="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@localhost:5432/gojudge_test?sslmode=disable"
go test -tags=integration -count=1 -v ./test/integration/...
```

`-count=1` disables the test cache, which would otherwise repeat an old result
although the database has changed.

## Notes

- The database name must end with `_test`; the tests refuse anything else.
- Each test creates its own schema, applies the migrations and drops the schema
  afterwards. There is no need to run `cmd/migrate` or to clean up.
- Special characters in the password must be URL-encoded (`@` becomes `%40`).
