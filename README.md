# GoJudge

## Project Overview

GoJudge is a lightweight, LeetCode-style platform where learners solve Go programming challenges, submit their solutions and receive automated evaluation results.

The project is an educational Go backend development internship. Eight interns work in four rotating pairs over 12 weeks to deliver a working MVP while building professional Junior Go Developer skills.

> **Status:** Early development. The repository contains documentation, local infrastructure, structured logging and the HTTP server foundation (health endpoints). Functional features are not implemented yet. See [Project Status](#project-status).

## Project Goals

- Deliver a working GoJudge MVP within the 12-week internship.
- Build practical Go backend skills: HTTP APIs, persistence, asynchronous processing and testing.
- Practise Specification-Driven Development (SDD) as a team, from specification through to review and delivery.
- Keep the codebase, documentation and contribution process professional and consistent.

## MVP Functional Scope

| ID | Feature | Status |
|----|---------|--------|
| F01 | Authentication and role-based access | Planned |
| F02 | Problem catalogue | Planned |
| F03 | Problem details | Planned |
| F04 | Browser-based Go code editor | Planned |
| F05 | Run public sample tests | Planned |
| F06 | Submit solutions asynchronously | Planned |
| F07 | Automated evaluation using Go test suites | Planned |
| F08 | Submission history | Planned |
| F09 | Problem administration | Planned |

Optional features F10–F12 are outside the initial delivery commitment.

## Proposed Technology Stack

The following stack is **proposed** and has not yet been adopted in the repository.

| Area | Technology |
|------|------------|
| Backend | Go, `net/http`, optionally `chi` |
| Database | PostgreSQL, `pgx`, `sqlc` |
| Frontend | React, TypeScript, Vite, Monaco Editor |
| Authentication | Auth0 |
| Messaging | RabbitMQ, Watermill |
| Execution orchestration | Kubernetes Jobs, `client-go` |
| Local infrastructure | k3d or Minikube |
| CI/CD | GitHub Actions |
| API documentation | OpenAPI 3.x |

## High-Level Architecture

The proposed submission workflow is:

```text
React client → Go API → PostgreSQL / RabbitMQ → Judge Orchestrator → Kubernetes Job → evaluation results
```

1. The React client submits a solution through the Go API.
2. The API stores the submission in PostgreSQL and publishes a job message to RabbitMQ.
3. The Judge Orchestrator consumes the message and starts a Kubernetes Job for the evaluation.
4. The Kubernetes Job runs the learner's code against the problem's Go test suite.
5. The evaluation result is recorded and returned to the learner, who can review it in their submission history.

> **Security:** Learner code is untrusted. Running it requires validated execution isolation. Execution must not be implemented or enabled until the isolation approach has been specified, reviewed and validated.

## Development Methodology: SDD

GoJudge follows **Specification-Driven Development**:

- Every feature starts with a GitHub Issue.
- Every feature requires a reviewed Markdown specification before implementation begins.
- Specifications are reviewed by a pair other than the author's.
- API and data contracts are agreed before dependent work starts.

See [docs/sdd-workflow.md](docs/sdd-workflow.md) for the full workflow and [specs/templates/feature-spec-template.md](specs/templates/feature-spec-template.md) for the specification template.

## Team Organisation

- **Team:** 8 Go Developer interns.
- **Structure:** 4 development pairs, rotating every two weeks at sprint boundaries. Pairs review each other's specifications and pull requests.
- **Mentor:** owns requirement priorities and approves significant scope changes.
- **Duration:** 12 weeks. Demos take place weekly on Fridays.

Contribution rules and review responsibilities are described in [CONTRIBUTING.md](CONTRIBUTING.md).

## Repository Structure

```text
.
├── .github/
│   ├── ISSUE_TEMPLATE/
│   │   └── feature.yml          # Feature issue template
│   └── pull_request_template.md # Pull request template
├── docs/
│   └── sdd-workflow.md          # SDD workflow
├── specs/
│   ├── features/                # Approved feature specifications
│   └── templates/
│       └── feature-spec-template.md
├── cmd/                 # Main applications for this project
│   └── gojudge/         # API server entry point (see docs/architecture/http-server.md)
├── internal/            # Private application and library code
├── infra/               # Local infrastructure: k3d cluster, RabbitMQ, PostgreSQL
├── pkg/                 # Library code safe to be imported by external applications
├── web/                 # Frontend: React, TypeScript, Vite, Monaco Editor
├── .golangci.yml        # Go linter configuration
├── go.mod               # Go module definition
├── .gitignore
├── CONTRIBUTING.md
└── README.md
```

## Getting Started

### Local infrastructure

A local Kubernetes cluster (k3d) with RabbitMQ and PostgreSQL is set up from [infra/README.md](/infra/README.md). It covers the tools you need, the full setup from a clean machine, checks and how to connect to each service.

### Run the API server

```bash
go run ./cmd/gojudge
```

The server listens on `:8080` by default and exposes `GET /livez` and `GET /readyz`. Configuration, health semantics and shutdown are described in [docs/architecture/http-server.md](docs/architecture/http-server.md).

### Frontend

Frontend lives in [`web/`](web/). It needs Node.js; the version is in [`web/.nvmrc`](web/.nvmrc)

```bash
cd web
cp .env.example .env.local # fill in public Auth0 SPA settings (git-ignored)
npm ci # install the exact versions from package-lock.json
npm run build # type-check and build into web/dist/
npm run dev # optional: start the server (proxies /api/ to http://localhost:8080)
npm run dev:fixtures # optional: start the server with catalogue fixtures, no API needed
```

For local sign-in with Auth0, see [docs/architecture/auth0-setup.md](docs/architecture/auth0-setup.md) for the SPA, API, and environment variable setup.

## Development Workflow

1. Create a GitHub Issue for the feature or bug.
2. Write a specification from the [feature specification template](specs/templates/feature-spec-template.md) and place it in `specs/features/`.
3. Obtain review of the specification from another pair, and agree on any contracts.
4. Implement on a feature branch and open a pull request that references the issue and the approved specification.
5. Obtain review and passing checks, then merge.

Full rules are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Testing and Quality Standards

- Automated tests are required for new behaviour.
- All configured CI checks must pass before merging.
- Implementation must match the approved specification.

### Continuous integration

Checks run on every push to `main` and every pull request into `main`.
They are defined in [`.github/workflows/ci.yml`](.github/workflows/ci.yml) and [`.github/workflows/security.yml`](.github/workflows/security.yml):

| Job | What it runs |
|-----|--------------|
| Build | `go build ./...` |
| Lint | `golangci-lint` with [`.golangci.yml`](.golangci.yml) |
| Unit tests | `go test -race -cover ./...`, frontend `npm run test:coverage`, SonarQube scan |
| Frontend build | `npm ci`, `npm run lint`, `npm test` and `npm run build` in `web/` |
| OpenAPI contract | Redocly CLI `lint` of [`api/openapi.yaml`](api/openapi.yaml) with [`redocly.yaml`](redocly.yaml) |
| Dependency checks | `go mod verify`, `go mod tidy` diff |
| Known vulnerabilities | `govulncheck` |
| Container image (`api`, `orchestrator`) | `docker build` and Trivy image scan |

#### Validate the OpenAPI contract locally

Run the same check as CI from the repository root. It needs only Docker:

```bash
docker run --rm -v "${PWD}:/spec:ro" -w /spec redocly/cli:2.99.0@sha256:6f343e8c70bb5a1419abe420ab89f83d644acfbadd9a87ac90fb0699f5ec121b lint
```

In Git Bash on Windows, put `MSYS_NO_PATHCONV=1` before the command.

The command fails on malformed YAML, an invalid OpenAPI structure or an unresolved `$ref`, and prints the file, the line and the rule. Warnings do not fail it. Rules are set in [`redocly.yaml`](redocly.yaml). The Redocly CLI version is pinned by tag and digest here and in [`ci.yml`](.github/workflows/ci.yml): change both together.

## Documentation

| Document | Purpose |
|----------|---------|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Contribution rules, branching, review and definitions of Ready and Done |
| [docs/sdd-workflow.md](docs/sdd-workflow.md) | Specification-Driven Development workflow |
| [docs/architecture/container-images-and-ci.md](docs/architecture/container-images-and-ci.md) | API and orchestrator container image builds and CI checks |
| [specs/templates/feature-spec-template.md](specs/templates/feature-spec-template.md) | Template for feature specifications |
| [specs/features/](specs/features/) | Feature specifications |
| [infra/README.md](/infra/README.md) | Local infrastructure: cluster, RabbitMQ and PostgreSQL |
| [.github/ISSUE_TEMPLATE/](.github/ISSUE_TEMPLATE/) | GitHub Issue templates |
| [.github/pull_request_template.md](.github/pull_request_template.md) | Pull request template |
| [docs/architecture/logging.md](docs/architecture/logging.md) | Structured logging, request IDs and middleware order |
| [docs/architecture/http-server.md](docs/architecture/http-server.md) | HTTP server configuration, health endpoints and shutdown |
| [docs/architecture/auth0-setup.md](docs/architecture/auth0-setup.md) | Local Auth0 development setup for the web SPA and Go API |
| [docs/architecture/retry.md](docs/architecture/retry.md) | Shared retry helper with exponential backoff, random jitter and per-attempt timeouts |
| [docs/testing/mocking.md](docs/testing/mocking.md) | Automated Go interface mock generation with mockery and testify |

## Project Status

- Repository: documentation, local infrastructure and the first application code are in place.
- Specifications: see [specs/features/](specs/features/) for the current status of each specification.
- Application code: HTTP server with health endpoints (`/livez`, `/readyz`), structured logging and request IDs. No functional or authentication endpoints yet.
- Local infrastructure: k3d cluster, RabbitMQ and PostgreSQL, see [infra/README.md](/infra/README.md).
- Application setup: see [Run the API server](#run-the-api-server). Deployment: to be documented.