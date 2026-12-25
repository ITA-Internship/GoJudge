# CLAUDE.md
 
This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.
 
Repository: https://github.com/ITA-Internship/GoJudge
 
## Project overview
 
GoJudge is a lightweight LeetCode-style platform where learners solve Go programming problems, submit their solutions and get automated results.
 
Development follows Specification-Driven Development: a specification and an agreed contract come before code.
 
More: [README.md](README.md), [docs/product/mvp-proposal.md](docs/product/mvp-proposal.md).
 
## Architecture
 
```text
React client -> Go API -> PostgreSQL / RabbitMQ -> Judge Orchestrator -> Kubernetes Job -> result
```
 
| Component | Technology |
|-----------|------------|
| Backend | Go, `net/http` + `chi` |
| Database | PostgreSQL, `pgx`, `sqlc`, `goose` migrations |
| Queue | RabbitMQ (Watermill) |
| Solution execution | Kubernetes Jobs (k3d locally) |
| Authentication | Auth0 |
| Frontend | React, TypeScript, Vite, Monaco editor |
| API contract | OpenAPI ([api/openapi.yaml](api/openapi.yaml)) |
| CI / quality | GitHub Actions, golangci-lint, SonarQube, Trivy |
| Frontend previews | Vercel preview deployments of `web/` (set up in F04-01) |
 
Technology decisions are recorded as ADRs: [docs/architecture/adr/](docs/architecture/adr/README.md). Some ADRs are still Provisional (not yet confirmed by the mentor).
 
**Frontend previews.** Vercel builds a preview deployment of the frontend (`web/`). The Vercel configuration is not stored in this repository (no `vercel.json`), so ask the team before assuming build settings, environment variables or routing rewrites. It is a preview only; where the production frontend is hosted is not decided yet, but it stays separate from the Go API.
 
**Security.** Learner code is untrusted. Solution execution is not implemented until the isolation approach is specified and approved.
 
### Frontend and backend are separate
 
The frontend is a standalone single-page application (SPA) in `web/`. It is built and run separately from the backend and talks to the Go API over HTTP only.
 
- The Go API is a plain backend API. It does not serve `index.html`, static files or the built frontend (`web/dist`), and it has no SPA fallback.
- Do not add static file serving, frontend embedding or frontend-related routes to the Go server.
- The frontend has its own dev server (Vite) and its own build, tests and CI job. Backend and frontend are deployed independently.
- The frontend reaches the API through the `/api/v1/...` paths defined in [api/openapi.yaml](api/openapi.yaml). Any cross-origin or proxy setup is a deployment concern and must be agreed with the team first.
 
### Hexagonal architecture (ports and adapters)
 
The backend is hexagonal. Dependencies point inward: adapters depend on the application and domain layers, never the other way round.
 
 
### Database schema
 
Tables: `roles`, `users`, `problems`, `submissions`, `results`.
 
```text
roles        name (PK), description, created_at
users        id (PK, uuid), auth_subject (unique), email, display_name, role (FK -> roles.name), created_at, updated_at
problems     id (PK, uuid), title, difficulty (int), status, created_at, updated_at
submissions  id (PK, uuid), user_id (FK -> users), problem_id (FK -> problems), source_code, state, verdict, attempt (int), created_at, updated_at
results      id (PK, uuid), submission_id (FK -> submissions), attempt (int), created_at
```
 
This is the schema shown at the demo. The authoritative definition is the data contract [CON-05](docs/contracts/CON-05.md) and the migrations in `migrations/`. If they differ from this summary, they win.
 
## Repository structure
 
```text
cmd/gojudge/            API entry point
cmd/orchestrator/       Judge Orchestrator entry point
internal/               application code (see hexagonal layout above)
pkg/                    shared packages
migrations/             goose SQL migrations (when merged)
api/openapi.yaml        OpenAPI contract
web/                    frontend: standalone SPA (React + TypeScript), separate from the API
infra/                  local k3d cluster, Kubernetes manifests
test/fixtures/          reference problems for testing the judge
specs/features/         feature specifications (F01 ... F08)
specs/templates/        specification templates
docs/                   all documentation (see below)
.github/                CI workflows and PR template
```
 
## Documentation and specifications
 
Statuses below were checked on `main` on 2026-12-17 and change often. Always read the `Status` field in the file itself before relying on it.
 
### Process and product
 
