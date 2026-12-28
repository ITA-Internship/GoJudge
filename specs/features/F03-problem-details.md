# Feature Spec: F03 – Problem Details

---

## 1. Feature Metadata *(Required)*

| Field | Value                                                              |
|-------|--------------------------------------------------------------------|
| Feature ID | F03                                                                |
| Title | Problem details                                                    |
| Status | In Review                                                          |
| Responsible pair | Pair D                                                             |
| Reviewer pair | Named on the pull request (a pair other than Pair D)               |
| GitHub Issue | [#82](https://github.com/ITA-Internship/GoJudge/issues/82) (S4-01) |
| Last updated | 2026-12-15                                                         |

---

## 2. Overview and User Story *(Required)*

**Purpose:** Show one published problem with what a learner needs to solve it (statement, examples, package, required symbol, starter template), and never anything that belongs to the judge.

> As a visitor or a learner,
> I want to open a published problem and read its statement and examples, and start the editor from its starter template,
> so that I can understand the task and start solving it.

**Expected value:** The second step of the learner journey (catalogue F02 → details F03 → editor F04 → submission F06). MVP **Must** feature (MVP proposal §3).

---

## 3. Scope *(Required)*

**In scope:** F03-01 (details endpoint, Pair B) and F03-02 (problem page, Pair A): response fields, hidden-content exclusions, published/draft/missing behaviour, statement rendering, hand-over of the starter template to the editor, and the CON-03 / CON-05 extensions they need (§7).

**Out of scope:** code and migrations; editor behaviour (F04); running samples (F05); submitting (F06); solved state (F02-04); problem administration and draft views (F09); changes to CON-04 or any decision (raised as open questions instead, CON-04 §7.1).

**Gate:** no migration or endpoint code until OQ-01, OQ-02 and the Pair B and Pair C agreements (§12) are resolved.

---

## 4. Functional Requirements *(Required)*

### 4.1 API (F03-01)

| ID | Requirement | Source |
|----|-------------|--------|
| FR-01 | The system shall return the details of a problem only when it exists and is **published**. | CON-04 P-05 |
| FR-02 | A draft problem and a missing problem shall both give `404 not_found` with an identical body, so that drafts cannot be detected. | SPEC-F02 FR-02, SPEC-F06 FR-03 |
| FR-03 | A `problemId` that is not a valid UUID shall give `400 validation_error`, without a database query. | SPEC-F06 §7.1 |
| FR-04 | The endpoint shall be public and explicitly allow-listed (F01 FR-12). It shall not read the caller's identity; every caller gets the same response (OQ-03). | SPEC-F02 FR-07 |
| FR-05 | A `200` response shall contain exactly `id`, `title`, `difficulty`, `statement`, `package`, `symbol` and `starter_template` (§7.1). `id`, `title` and `difficulty` equal the catalogue entry. | CON-04 §3.2, §3.4; SPEC-F02 FR-03 |
| FR-06 | `statement` shall be Markdown that contains the input/output contract, the constraints and at least one public example, as in the TST-01 `statement.md` (OQ-01, OQ-02). | CON-04 C04-OQ-03, C04-OQ-04 |
| FR-07 | `package` and `symbol` shall be the fixed Go package and the declaration the learner must implement (names as in TST-01 `problem.json`). | CON-04 §3.4, T-09 |
| FR-08 | `starter_template` shall be returned byte for byte as stored, or `null` when there is none. The API does not validate it; the editor decides whether it is usable (SPEC-F04 FR-12). | CON-04 T-01, T-04 |
| FR-09 | No response (success or error) shall contain hidden test content, sample test code, the reference solution, limits (C04-OQ-05), the status or timestamps. The data access shall not read test assets or the reference solution at all. | CON-04 V-02, V-04, V-12 |
| FR-10 | The repository call shall have a 2-second deadline. Storage unavailable or deadline exceeded gives `503 service_unavailable`; any other unexpected error gives `500 internal_error`. | SPEC-F02 FR-13 |
| FR-11 | A `200` shall carry `Cache-Control: public, max-age=30` and an `ETag`; a matching `If-None-Match` gives `304` with no body. Errors carry `Cache-Control: no-store`. Changes (including unpublishing) are visible within 30 seconds. | SPEC-F02 FR-14, FR-15 |

### 4.2 Web UI (F03-02)

| ID | Requirement | Source |
|----|-------------|--------|
| FR-12 | The page shall be public and show the title, difficulty label, statement, package and symbol. | Backlog F03-02 |
| FR-13 | The statement shall be rendered as CommonMark without raw HTML (shown as text), with links only for `http`/`https` (`rel="noopener noreferrer nofollow"`), and without loading images (alt text shown). Package and symbol are plain text. | C04-OQ-03; CON-04 T-02 |
| FR-14 | For a signed-in learner, the page shall host the editor and pass it `starter_template` from the same response; the editor makes no request of its own. A visitor sees a "Sign in to solve this problem" prompt instead. | SPEC-F04 §6, AC-01 |
| FR-15 | On `404` or `400` the page shall show "Problem not found" with a link to the catalogue. On any other failure, or after 10 seconds, it shall show an error with "Try again", with no automatic retry; the editor follows SPEC-F04 FR-13. | SPEC-F04 FR-13, OQ-13 |

### 4.3 Non-functional requirements

| ID | Requirement |
|----|-------------|
| NFR-01 | API latency from the database: p95 ≤ 100 ms with 1,000 published problems at 20 requests per second. |
| NFR-02 | UI timeout 10 seconds (FR-15); proposed to close SPEC-F04 OQ-13. |

---

## 5. Acceptance Criteria *(Required)*

Fixtures are the TST-01 reference problems (`binary-search`, `sum-handler`; PR #79), stored as **published**.

### AC-01 – Published problem

- **Given** the published problem `binary-search`
- **When** its details are requested, with and without a learner token
- **Then** both responses are `200` and identical, with exactly the seven FR-05 fields, each equal to the stored value (`statement.md`, `package`, `symbol`, `starter.go`)

### AC-02 – Draft and missing look the same

- **Given** a draft problem and a random UUID that is not a problem
- **When** the details of each are requested
- **Then** both are `404 not_found` with identical bodies

### AC-03 – Invalid ID

- **Given** the path values `abc` and a UUID with one character removed
- **When** the details are requested
- **Then** each is `400 validation_error` and no database query is made

### AC-04 – No hidden content

- **Given** the published problem `sum-handler`
- **When** its details, a draft and a missing problem are requested
- **Then** no response contains a hidden test name or test-case value from `hidden_test.go`, code from `sample_test.go`, or code from `reference/solution.go`

### AC-05 – Starter template unchanged

- **Given** stored templates: the TST-01 `starter.go`; none; only spaces; `\r\n` line endings; text with `<script>alert(1)</script>`
- **When** the details are requested
- **Then** `starter_template` is the stored text byte for byte, or `null` for "none"

### AC-06 – Editor opens from the response

- **Given** a signed-in learner with no preserved work, and the AC-05 problems with the TST-01 template, none, and only spaces
- **When** the learner opens each page
- **Then** the editor shows the TST-01 template exactly for the first, is empty with the "no usable starter template" notice for the others (SPEC-F04 AC-02, AC-03), and each page sends one details request

### AC-07 – Unpublished problem disappears

- **Given** a published problem whose details were returned
- **When** it is unpublished and requested 30 seconds or more later
- **Then** the response is `404 not_found`

### AC-08 – Storage failure

- **Given** the storage is unavailable, or the query takes longer than 2 seconds
- **When** the details are requested
- **Then** the response is `503 service_unavailable` with no problem data

### AC-09 – Caching

- **Given** a published problem
- **When** it is requested twice, the second time with the first `ETag` in `If-None-Match`
- **Then** the first has `Cache-Control: public, max-age=30` and an `ETag`; the second is `304` with no body

### AC-10 – Safe statement rendering

- **Given** a statement with a heading, a Go code block, `<img src=x onerror=alert(1)>`, `[a](javascript:alert(1))`, `[b](https://go.dev)` and `![d](https://example.com/d.png)`
- **When** a visitor opens the page
- **Then** the heading and code block are rendered; the HTML appears as text; `a` is not a link; `b` is a link with `rel="noopener noreferrer nofollow"`; the image is not loaded; no script runs

### AC-11 – Not found and error pages

- **Given** the API answers `404`, `400`, `503`, or does not answer within 10 seconds
- **When** the page is opened, and "Try again" is pressed after recovery
- **Then** `404`/`400` show "Problem not found" with a catalogue link; `503` and the timeout show the error with "Try again" and no automatic retry; after the retry the page shows the problem

### AC-12 – Visitor

- **Given** a caller who is not signed in
- **When** the caller opens a published problem
- **Then** the statement, package and symbol are shown, and the sign-in prompt replaces the editor

---

## 6. Technical Design *(Required)*

| Component | Responsibility |
|-----------|----------------|
| PostgreSQL | Stores the §7.2 fields as columns of `problems` (DEC-09 6.1 A). |
| Repository (F03-01) | `SELECT id, title, difficulty, statement, package, symbol, starter_template FROM problems WHERE id = $id AND status = 'published'`: one query, so draft and missing give the same result (FR-02). Uses the INF-05 layer and the request deadline. |
| Go API (F03-01) | Validates the UUID, sets the deadline, builds the response from a dedicated type with only the FR-05 fields (never a serialised row, so a future column cannot leak), sets caching headers. |
| Web UI (F03-02) | Renders the page (FR-12 to FR-15) and passes the template to the F04-01 editor through its `LoadProblem` interface (`web/src/problem/problemData.ts`). |

**Design choices:**

- Examples are part of the statement, as in TST-01: no extra table or schema. Sample tests stay Go files for F05.
- The server does not check the template: SPEC-F04 FR-12 already does, and the max source size (SPEC-F04 OQ-09) is still open.
- A new Markdown library for the UI is raised for approval first (CONTRIBUTING §6).

**Architecture decisions:** DEC-09 (approved). No new decision.

---

## 7. Contracts *(Conditional)*

### 7.1 API Endpoints

| Method | Path | Purpose | Auth required |
|--------|------|---------|---------------|
| GET | `/api/v1/problems/{problemId}` | Details of one published problem | No |

**Response `200`** (TST-01 `binary-search`, unchanged):

````json
{
  "id": "d916c178-d2d9-4f44-96c3-44b5d33a9cfb",
  "title": "Binary Search",
  "difficulty": 800,
  "statement": "# Binary Search\n\nFind the index of `target` in a sorted slice of integers.\n\nImplement in package `binarysearch`:\n\n```go\nfunc BinarySearch(nums []int, target int) int\n```\n\n## Rules\n\n- `nums` is sorted in increasing order and has no duplicates.\n- Return the index of `target`, or `-1` if it is not in `nums`\n- `nums` may be empty\n\n## Constraints\n\n- `0 <= len(nums) <= 100000`\n- `-1000000000 <= nums[i], target <= 1000000000`\n\n## Example\n\n`nums = [-1, 0, 3, 5, 9, 12]`, `target = 9` returns `4`.\n",
  "package": "binarysearch",
  "symbol": "func BinarySearch(nums []int, target int) int",
  "starter_template": "package binarysearch\n\nfunc BinarySearch(nums []int, target int) int {\n\treturn -1\n}\n"
}
````

| Field | Type | Meaning |
|-------|------|---------|
| `id` | string (UUID) | Problem ID |
| `title` | string | Title, at most 120 characters |
| `difficulty` | integer | Difficulty value |
| `statement` | string | Markdown: contract, constraints, examples |
| `package` | string | Fixed Go package |
| `symbol` | string | Required declaration, one line |
| `starter_template` | string or `null` | Stored template, unchanged |

**Errors** (envelope of F01 §7.1 / CON-03a `ErrorResponse`):

| Status | `code` | When |
|--------|--------|------|
| `304` | — | `If-None-Match` matches the `ETag` |
| `400` | `validation_error` | `problemId` is not a UUID |
| `404` | `not_found` | Missing or draft problem |
| `500` | `internal_error` | Unexpected error |
| `503` | `service_unavailable` | Storage unavailable or deadline exceeded |

**CON-03 extension (Pair B):** add the path (public, `security: []`) with the responses and headers above; a `ProblemDetails` schema with `additionalProperties: false` and nullable `starter_template`; the codes `validation_error`, `not_found` and `internal_error` in `ErrorCode`; examples from TST-01 public data only.

### 7.2 Data Models

New columns of `problems` (CON-05 §5.8), for the CON-05 extension agreed by Pair C. Final names and types belong to CON-05.

| # | Field | Proposed rule |
|---|-------|---------------|
| DM-01 | `statement` | Markdown, UTF-8, no NUL, at most 64 KiB |
| DM-02 | `package` | Matches `^[a-z][a-z0-9]{0,31}$`, not `main` and not a Go keyword |
| DM-03 | `symbol` | One line, no NUL, at most 300 characters |
| DM-04 | `starter_template` | Nullable; CON-04 T-05 to T-09 enforced by the writer (F09) |
| DM-05 | Publish rule | A problem can be published only with DM-01 to DM-03 set (extends CON-04 P-08). Drafts may leave them empty. |

No new index: F03 reads one row by primary key.

### 7.3 Messaging Contracts

Not applicable.

### 7.4 State Transitions

Not applicable: F03 only reads the status set by F09.

---

## 8. Edge Cases and Failure Handling *(Conditional)*

Covered by the requirements: invalid ID (FR-03), draft or missing (FR-02), unpublished while open (FR-11, AC-07), no or unusable template (FR-08, SPEC-F04 FR-12), storage failure or timeout (FR-10, FR-15), unsafe statement content (FR-13), invalid token on the public route (ignored, FR-04). Retries: manual only (FR-15). Duplicate processing: not applicable (read-only).

---

## 9. Security Considerations *(Required)*

- [x] **Authentication:** Not required (FR-04, OQ-03). Editor and submit stay for signed-in users.
- [x] **Authorisation:** Same data for every caller; drafts indistinguishable from missing problems (FR-02).
- [x] **Input validation:** Only `problemId`, validated as a UUID and passed as a bound parameter (FR-03).
- [x] **Sensitive data:** Hidden content is never read or returned (FR-09; CON-04 V-02, V-04). The response is a dedicated type. Logs use the problem ID only. All text is untrusted in the UI (FR-13).
- [x] **Execution isolation:** Not applicable: no code is run.

---

## 10. Verification Plan *(Required)*

| AC / NFR | Type | Test | Automated? |
|----------|------|------|------------|
| AC-01, AC-02, AC-05, AC-07, AC-09 | Integration (F03-01) | TST-01 and draft fixtures in PostgreSQL; compare fields, bodies, headers; TTL configurable in tests | Yes |
| AC-03, AC-08 | Unit (F03-01) | Repository fake that fails if called; repository error and delay above the deadline | Yes |
| AC-04 | Integration (F03-01) | Search responses for hidden names and values parsed from `hidden_test.go` (TST-01 parser), sample and reference code | Yes |
| AC-06, AC-10, AC-11, AC-12 | UI test (F03-02) | Mocked API; inspect editor content, DOM, request count; fake timers for the timeout | Yes |
| NFR-01 | Performance (F03-01) | Go load test, 1,000 fixtures; on demand, not every CI build | Yes |

---

## 11. Dependencies and Open Questions *(Required)*

**Related:** F01 (public routes, sign-in state), F02 (catalogue links here; same `id`/`title`/`difficulty`), F04 (editor; this spec proposes answers to SPEC-F04 OQ-06 and OQ-13), F05 (sample tests), F06 (same `404` rule), F09 (writes §7.2 fields, enforces DM-05). Contracts: CON-04 (Draft), CON-05 §5.8, CON-03a. Fixtures: TST-01 (PR #79).

| # | Question | Owner | Blocks | Proposed default | Status |
|---|----------|-------|--------|------------------|--------|
| OQ-01 | Statement format and rendering (C04-OQ-03) | Pair C, Pair D | Spec approval | Markdown without raw HTML or images; contract and constraints inside (the CON-04 default) | Decided |
| OQ-02 | Are examples the sample tests (C04-OQ-04)? | Pair C, F05 owner | Spec approval | No: examples are in the statement, as in TST-01; sample tests are Go code (DEC-09 6.2 B). This differs from the CON-04 default ("one set"). | Decided |
| OQ-03 | Are problem details public (acceptance scenarios MQ-01)? | Pair D (MQ-01) | — | Yes, like the catalogue (SPEC-F02 FR-07, FR-16) | Decided |
| OQ-04 | Who writes the §7.2 migration (S4-07)? | Pair C, Pair B | F03-01 | Pair B, within F03-01, after §7.2 is added to CON-05 | Decided |

**Blockers:** F03-01 needs §7.2 in CON-05 and the merged `problems` table (PR #73, #100, #74).

---

## 12. Review and Approval *(Required)*

| Role | Name or pair | Date | Outcome |
|------|--------------|------|---------|
| Author | Pair D | 2026-12-15 | Draft |
| Reviewer | — | — | Pending |

| Pair | Agrees to | Recorded on | Date |
|------|-----------|-------------|------|
| Pair B | §7.1 (F03-01, CON-03) | PR #101 comment | 2026-12-18 |
| Pair C | §7.2 (CON-05) | PR #101 approval | 2026-12-18 |

Approval is not claimed. The status is **In Review**.

**Approval checklist:**

- [ ] Acceptance criteria are unambiguous and numbered.
- [ ] Every required contract is defined and agreed.
- [ ] Every acceptance criterion has a verification entry.
- [ ] Security considerations are documented.
- [ ] No critical open questions remain.
- [ ] Reviewer is from a different pair.
