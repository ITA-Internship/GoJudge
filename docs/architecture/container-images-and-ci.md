# Container images and CI validation

The repository root [`Dockerfile`](../../Dockerfile) defines reproducible multi-stage builds for the GoJudge API and orchestrator container images (INF-12a).

This setup covers image builds, local verification, and CI validation. It does not configure container registries, Kubernetes deployment manifests, hosting platforms, or judge-runner images (INF-12b).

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

The `images` job in [`.github/workflows/security.yml`](../../.github/workflows/security.yml) runs on every pull request into `main` and every push to `main`. It runs once per target (`api`, `orchestrator`):

1. Checks out the repository.
2. Builds the image for the target with Docker Buildx (`docker/build-push-action`), reusing layers from the GitHub Actions cache. The cache is scoped per target.
3. Scans the image with [Trivy](https://github.com/aquasecurity/trivy) through `aquasecurity/trivy-action`, pinned by commit SHA.

The job also generates a SARIF report with the same severity filter and uploads it to GitHub code scanning (Security tab), even when the scan fails.

Images are used only for validation and are not pushed to any registry.

| Result | Condition |
|--------|-----------|
| Fail | The image does not build |
| Fail | A `HIGH` or `CRITICAL` vulnerability with an available fix is found |
| Pass | Findings are `LOW` / `MEDIUM`, or have no fix yet |

To fix a failed scan, update the affected component reported by Trivy: the Go version, a module dependency, or the pinned base image digest. The vulnerability database is updated continuously, so a scan can start failing without any code change.

### Run the image scan locally

Build the image first (see [Local build commands](#local-build-commands)), then run:

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock aquasec/trivy:0.70.0 image --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 gojudge-api:local
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock aquasec/trivy:0.70.0 image --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 gojudge-orchestrator:local
```
