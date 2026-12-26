# CON-03: OpenAPI Contract for MVP Endpoints

| Field | Value |
|-------|-------|
| Contract ID | CON-03 (initial slice: `CON-03a`) |
| Status | Draft (Partial — `CON-03a` only) |
| Owner | Pair B (Sprint 3) |
| Reviewer pair | A pair other than Pair B, named on the pull request |
| Dependent pairs | Pair A, Pair C, Pair D (consumers of API auth, error envelope, frontend integration, and `INF-06`) |
| OpenAPI document | [`api/openapi.yaml`](../../api/openapi.yaml) (OpenAPI `3.0.3`) |
| GitHub Issue | [#75](https://github.com/ITA-Internship/GoJudge/issues/75) (`CON-03a`) |
| References | [`SPEC-F01`](../../specs/features/F01-accounts-and-access.md), [`CON-05`](CON-05.md), [`docs/architecture/http-server.md`](../architecture/http-server.md), [`docs/architecture/logging.md`](../architecture/logging.md) |
| Last updated | 2026-12-26 |

> **Partial scope (`CON-03a`).** This initial slice defines only the OpenAPI baseline and the authentication and caller profile surface delivered by `F01-01`. Merging `CON-03a` establishes the agreed input for `INF-06` and frontend authentication work, and does **not** imply completion or formal approval of the full `CON-03` MVP contract.

---

## 1. Purpose and Scope

`CON-03` is the version-controlled OpenAPI 3.x contract for the GoJudge HTTP API. It serves as the shared API baseline for backend implementation, frontend integration, and automated contract validation in CI (`INF-06`).

**In scope (`CON-03a`):**

- Initial OpenAPI `3.0.3` document at [`api/openapi.yaml`](../../api/openapi.yaml).
- Reusable Bearer JWT security scheme (`BearerAuth`).
- Caller profile endpoint (`GET /api/v1/me`) matching `SPEC-F01` §7.1 and `F01-01`.
- Reusable response headers (`X-Request-ID`, `Cache-Control: no-store`), profile schemas (`UserProfile`, `UserRole`), and JSON error envelope (`ErrorResponse`, `ErrorDetail`, `ErrorCode`, `UnauthorizedError`, `ServiceUnavailableError`).
- Representative response examples with synthetic, non-sensitive values.

**Out of scope (`CON-03a`):**

- OpenAPI coverage of endpoints outside `F01-01` (health probes `/livez` and `/readyz`, RBAC-protected routes from `F01-02`, and MVP endpoints for `F02`–`F09`).
- `403 Forbidden` responses (introduced with `F01-02` when role-restricted endpoints are added).
- OpenAPI validation in CI (`INF-06`), automatic client/server code generation, and Swagger UI hosting.
- Changes to authentication or role-management architecture.

---

## 2. OpenAPI Document and Extension Rules

The normative machine-readable specification is [`api/openapi.yaml`](../../api/openapi.yaml).

- **OpenAPI version:** `3.0.3` (chosen for broad compatibility across CI validators and Go/TypeScript tooling).
- **Shared-file ownership:** `api/openapi.yaml` is a shared contract file (Product Backlog §8, `RSK-13`). Changes are merged in order, reviewed by a non-author pair, and agreed by dependent pairs (`CONTRIBUTING.md` §5.2).
- **Extending `CON-03`:** Subsequent features (`F01-02`, `F02`–`F09`) extend [`api/openapi.yaml`](../../api/openapi.yaml) by:
  - relying on top-level `security: [{ BearerAuth: [] }]` so every new operation is protected by default (deny by default), and explicitly declaring `security: []` on any route intentionally exposed as public,
  - reusing `#/components/schemas/ErrorResponse`, `#/components/responses/UnauthorizedError`, `#/components/responses/ServiceUnavailableError`, and `#/components/headers/XRequestId`,
  - adding new values to `ErrorCode` and new reusable error responses (such as `403 Forbidden`) only when the corresponding feature endpoints are introduced.

---

## 3. Contract Summary (`F01-01`)

### 3.1 Authentication Scheme

| Scheme name | Type | Header format | Validation rules |
|-------------|------|---------------|------------------|
| `BearerAuth` | `http` (`bearer`, `JWT`) | `Authorization: Bearer <access_token>` | RS256 signature against cached IdP JWKS (5m TTL, 24h stale-cache grace), configured `iss` and `aud`, `exp` with bounded clock skew, and non-empty `sub` (1–255 chars). Token role claims are ignored. |

Registration, sign-in, and sign-out take place at the identity provider and are not GoJudge API endpoints.

### 3.2 Endpoint

| Method | Path | Operation ID | Auth | Status codes |
|--------|------|--------------|------|--------------|
| `GET` | `/api/v1/me` | `getCurrentUser` | `BearerAuth` | `200`, `401`, `503` |

- **Request:** No body, no query parameters, and no role input.
- **Success (`200 OK`):** JSON object `UserProfile` containing `id` (local UUID), `email` (`string | null`, max 320 chars), `display_name` (`string | null`, max 100 chars), and `role` (`learner` or `administrator`). All four keys are always present; `email` and `display_name` serialize as `null` when absent. `auth_subject`, tokens, and credentials are never returned.
- **Errors (`401`, `503`):** Standard JSON envelope `{"error": {"code": "...", "message": "..."}}` with generic messages that never leak parser diagnostics, claim values, or token contents:
  - `401` → `code: "unauthorized"`, `message: "Authentication required."`
  - `503` → `code: "service_unavailable"`, `message: "Authentication service unavailable."`
- **Response headers:**
  - `X-Request-ID`: echoed or generated correlation ID (`[A-Za-z0-9_-]{1,64}`) set on every response by HTTP server middleware (`INF-07`).
  - `Cache-Control: no-store`: prevents intermediaries and clients from caching error responses (`401`, `503`) and authenticated profile responses (`200`).

### 3.3 Extension: Problem Catalogue (`F02-02`)

Proposed with `F02-02` (S4-06), following [`SPEC-F02`](../../specs/features/F02-problem-catalogue.md) §7.1 (Approved). Agreement of the dependent pairs is recorded on the pull request.

| Method | Path | Operation ID | Auth | Status codes |
|--------|------|--------------|------|--------------|
| `GET` | `/api/v1/problems` | `listProblems` | Public (`security: []`) | `200`, `304`, `400`, `500`, `503` |

- **Path:** `/api/v1/problems`, the proposed default of `SPEC-F02` OQ-01, consistent with `/api/v1/submissions` (`SPEC-F06`, `SPEC-F08`).
- **Query parameters:** `page_size` (integer; unset or `0` → 20, above 100 → 100, negative or not an integer → `400`), `page_token` (opaque, from `next_page_token`, bound to the same `q`), `q` (title search, at most 100 characters after trimming, no NUL).
- **Success (`200 OK`):** `ProblemCataloguePage` — `problems` (array of `ProblemSummary`: `id`, `title`, `difficulty`, `solved_state`, nothing else) and `next_page_token` (empty string on the last page). No hypermedia links (`SPEC-F02` OQ-04 proposed default).
- **Pagination:** keyset, with the parameter names of Google AIP-158 (`page_size`, `page_token`, `next_page_token`). This answers C03-OQ-05 for the catalogue; `F08` is expected to use the same shape.
- **Caching:** `200` and `304` carry `Cache-Control: public, max-age=30` and a strong `ETag`; `If-None-Match` with the current `ETag` gives `304` with no body. Error responses carry `Cache-Control: no-store`.
- **New error codes:** `validation_error` (`400`) and `internal_error` (`500`), added to `ErrorCode` with the reusable responses `ValidationError` and `InternalError`. `503` uses `CatalogueUnavailableError` (`code: service_unavailable`, `message: "Problem catalogue unavailable."`), because the existing `ServiceUnavailableError` describes authentication failures.

---

## 4. Dependent Pairs

| Dependent pair | Dependency on `CON-03a` |
|----------------|-------------------------|
| Pair A | Frontend integration (`F01-03` and subsequent UI work consuming `/api/v1/me` and the standard error envelope) and future API extensions (`F02`–`F08`). |
| Pair C | Future API extensions and alignment with error envelope / OpenAPI conventions across backend features. |
| Pair D | Alignment with `SPEC-F01` (`OQ-7`), `CON-05` (`users` profile fields), and future API extensions. |

Pair B also consumes `CON-03a` directly as the input specification for `INF-06` (OpenAPI validation in CI) and `F01-01` (`GET /api/v1/me` handler).

---

## 5. Open Questions

| ID | Question | Related | Owner | Blocking `CON-03a`? | Current baseline in `api/openapi.yaml` |
|----|----------|---------|-------|---------------------|------------------------------------|
| C03-OQ-01 | Confirm the shared error envelope and cross-feature error codes (including `403 forbidden`, `400 validation_error`, `500 internal_error`) across future endpoints (`F01-02`, `F06`, `F08`). | `SPEC-F01 OQ-7`, `TST-05 MQ-07` | Pair B, Pair D, dependent pairs | No (for `CON-03a`); Yes for later extensions | Envelope `{"error":{"code","message"}}` with `unauthorized` and `service_unavailable` for `F01-01`. |
| C03-OQ-02 | Confirm which exact claims (`email`, `name`) are populated in production Auth0 access tokens. | `SPEC-F01 OQ-5` | Pair B / Auth0 tenant owner | No | `email` and `display_name` are documented as `nullable: true`, matching `SPEC-F01` §7.1. |
| C03-OQ-03 | Confirm that `GET /api/v1/me` `200 OK` responses set `Cache-Control: no-store` consistently with `401` and `503` error responses. | `F01-01` handler | Pair B | No | Documented on `200`, `401`, and `503` responses in `api/openapi.yaml` to prevent caching caller PII. |
| C03-OQ-04 | Confirm whether `405 Method Not Allowed` responses from the HTTP router should later be standardized onto the JSON `ErrorResponse` envelope across `/api/v1/*` routes. | `docs/architecture/http-server.md` | Pair B / API owners | No | Not documented on `GET /api/v1/me` in `CON-03a`; deferred to a later API-wide extension if needed. |
| C03-OQ-05 | Confirm keyset pagination parameters and response shapes (`page_size`, `page_token`, `next_page_token`) before adding list endpoints. | `SPEC-F08 OQ-02`, `TST-05 MQ-08` | Pair A, `CON-03` owner | No (out of `CON-03a` scope) | Proposed with the `F02-02` extension (§3.3): AIP-158 names, opaque keyset `page_token`, empty `next_page_token` on the last page. Pending agreement of the dependent pairs. |

---

## 6. Agreement Record

| Dependent pair | Agreed? | Recorded on | Date |
|----------------|---------|-------------|------|
| Pair A | Pending | — | — |
| Pair C | Pending | — | — |
| Pair D | Pending | — | — |

*Agreement on this table covers the `CON-03a` baseline (`BearerAuth`, `GET /api/v1/me`, profile and error schemas). Recording agreement satisfies `CON-03a` and unblocks `INF-06`, without marking the full `CON-03` MVP contract complete.*

---

## 7. Change Log

| Date | Change | Author |
|------|--------|--------|
| 2026-12-09 | Initial `CON-03a` OpenAPI `3.0.3` specification and contract summary covering `F01-01` authentication and `GET /api/v1/me` (issue #75). | Pair B |
| 2026-12-10 | Review fixes: moved OpenAPI specification to `api/openapi.yaml` and moved `BearerAuth` to top-level `security` so new endpoints are protected by default (`security: []` for public routes). | Pair B |
| 2026-12-26 | Proposed extension §3.3 for `F02-02`: public `GET /api/v1/problems` with keyset pagination, title search, `ETag` caching, and the error codes `validation_error` and `internal_error`. | Pair B |
