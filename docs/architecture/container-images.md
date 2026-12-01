# Container images

The repository root [`Dockerfile`](../../Dockerfile) defines reproducible multi-stage builds for the GoJudge API and orchestrator container images (INF-12a).

This setup covers image builds and local verification only. It does not configure container registries, Kubernetes deployment manifests, hosting platforms, or judge-runner images (INF-12b).

## Image targets

| Target | Go entrypoint | Binary path | Exposed port | Runtime user |
|--------|---------------|-------------|--------------|--------------|
| `api` | `./cmd/gojudge` | `/app/gojudge` | `8080` | `nonroot:nonroot` (`65532:65532`) |
| `orchestrator` | `./cmd/orchestrator` | `/app/orchestrator` | — | `nonroot:nonroot` (`65532:65532`) |

`cmd/orchestrator` is a minimal placeholder entrypoint with no orchestrator business logic, added solely so the orchestrator image builds against the repository's Go module conventions.

## Local build commands

Run from the repository root:

```bash
docker build --target api -t gojudge-api:local .
docker build --target orchestrator -t gojudge-orchestrator:local .
```

To verify a clean build without cached layers:

```bash
docker build --no-cache --target api -t gojudge-api:local .
docker build --no-cache --target orchestrator -t gojudge-orchestrator:local .
```

Smoke-test the built images:

```bash
docker run --rm gojudge-api:local
docker run --rm gojudge-orchestrator:local
```

## Reproducibility and security properties

- **Pinned base images:** Both builder (`golang:1.27.3-bookworm`, matching `go.mod`) and runtime (`gcr.io/distroless/static-debian12:nonroot`) base images are pinned by exact tag and multi-arch SHA-256 digest.
- **Deterministic static compilation:** Binaries are built with `CGO_ENABLED=0`, `GOOS=${TARGETOS}`, `GOARCH=${TARGETARCH}`, `-trimpath`, `-buildvcs=false`, and `-ldflags="-s -w"`, after running `go mod download && go mod verify`.
- **Minimal non-root runtime:** Final images use `gcr.io/distroless/static-debian12:nonroot` (no shell or package manager, `USER nonroot:nonroot`, includes CA certificates for outbound HTTPS such as Auth0 JWKS).
- **No secrets in build context or layers:** [`.dockerignore`](../../.dockerignore) uses a default-deny allow-list (`*`) that admits only `go.mod`, `go.sum`, `cmd/`, `internal/`, and `pkg/`, while excluding `.env*`, `*.pem`, `*.key`, IDE metadata, documentation, and local test artifacts. No credentials or tokens are passed as `ARG` or `ENV`.

Inspect image configuration and layers locally:

```bash
docker inspect --format "User={{.Config.User}} Entrypoint={{.Config.Entrypoint}} ExposedPorts={{.Config.ExposedPorts}} Env={{.Config.Env}}" gojudge-api:local
docker inspect --format "User={{.Config.User}} Entrypoint={{.Config.Entrypoint}} ExposedPorts={{.Config.ExposedPorts}} Env={{.Config.Env}}" gojudge-orchestrator:local
docker history --no-trunc gojudge-api:local
docker history --no-trunc gojudge-orchestrator:local
```

## CI validation

Dependency security checks (`go mod verify`, `go mod tidy` diff, and `govulncheck`) run in [`.github/workflows/security.yml`](../../.github/workflows/security.yml).

*To be completed in the CI part of INF-12a:* document the CI workflow jobs that build `--target api` and `--target orchestrator` and run container-image security checks.
