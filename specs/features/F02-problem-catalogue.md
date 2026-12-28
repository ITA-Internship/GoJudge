# Feature Spec: F02 – Problem Catalogue

---

## 1. Feature Metadata *(Required)*

| Field | Value |
|-------|-------|
| Feature ID | F02 |
| Title | Problem catalogue |
| Status | Approved |
| Responsible pair | Pair C |
| Reviewer pair | Pair A |
| GitHub Issue | [#61](https://github.com/ITA-Internship/GoJudge/issues/61) |
| Last updated | 2026-12-21 |

---

## 2. Overview and User Story *(Required)*

**Purpose:** Give every visitor one place that lists the published problems with their title, difficulty and solved state, so that they can see what the platform offers and choose what to solve next.

**User stories:**

> As a visitor or a learner,
> I want to browse and search the list of published problems with their title and difficulty,
> so that I can see what the platform offers and choose a problem to solve.

> As a signed-in learner,
> I want to see which problems I have already solved,
> so that I can choose what to solve next (F02-04).

**Expected value:** The catalogue is the entry point to the learner journey (catalogue → problem details F03 → editor F04 → submission F06). It is an MVP **Must** feature (MVP proposal §3, F02; product backlog §2). It is public, so that visitors can see the offer before they sign up.

---

## 3. Scope *(Required)*

The F02 backlog items split this feature as follows (product backlog §4.4):

| Item | Content | Covered by this spec |
|------|---------|----------------------|
| F02-01 | Problem persistence and published-status filter | Yes: published-only repository query, in the catalogue order (FR-08), read page by page (FR-09). |
| F02-02 | Catalogue list endpoint (title, difficulty); solved state returned as `unknown` until F02-04 | Yes: endpoint, pagination, title search, caching, query deadline. F02-02 is not in Sprint 3 (`sprint-03.md`, PR #54). |
| F02-03 | Catalogue UI (React list) | Yes: list, "Load more", search box, empty, no-match and error states. |
| F02-04 | Solved state populated from the learner's submissions | Partly: the solved-state values and the meaning of "solved" are fixed here (FR-05). The calculation is specified with F02-04. |

Title search (FR-11, FR-18) is not listed in the product backlog F02 items. It is delivered with F02-02 and F02-03; its backlog placement is OQ-06.

**In scope:**

- Public listing of published problems only, with ID, title, difficulty and solved state.
- A fixed order and keyset pagination of the list.
- Title search.
- Response caching and its invalidation.
- Performance targets for the API and the page.
- Behaviour for an empty catalogue, a search with no match, invalid parameters and storage failures.

**Out of scope:**

- Application code and database migrations (S3-08 and later items).
- The F02-04 solved-state calculation (only its values and meaning are fixed here).
- Problem details: statement, examples, starter template (F03, F04).
- Problem administration, draft and published management, admin views of drafts (F09).
- Filtering by difficulty or topic tags, and topic tags themselves (F11, excluded from the committed MVP; product backlog §1).
- Search in problem statements (OQ-05) and relevance ranking of search results.
- Hypermedia links (HATEOAS) in responses (OQ-04, an API-wide CON-03 decision).
- Rate limiting, and cache invalidation across API instances through messaging.
- Changes to CON-04, CON-05 or any architectural decision.

---

## 4. Functional Requirements *(Required)*

### 4.1 Functional requirements

Each requirement is numbered and observable.

**Content and access**

| ID | Requirement | Source |
|----|-------------|--------|
| FR-01 | The system shall list only problems whose status is **published**. | MVP proposal F02; CON-04 P-05; backlog F02-01 |
| FR-02 | The system shall never expose a draft (unpublished) problem through the catalogue: not as an entry, a search result, a count or in an error message. | CON-04 P-05 |
| FR-03 | Each catalogue entry shall contain exactly the problem ID, title, difficulty (an integer) and solved state. | Backlog F02, F02-02; CON-04 §3.2, C04-OQ-02 |
| FR-04 | The problem ID in an entry shall be the identifier used to open the problem details (F03) and to submit (F06, `problem_id`). | CON-04 §3.2 |
| FR-05 | The solved state shall be one of `solved`, `unsolved` or `unknown`. Until F02-04 is delivered, it shall be `unknown` for every entry. After F02-04, for a signed-in learner it shall be `solved` when the learner has at least one submission with the verdict `ACCEPTED` (CON-01) for that problem, and `unsolved` otherwise. For a caller who is not signed in, it shall always be `unknown`. | Backlog F02-02, F02-04; CON-01 |
| FR-06 | A catalogue entry shall contain no statement, test, starter template or any other problem content beyond FR-03. In particular, it shall contain no hidden content. | CON-04 V-02, V-04 |
| FR-07 | The catalogue shall be public. It shall not require authentication. Its route shall be explicitly allow-listed as public (F01 FR-12). Every caller shall receive the same entries; only the solved state differs after F02-04. | F01 FR-12 |

**Order, pagination and search**

| ID | Requirement | Source |
|----|-------------|--------|
| FR-08 | Entries shall be ordered by difficulty ascending, then title ascending, then ID ascending. The same order shall apply to search results. | Needed by FR-09 |
| FR-09 | The system shall return entries in pages. The page size is set by `page_size`: unset or `0` means the default of 20, and values above 100 are lowered to 100. A `next_page_token` shall be returned when more entries exist, and an empty string on the last page. The next page is requested with `page_token`. | Same rules as SPEC-F08 FR-09 |
| FR-10 | The system shall reject the following with `400 validation_error` and return no entries: a negative or non-integer `page_size`; a `page_token` that the server did not issue or that was changed; a `page_token` used with a different `q` from the request that issued it. | SPEC-F08 FR-10; FR-11 |
| FR-11 | The system shall support a title search with the parameter `q`. The search shall be case-insensitive. Leading and trailing spaces shall be ignored, and an empty or space-only `q` means no search. A problem matches when every word of `q` is the start of a word in its title. Characters other than letters and digits shall be treated as word separators, never as search operators. A `q` longer than 100 characters after trimming, or one that contains NUL (U+0000), shall be rejected with `400 validation_error`. Only the title is searched (OQ-05). | This spec (§6, Search) |
| FR-12 | When no entry matches (an empty catalogue, or a search with no match), the system shall return a successful empty list with an empty `next_page_token`, not an error. | S3-08 AC 3 |

**Failures, caching and freshness**

| ID | Requirement | Source |
|----|-------------|--------|
| FR-13 | The repository call shall have a deadline of 2 seconds, taken from the request context. When the problem storage is unavailable or the deadline is exceeded, the system shall respond `503 service_unavailable`. When any other unexpected error occurs, it shall respond `500 internal_error`. In neither case shall it return an empty or partial list as a success. | S3-08 AC 3; NFR-05; SPEC-F08 §7.1 error codes |
| FR-14 | A response that contains no learner-specific data shall be cached in the API process for at most 30 seconds. It shall be sent with `Cache-Control: public, max-age=30` and an `ETag`. A request whose `If-None-Match` matches the current `ETag` shall get `304 Not Modified` with no body. A response that contains learner-specific data (after F02-04) shall be sent with `Cache-Control: private, no-store`, and that data shall never be stored in the shared cache. | NFR-01, NFR-04 |
| FR-15 | A change to the published catalogue (publish, unpublish, title or difficulty change) shall be visible in catalogue responses within 30 seconds. Cached entries expire by time (FR-14). In addition, once F09 is delivered, the API instance that handles the change shall remove its own cached catalogue entries at once. | NFR-04 |

**Web UI (F02-03)**

| ID | Requirement | Source |
|----|-------------|--------|
| FR-16 | The catalogue page shall be reachable without signing in. It shall show one row per entry with the title, the difficulty label for its value (OQ-02) and a solved marker. It shall show no solved marker for `unknown`. Each row shall link to the problem details (F03). | Backlog F02-03; FR-07 |
| FR-17 | The page shall show the first page of entries, and a "Load more" control that loads the next page with `next_page_token`. The control shall be hidden when `next_page_token` is empty. | Same pattern as SPEC-F08 FR-19 |
| FR-18 | The page shall provide a search box. A search shall run when the visitor presses Enter or the search button. It shall restart the list from the first page. Clearing the search shall show the full list again. | FR-11 |
| FR-19 | The page shall show an empty-catalogue message when the catalogue has no entries. It shall show a different "no problems match your search" message when a search has no match. It shall show an error message with a "Try again" control when the request fails, and shall not show partial or stale rows as if they were current. | FR-12, FR-13; SPEC-F08 FR-21 |
| FR-20 | The page shall stop waiting for the catalogue request after 10 seconds and show the error state (FR-19). | NFR-06 |

### 4.2 Non-functional requirements

Performance targets for the catalogue. Each target is verified as listed in §10.

Measurement conditions for NFR-01 and NFR-02: the latency is measured in the API, from the start of the request to the end of the response. The catalogue holds 1,000 published problems, `page_size` is 20, and the load is 20 requests per second, on the local cluster or staging.

| ID | Requirement | p50 | p95 | p99 |
|----|-------------|-----|-----|-----|
| NFR-01 | Latency when the response is served from the cache | ≤ 10 ms | ≤ 25 ms | ≤ 50 ms |
| NFR-02 | Latency when the response is read from the database, with or without `q` | ≤ 50 ms | ≤ 150 ms | ≤ 300 ms |
| NFR-03 | The catalogue page shows the first page of entries within 2 seconds of navigation at p95, measured on staging. | — | ≤ 2 s | — |

| ID | Requirement |
|----|-------------|
| NFR-04 | Freshness: catalogue changes are visible within 30 seconds (FR-15). |
| NFR-05 | The repository call of one catalogue request takes at most 2 seconds; then it is cancelled (FR-13). |
| NFR-06 | Upper bound of waiting in the UI: 10 seconds (FR-20). |

---

## 5. Acceptance Criteria *(Required)*

### AC-01 – Only published problems are listed

- **Given** problem P1 is published and problem P2 is draft
- **When** the catalogue is requested, with and without a `q` that matches both titles
- **Then** the result contains P1 and does not contain P2

### AC-02 – Entry fields

- **Given** a published problem with a title and difficulty
- **When** the catalogue is requested
- **Then** its entry contains exactly `id`, `title`, `difficulty` (an integer) and `solved_state`

### AC-03 – Solved state is unknown before F02-04

- **Given** F02-04 is not delivered and a learner has an `ACCEPTED` submission for a published problem
- **When** the catalogue is requested, with or without a token
- **Then** the solved state of every entry is `unknown`

### AC-04 – Unpublished problem disappears

- **Given** a listed problem is then unpublished
- **When** the catalogue is requested 30 seconds or more later
- **Then** the problem is not listed

### AC-05 – Empty catalogue

- **Given** no problem is published
- **When** the catalogue is requested
- **Then** the response is `200` with an empty list and an empty `next_page_token`, and the page shows the empty-catalogue message

### AC-06 – Storage failure and deadline

- **Given** the requested page is not in the cache, and the problem storage is unavailable or the repository call takes longer than 2 seconds
- **When** the catalogue is requested
- **Then** the response is `503 service_unavailable` with no list, and the page shows the error message with "Try again"

### AC-07 – No hidden content

- **Given** a published problem with sample and hidden tests
- **When** the catalogue is requested
- **Then** the response contains no test content, test names, statement or starter template

### AC-08 – Public access

- **Given** a caller with no `Authorization` header
- **When** the catalogue is requested
- **Then** the response is `200` with the same entries that a signed-in learner receives

### AC-09 – Order and pages

- **Given** 25 published problems
- **When** the catalogue is requested with `page_size=10`, then again with each returned `next_page_token` as `page_token`
- **Then** the pages hold 10, 10 and 5 entries, the last page has an empty `next_page_token`, every problem appears exactly once, and entries are ordered by difficulty, then title, then ID

### AC-10 – Page parameter rules

- **Given** at least 101 published problems
- **When** the catalogue is requested without `page_size`, with `page_size=0` and with `page_size=500`, and then with `page_size=-1`, `page_size=abc`, a changed `page_token`, or a `page_token` used with a different `q`
- **Then** the first three return 20, 20 and 100 entries, and each of the others returns `400 validation_error` with no entries

### AC-11 – Title search

- **Given** published problems titled "Two Sum", "Sum of Digits" and "Binary Search"
- **When** the catalogue is requested with `q=sum`, `q=SU`, `q=two su`, `q=   ` and `q=xyz`
- **Then** they return "Two Sum" and "Sum of Digits"; the same two; only "Two Sum"; all three; and an empty list

### AC-12 – Search input rules

- **Given** the catalogue from AC-11
- **When** the catalogue is requested with a `q` of 101 characters, a `q` that contains NUL, and `q=sum & !*`
- **Then** the first two return `400 validation_error`, and the last returns `200` with "Two Sum" and "Sum of Digits", because the special characters are only separators

### AC-13 – Caching headers

- **Given** a caller with no token
- **When** the catalogue is requested twice, the second time with `If-None-Match` set to the `ETag` of the first response
- **Then** the first response has `Cache-Control: public, max-age=30` and an `ETag`, and the second response is `304 Not Modified` with no body

### AC-14 – Load more on the page

- **Given** 25 published problems
- **When** a visitor opens the catalogue page and presses "Load more"
- **Then** the page first shows 20 rows, then 25 rows with no duplicates, and the "Load more" control is hidden

### AC-15 – Search on the page

- **Given** the catalogue from AC-11
- **When** a visitor searches for "sum", then for "xyz", then clears the search
- **Then** the page shows the two matching rows, then the "no problems match your search" message, then all three rows

### AC-16 – Performance

- **Given** the measurement conditions of §4.2
- **When** the load test runs against the catalogue endpoint, once with a warm cache and once with the cache disabled
- **Then** the measured p50, p95 and p99 meet NFR-01 and NFR-02

---

## 6. Technical Design *(Required)*

**Component responsibilities:**

| Component | Responsibility |
|-----------|----------------|
| PostgreSQL | Stores problems as rows (CON-04 P-11, DEC-09 6.1 A). Table, columns and indexes per CON-05 §5.8 (indexes proposed in §7.2). |
| Problem repository (F02-01, Go) | Returns published problems only (FR-01, FR-02), in the FR-08 order, one page at a time with a keyset cursor (FR-09). Uses the request context and its deadline (FR-13). Reports storage errors as errors. Uses the INF-05 data-access layer (pgx, sqlc). The title-search condition (FR-11) is added with F02-02. |
| Go API (F02-02) | Public route (FR-07). Validates `page_size`, `page_token` and `q` (FR-10, FR-11). Encodes and checks page tokens. Sets the 2-second deadline (FR-13). Serves and invalidates the in-process cache, and sets `Cache-Control` and `ETag` (FR-14, FR-15). Sets the solved state (FR-05). |
| Web UI (F02-03) | Public page with the list, "Load more", search box, solved markers, and the empty, no-match and error states (FR-16 to FR-20). |

**Repository query (sketch; names follow CON-05 §5.8 once agreed):**

```sql
SELECT id, title, difficulty
FROM problems
WHERE status = 'published'
  AND ($search IS NULL OR to_tsvector('simple', title) @@ $search)
  AND ($cursor_difficulty IS NULL
       OR (difficulty, title, id) > ($cursor_difficulty, $cursor_title, $cursor_id))
ORDER BY difficulty, title, id
LIMIT $page_size + 1;
```

One extra row is read to know whether a `next_page_token` is needed.

**Page token.** The page token is an opaque, URL-safe string that encodes the last entry's difficulty, title and ID, and the `q` it was issued for. It is encrypted with a server key, as in SPEC-F08, so that the client cannot read, change or build it.

**Why keyset pagination.** It is chosen over page numbers for performance: the cost of a page does not grow with its position. It also means that a problem published while a visitor is paging does not shift rows or show a row twice. The UI uses "Load more", which fits keyset pagination and matches SPEC-F08.

**Search.** Search uses the PostgreSQL built-in full-text search with the `simple` configuration, so that it does not depend on a language and needs no extension. `$search` is a prefix query built from the words of `q`: each word gets a prefix match, and all words must match. Each word is reduced to letters and digits before the query is built, and the query is passed as a bound parameter, so that no user input is interpreted as SQL or as `tsquery` syntax.

**Cache.** The cache is in-process and bounded in size. Its key is the normalised `q`, the page size and the page-token cursor. It needs no new infrastructure: no Redis and no external cache. If a library is needed for it, the library is raised for approval first (CONTRIBUTING §6). Entries expire after 30 seconds. With several API instances, each instance has its own cache, and changes reach every instance within the 30-second limit (FR-15). The `ETag` is a hash of the response body. The cache never stores learner-specific data (FR-14).

**Dependencies:**

- CON-04 (Draft, on `main`; DEC-09 applied in PR #70): §3.2 problem fields, P-05 published status, P-11 storage in PostgreSQL rows.
- CON-05 §5.8 (PR #69): the `problems` table (catalogue fields only) and the indexes proposed in §7.2.
- INF-05: migrations and data access (S3-06).
- CON-03: the OpenAPI contract for the endpoint (not started; OQ-01, OQ-04).
- F01: public-route allow-list (FR-12) and, for F02-04, the caller's identity.
- F08 (F08-01): the submissions that F02-04 reads to compute the solved state.
- Sprint 3 plan (`docs/planning/sprint-03.md` and `sprint-03-issues.md`, PR #54): S3-07 and S3-08 scope; "S3-08 AC 3" in §4 refers to acceptance criterion 3 of S3-08 there.

**Architecture decisions:**

- DEC-09 (approved): problems are stored as PostgreSQL rows.
- No new architectural decision is introduced. Pagination parameters and keyset pagination follow SPEC-F08 (Google AIP-158). Search uses built-in PostgreSQL features. The cache is in-process and uses no new infrastructure.

---

## 7. Contracts *(Conditional)*

### 7.1 API Endpoints

| Method | Path | Purpose | Auth required |
|--------|------|---------|---------------|
| GET | `/api/v1/problems` (proposed; final path in CON-03, OQ-01) | List published problems, page by page, with an optional title search | No (public, FR-07) |

**Query parameters:**

| Name | Type | Required | Rules |
|------|------|----------|-------|
| `page_size` | integer | No | Unset or `0`: default 20. Above 100: lowered to 100. Negative or not an integer: `400` (FR-09, FR-10). |
| `page_token` | string | No | Value of `next_page_token` from an earlier response with the same `q`. Any other value: `400` (FR-10). |
| `q` | string | No | Title search (FR-11). Trimmed; empty means no search; more than 100 characters or NUL: `400`. |

**Request headers:** `If-None-Match` is optional (FR-14). No `Authorization` header is needed.

**Success response `200`:**

```json
{
  "problems": [
    {
      "id": "3f1c2a9e-8b4d-4c1e-9a2f-5d6e7f8a9b0c",
      "title": "Two Sum",
      "difficulty": 800,
      "solved_state": "unknown"
    }
  ],
  "next_page_token": "Q2hVS..."
}
```

| Field | Type | Meaning |
|-------|------|---------|
| `problems` | array | Entries in the FR-08 order. May be empty (FR-12). |
| `problems[].id` | string (UUID, OQ-03) | Problem ID (FR-04). |
| `problems[].title` | string | Title, at most 120 characters. |
| `problems[].difficulty` | integer | Difficulty value. Value set and UI labels: OQ-02. |
| `problems[].solved_state` | string | `solved`, `unsolved` or `unknown` (FR-05). |
| `next_page_token` | string | Opaque. Empty string on the last page. |

**Response headers:** `Cache-Control` and `ETag`, as in FR-14.

**Other responses** (error envelope of F01 §7.1, as in SPEC-F06 and SPEC-F08):

| Status | `code` | When |
|--------|--------|------|
| `304` | — | `If-None-Match` matches the current `ETag` (FR-14). No body. |
| `400` | `validation_error` | Invalid `page_size`, `page_token` or `q` (FR-10, FR-11). |
| `500` | `internal_error` | Unexpected server error. Generic message only. |
| `503` | `service_unavailable` | Storage unavailable, or the 2-second deadline is exceeded (FR-13). |

```json
{ "error": { "code": "validation_error", "message": "Invalid query parameter: q." } }
```

### 7.2 Data Models

Logical fields used by the catalogue (CON-04 §3.2). Final types, constraints, column names and indexes belong to CON-05 §5.8.

| Field | Meaning | Source |
|-------|---------|--------|
| ID | Problem identifier (proposed: UUID; OQ-03) | CON-04 §3.2 |
| Title | Non-empty text, at most 120 characters | CON-04 §3.2, C04-OQ-01 |
| Difficulty | Required integer; value set per OQ-02 | CON-04 §3.2, C04-OQ-02 |
| Status | `draft` or `published` | CON-04 P-05 |

Solved state is not stored in `problems`. F02-04 derives it for each learner from the learner's submissions.

**Indexes proposed to CON-05 §5.8:**

| # | Index | Supports | Needed by |
|---|-------|----------|-----------|
| IDX-01 | B-tree partial index on `(difficulty, title, id)` `WHERE status = 'published'` | Published-only list in the FR-08 order, with keyset pages, without a sort step | F02-01 |
| IDX-02 | GIN expression index on `to_tsvector('simple', title)` `WHERE status = 'published'` | Title search (FR-11) | F02-02 |

The primary key on `id` is assumed. No other index is needed by the catalogue.

### 7.3 Messaging Contracts

Not applicable: the catalogue publishes and consumes no messages. Cache invalidation across instances does not use messaging (FR-15).

### 7.4 State Transitions

Not changed by this feature. The catalogue reads the `draft` / `published` status, which F09 sets.

---

## 8. Edge Cases and Failure Handling *(Conditional)*

| Scenario | Expected behaviour |
|----------|--------------------|
| No published problems | `200` with an empty list; the page shows the empty-catalogue message (FR-12, FR-19). |
| Search with no match | `200` with an empty list; the page shows the "no problems match your search" message (FR-12, FR-19). |
| `q` is empty or only spaces | Treated as no search (FR-11). |
| `q` contains operators or punctuation, such as `& ! * : ( )` | Treated as separators; no error (FR-11, AC-12). |
| `q` longer than 100 characters, or contains NUL | `400 validation_error` (FR-11). |
| Invalid `page_size`, a changed `page_token`, or a token reused with a different `q` | `400 validation_error`, no entries (FR-10). |
| Storage unavailable, or the query exceeds 2 seconds | `503 service_unavailable`, no list; nothing is served from an expired cache entry (FR-13). |
| Problem unpublished, or its title or difficulty changed, while cached | Visible within 30 seconds (FR-15). |
| Problem published or unpublished while a visitor is paging | No row is shown twice. A problem published before the current cursor position appears only when the list is reloaded. |
| Problem unpublished after its details link was rendered | Handled by F03 (problem details), not by F02. |
| Duplicate titles | Allowed; entries are told apart by ID, and the order stays fixed (FR-08). |
| UI request takes longer than 10 seconds | The page shows the error state (FR-20). |

---

## 9. Security Considerations *(Required)*

- [x] **Authentication:** Not required. The catalogue is public (FR-07), so that visitors can see what the platform offers before they sign up. Its route is explicitly allow-listed as public, as F01 FR-12 requires. Until F02-04, the API reads no identity on this route. How F02-04 handles an optional token is OQ-07.
- [x] **Authorisation:** Every caller receives the same published entries. Drafts are never visible through the catalogue (FR-02). Admin views of drafts belong to F09.
- [x] **Input validation:** The API validates `page_size`, `page_token` and `q` (FR-10, FR-11). Page tokens are encrypted and issued by the server, and they are bound to their `q`. Each word of `q` is reduced to letters and digits, and the search is passed as a bound parameter. No input is concatenated into SQL or into `tsquery` syntax.
- [x] **Sensitive data:** Entries contain only the published catalogue fields: no hidden content and no other problem content (FR-06, CON-04 V-02). Shared caches (the in-process cache and any `Cache-Control: public` cache) hold only this public data. Learner-specific solved state is sent with `Cache-Control: private, no-store` and is never stored in a shared cache (FR-14). Titles are untrusted text and are rendered as plain text in the UI.
- [x] **Abuse of the public endpoint:** The work done by each request is bounded by `page_size` ≤ 100, `q` ≤ 100 characters and the 2-second deadline (FR-13), and the cache absorbs repeated requests (FR-14). Rate limiting is not part of the MVP and is outside this spec.
- [x] **Execution isolation:** Not applicable: the catalogue runs no learner code.

---

## 10. Verification Plan *(Required)*

| AC / NFR | Verification type | Test or scenario | Automated? |
|----------|-------------------|------------------|------------|
| AC-01 | Unit + integration (F02-01, F02-02) | Published and draft fixtures, with and without `q`; DB integration test | Yes |
| AC-02 | Integration (F02-02) | The response entry has exactly the FR-03 fields; `difficulty` is an integer | Yes |
| AC-03 | Integration (F02-02) | Every `solved_state` is `unknown`, with and without a token | Yes |
| AC-04 | Integration (F02-02) | Unpublish a fixture; the next request after the TTL no longer lists it (TTL configurable in tests) | Yes |
| AC-05 | Integration (F02-02) + UI test (F02-03) | Empty repository: `200`, empty list, empty token; empty-catalogue message | Yes |
| AC-06 | Unit (F02-02) + UI test (F02-03) | Repository error and repository delay above the deadline: `503`, no list; UI error state with "Try again" | Yes |
| AC-07 | Integration (F02-02) | Response searched for the test names and inputs of a fixture with hidden tests (CON-04 §5.2) | Yes |
| AC-08 | Integration (F02-02) | Request with no `Authorization` header returns `200` and the same entries as with a token | Yes |
| AC-09 | Integration (F02-01, F02-02) | 25 fixtures, `page_size=10`: pages of 10, 10 and 5, each problem once, FR-08 order | Yes |
| AC-10 | Integration (F02-02) | Table test of `page_size` and `page_token` values | Yes |
| AC-11 | Integration (F02-02) | Table test of `q` values on the AC-11 fixtures | Yes |
| AC-12 | Integration (F02-02) | `q` of 101 characters, with NUL, and with special characters | Yes |
| AC-13 | Integration (F02-02) | Check `Cache-Control` and `ETag`; repeat with `If-None-Match` and expect `304` | Yes |
| AC-14 | UI test (F02-03) | Mocked API with 25 entries; press "Load more" | Yes |
| AC-15 | UI test (F02-03) | Mocked API; search "sum", "xyz", then clear | Yes |
| AC-16, NFR-01, NFR-02 | Performance (F02-02) | Go load test in the repository against 1,000 fixtures, reporting p50, p95 and p99, warm cache and cache disabled. Not run in every CI build. | Yes (on demand) |
| NFR-03 | End-to-end (F02-03) | Time to the first rendered page on staging, p95 over repeated runs | No |
| NFR-04 to NFR-06 | Covered by AC-04, AC-06 and a UI test with a delayed mocked API (10-second timeout) | — | Yes |

---

## 11. Dependencies and Open Questions *(Required)*

**Related features:**

- F01 – Accounts and access: public-route allow-list (F01 FR-12); the caller's identity for F02-04.
- F03 – Problem details: the catalogue entry links to the details page by problem ID (FR-04, FR-16). Whether problem details need sign-in is decided by F03. The behaviour for a problem unpublished after the list was shown belongs to F03.
- F04 / F06 – Editor and submission: use the same problem ID (`problem_id`).
- F08 – Submission history: its empty-history page links to the catalogue (F08 FR-18). Its submissions are the input of F02-04. F02 reuses its pagination rules.
- F09 – Problem administration: sets the `draft` / `published` status, and removes cached catalogue entries on change (FR-15).
- F11 – Catalogue filters: excluded from the committed MVP; not covered here.

**Open questions:**

None of these questions blocks approval of this specification. Each one blocks the later item named in the "Blocks" column.

| # | Question | Owner | Blocks | Proposed default | Status |
|---|----------|-------|--------|------------------|--------|
| OQ-01 | Final endpoint path and the exact OpenAPI schema. | Pair C, CON-03 owner | F02-02 | `GET /api/v1/problems`, consistent with `/api/v1/submissions` (SPEC-F06, SPEC-F08); schema as in §7.1 | Open |
| OQ-02 | Difficulty value set, and its labels in the UI (CON-04 C04-OQ-02). Difficulty is stored as an integer (FR-03). | Mentor | CON-05 §5.8 range check; F02-01; F02-03 labels | One of: a numeric rating 800–3500 (C04-OQ-02 default); LeetCode style 1–3 shown as Easy, Medium, Hard; Codewars style kyu shown as labels. Decided in CON-04 C04-OQ-02. | Open |
| OQ-03 | Problem ID type (CON-04 §3.2; closes CON-05 C05-OQ-21). | Pair C, Pair D | CON-05 §5.8; F02-01 | UUID (CON-04 §3.2 proposed) | Open |
| OQ-04 | Should list responses carry hypermedia links (HATEOAS), for example `links.next`? This is an API-wide choice. | CON-03 owner, Mentor | CON-03 | Not in the MVP: `next_page_token` as in SPEC-F08. If CON-03 adopts links, F02 and F08 adopt them together. | Open |
| OQ-05 | Should the search also cover the problem statement? | Mentor | F02-02 | No in the MVP: title only (FR-11). The statement belongs to F03, and its format is open (CON-04 C04-OQ-03). | Open |
| OQ-06 | Backlog placement and estimate for the title search and caching. | Mentor | F02-02, F02-03 planning | Delivered with F02-02 and F02-03; the backlog sizes of both items are updated. | Open |
| OQ-07 | On the public route after F02-04: how is an optional token handled? | F02-04 owner | F02-04 | No token: treated as not signed in (`unknown`). An invalid token: `401` (F01 FR-10), not silently treated as not signed in. | Open |

**Blockers:**

- For this specification: none.
- For F02-01 (S3-08): approval of this specification; OQ-02 and OQ-03 resolved, either in the agreed CON-05 §5.8 or by a decision recorded before F02-01 starts; the 120-character title limit and IDX-01 included in the agreed CON-05 §5.8; and the INF-05 data-access layer (S3-06).
- For F02-02 and F02-03: OQ-01, OQ-04, OQ-05 and OQ-06; CON-03; IDX-02 in CON-05 §5.8. Not scheduled in Sprint 3.
- For F02-04: OQ-07 and F08-01.

---

## 12. Review and Approval *(Required)*

| Role | Name or pair | Date | Outcome |
|------|--------------|------|---------|
| Author | Pair C | 2026-12-03 | Submitted |
| Reviewer | Pair A (yanferens) | 2026-12-21 | Approved |

The status is **Approved**. Review comments were resolved in PR #72. The open questions in section 11 do not block this approval; each one blocks only the item named in its "Blocks" column (OQ-01, OQ-04, OQ-05 and OQ-06 block F02-02).

**Approval checklist:**

- [x] Acceptance criteria are unambiguous and numbered.
- [x] Every required contract is defined and agreed.
- [x] Every acceptance criterion has a verification entry.
- [x] Security considerations are documented.
- [x] No critical open questions remain.
- [x] Reviewer is from a different pair.