| Document | What it is |
|----------|------------|
| [README.md](README.md) | Project overview, stack, architecture, team, repository structure, current status. |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Team rules: work item types, branch naming, labels, PR and review rules, dependency policy, Definition of Ready / Done, AI-assistance rules. |
| [docs/sdd-workflow.md](docs/sdd-workflow.md) | Specification-Driven Development workflow: lifecycle from request to done for each work item type, responsibilities, approvals, labels, requirement changes. |
| [.github/pull_request_template.md](.github/pull_request_template.md) | PR template: work item type, linked issue, acceptance-criteria evidence, tests, docs. |
| [docs/product/mvp-proposal.md](docs/product/mvp-proposal.md) | MVP project proposal: scope, goals and timeline of the internship project. |
| [docs/product/product-backlog.md](docs/product/product-backlog.md) | Product backlog: features F01 to F09 with sizes, work items, dependencies, open decisions (DEC-xx), risks and sprint calendar. |
| [docs/planning/sprint-01.md](docs/planning/sprint-01.md), [sprint-01-issues.md](docs/planning/sprint-01-issues.md) | Sprint 1 plan (2 to 13 Nov 2026) and its issue manifest. |
| [docs/planning/sprint-02.md](docs/planning/sprint-02.md), [sprint-02-issues.md](docs/planning/sprint-02-issues.md) | Sprint 2 plan (16 to 27 Nov 2026) and its issue manifest. |
| Sprint 3 plan: [sprint-03.md](https://github.com/ITA-Internship/GoJudge/blob/doc-sprint-3-planning/docs/planning/sprint-03.md), [sprint-03-issues.md](https://github.com/ITA-Internship/GoJudge/blob/doc-sprint-3-planning/docs/planning/sprint-03-issues.md) | Sprint 3 plan and issues. Branch `doc-sprint-3-planning`, not merged to `main` yet. |
| Sprint 4 plan: [sprint-04.md](https://github.com/ITA-Internship/GoJudge/blob/doc-sprint-4-planning/docs/planning/sprint-04.md), [sprint-04-issues.md](https://github.com/ITA-Internship/GoJudge/blob/doc-sprint-4-planning/docs/planning/sprint-04-issues.md) | Sprint 4 plan (14 to 29 Dec 2026) and issues. Branch `doc-sprint-4-planning`, not merged to `main` yet. |
 
### Feature specifications (`specs/features/`)
 
A feature is built only against an Approved spec. Spec template: [specs/templates/feature-spec-template.md](specs/templates/feature-spec-template.md).
 
| Spec | Purpose | Status |
|------|---------|--------|
| [F01 Accounts and access](specs/features/F01-accounts-and-access.md) | Register, sign in and out via Auth0; learner and administrator roles; every endpoint has an explicit access policy. | In Review |
| [F02 Problem catalogue](specs/features/F02-problem-catalogue.md) | List published problems with title, difficulty and solved state; pagination, title search, empty and error states. | In Review |
| [F03 Problem details](https://github.com/ITA-Internship/GoJudge/blob/docs/spec-f03/specs/features/F03-problem-details.md) | Show one published problem (statement, examples, starter template) without anything that belongs to the judge. Branch `docs/spec-f03`, not merged to `main` yet. | In Review |
| [F04 Browser code editor](specs/features/F04-browser-code-editor.md) | Go editor with a starter template from the problem; keeps the learner's work during the session. | In Review |
| F05 Run sample tests | Run code against public sample tests with per-case feedback. Spec not written yet. | none |
| [F06 Submit solution](specs/features/F06-submit-solution.md) | Authenticated learner submits a solution; it is stored as `QUEUED` and dispatched for asynchronous evaluation. | In Review |
| [F07 Automated judge](https://github.com/ITA-Internship/GoJudge/blob/docs/spec-f07/specs/features/F07-automated-judge.md) | Compile and run queued submissions in isolation against tests, record final state and verdict. Branch `docs/spec-f07`, not merged to `main` yet. | In Review |
| [F08 Submission history](specs/features/F08-submission-history.md) | Learner's own submissions with time, state and final verdict. | In Review |
| F09 Problem administration | Admin CRUD, draft/published status, sample and hidden test management. Spec not written yet. | none |
 
### Contracts (`docs/contracts/`)
 
A contract must be agreed by every dependent pair before code that depends on it.
 
| Contract | What it defines | Status |
|----------|-----------------|--------|
| [CON-01](docs/contracts/CON-01.md) | Submission lifecycle states and the verdict model. Owner: Pair D. | see file |
| [CON-02](docs/contracts/CON-02.md) | Messaging contract: how the API publishes a submission and the Judge Orchestrator consumes it (RabbitMQ, Watermill). Owner: Pair B. | see file |
| [CON-03](docs/contracts/CON-03.md) | OpenAPI contract for MVP endpoints; the initial slice CON-03a covers authentication and the caller profile (`/api/v1/me`). Implemented in [api/openapi.yaml](api/openapi.yaml). | Draft (partial) |
| [CON-04](docs/contracts/CON-04.md) | Problem packaging, starter template and test visibility (what a learner may and may not see). Owner: Pair C. | Draft |
| [CON-05](docs/contracts/CON-05.md) | Data model: tables, columns and constraints. The Sprint 3 slice covers users, roles and problems. Owner: Pair D. | Preliminary |
 
### Architecture (`docs/architecture/`)
 
| Document | What it is |
|----------|------------|
| [adr/README.md](docs/architecture/adr/README.md) | ADR index and rules; template in [adr/template.md](docs/architecture/adr/template.md). |
| [ADR-001](docs/architecture/adr/ADR-001.md) | Go version pin. Provisional. |
| [ADR-002](docs/architecture/adr/ADR-002.md) | Local Kubernetes cluster tool (k3d). Provisional. |
| [ADR-003](docs/architecture/adr/ADR-003.md) | Database migration tool (goose recommended). Provisional. |
| [ADR-004](docs/architecture/adr/ADR-004.md) | HTTP router (`chi`). Provisional. |
| [http-server.md](docs/architecture/http-server.md) | `internal/httpserver`: configuration (`GOJUDGE_HTTP_*`), `/livez` and `/readyz`, registering routes, graceful shutdown. |
| [logging.md](docs/architecture/logging.md) | `internal/observability`: structured JSON logs (`slog`), request IDs, allowed log fields, what must never be logged. |
| [retry.md](docs/architecture/retry.md) | `internal/retry`: shared bounded retries with exponential backoff, random jitter (`cenkalti/backoff/v5`), and per-attempt timeouts. |
| [container-images-and-ci.md](docs/architecture/container-images-and-ci.md) | Dockerfile for the API and orchestrator images, CI jobs, vulnerability scanning. |
| [authorization.md](https://github.com/ITA-Internship/GoJudge/blob/feature/F01-02b-endpoint-authorization/docs/architecture/authorization.md) | Draft: how endpoint access policies (`public`, `authenticated`, `administrator`) are enforced. Branch `feature/F01-02b-endpoint-authorization`, not merged to `main` yet. |
 
### Spikes, testing and infrastructure
 
| Document | What it is |
|----------|------------|
| [SPK-01](docs/spikes/SPK-01.md) | Isolated Go test execution in Kubernetes Jobs. |
| [SPK-02](docs/spikes/SPK-02.md) | Auth0 OIDC token validation and role claim mapping in the Go API. |
| [SPK-03](docs/spikes/SPK-03.md) | RabbitMQ and Watermill: delivery, redelivery, idempotency, dead-letter routing. |
| [SPK-05](docs/spikes/SPK-05.md) | Comparison of sandbox isolation mechanisms. |
| [SPK-06](docs/spikes/SPK-06.md) | Isolation validation and security regression suite (baseline, gVisor). |
| [docs/testing/acceptance-scenarios.md](docs/testing/acceptance-scenarios.md) | TST-05: cross-feature consistency analysis and acceptance scenarios. |
| [docs/testing/mocking.md](docs/testing/mocking.md) | Mock generation conventions using `mockery` v3 (`.mockery.yml`) and `testify/mock` in Go unit tests. |
| [test/fixtures/README.md](test/fixtures/README.md) | TST-01: reference problems for testing the judge, with a correct and a wrong solution per verdict. |
| [infra/README.md](infra/README.md) | Local environment: k3d cluster, RabbitMQ, PostgreSQL, `.env` setup. |
| [infra/k8s/postgres/README.md](infra/k8s/postgres/README.md), [infra/k8s/rabbitmq/README.md](infra/k8s/rabbitmq/README.md) | Start, connect and reset PostgreSQL and RabbitMQ in the cluster. |
| [docs/sonarqube.md](docs/sonarqube.md) | SonarQube Cloud analysis and the required Quality Gate on every PR. |
 
## Working rules
 
- Implement a feature only against a specification with status Approved; contracts must be agreed by every dependent pair.
- Branch from `main` with a prefix matching the work item type (`feature/`, `fix/`, `infra/`, `spike/`, `docs/`). No direct pushes to `main`; a reviewer from another pair approves and merges, never the author.
- New dependencies and architectural changes need agreement first (see CONTRIBUTING).
- Never commit secrets or `.env`.
- Do not resolve open questions (OQ items in specs, Provisional ADRs) on your own. Ask the user.
 
## Commands
 
```bash
# backend (repository root)
go build ./...
go test -race ./...
golangci-lint run
mockery
 
# frontend (web/, Node version from web/.nvmrc)
npm ci
npm run lint
npm test
npm run build
```
 