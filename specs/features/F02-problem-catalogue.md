# Feature Spec: F02 – Problem Catalogue

---

## 1. Feature Metadata *(Required)*

| Field | Value |
|-------|-------|
| Feature ID | F02 |
| Title | Problem catalogue |
| Status | In Review |
| Responsible pair | Pair C |
| Reviewer pair | Pair A |
| GitHub Issue | [#61](https://github.com/ITA-Internship/GoJudge/issues/61) |
| Last updated | 2026-12-03 |

---

## 2. Overview and User Story *(Required)*

**Purpose:** Give learners one place that lists every published problem with its title, difficulty and solved state, so that they can choose what to solve next.

**User story:**

> As a learner,
> I want to see a list of published problems with their title, difficulty and solved state,
> so that I can choose a problem to solve.

**Expected value:** The catalogue is the entry point to the learner journey (catalogue → problem details F03 → editor F04 → submission F06). It is an MVP **Must** feature (MVP proposal §3, F02; product backlog §2).

---

## 3. Scope *(Required)*

The F02 backlog items split this feature as follows (product backlog §4.4):

| Item | Content | Covered by this spec |
|------|---------|----------------------|
| F02-01 | Problem persistence and published-status filter | Yes |
| F02-02 | Catalogue list endpoint (title, difficulty); solved state returned as `unknown` until F02-04 | Yes (behaviour only). F02-02 is not in Sprint 3 (`sprint-03.md`); its API questions (§11) block F02-02, not this spec or F02-01. |
| F02-03 | Catalogue UI (React list) | Yes (behaviour only) |
| F02-04 | Solved state populated from the learner's submissions | Boundary only: this spec fixes that solved state is `unknown` until F02-04. The calculation is not specified here. |

**In scope:**

- Listing published problems only.
- For each listed problem: ID, title, difficulty and solved state.
- Solved state reported as `unknown` for every problem until F02-04 is delivered.
- Behaviour for an empty catalogue and for storage failures.

**Out of scope:**

- Application code, database migrations, repository and endpoint implementation (S3-08 and later items).
- Learner solved-state calculation (F02-04).
- Problem details: statement, examples, starter template (F03, F04).
- Problem administration, draft and published management, admin views of drafts (F09).
- Filtering, topic tags and search (F11, excluded from the committed MVP; product backlog §1).
- Sorting and pagination rules not stated in the backlog or an agreed contract (recorded as open questions, §11).
- Changes to CON-04, CON-05 or any architectural decision.

---

## 4. Functional Requirements *(Required)*

| ID | Requirement | Source |
|----|-------------|--------|
| FR-01 | The system shall list only problems whose status is **published**. | MVP proposal F02; CON-04 P-05; backlog F02-01 |
| FR-02 | The system shall never include a draft (unpublished) problem in the catalogue, in any field, count or error message. | CON-04 P-05 |
| FR-03 | Each catalogue entry shall contain the problem ID, title, difficulty and solved state. | Backlog F02, F02-02; CON-04 §3.2 |
| FR-04 | The problem ID in an entry shall be the identifier used to open the problem details (F03) and to submit (F06, `problem_id`). | CON-04 §3.2 |
| FR-05 | Until F02-04 is delivered, the solved state of every entry shall be `unknown`. | Backlog F02-02 |
| FR-06 | A catalogue entry shall contain no statement, test, starter template or other problem content beyond FR-03. In particular, it shall contain no hidden content. | CON-04 V-02, V-04 |
| FR-07 | When no problem is published, the system shall return an empty list as a successful result, not an error. | S3-08 AC 3 |
| FR-08 | When the problem storage cannot be read, the system shall report an error and shall not return an empty or partial list as a success. | S3-08 AC 3 |
| FR-09 | The catalogue UI (F02-03) shall show each entry's title, difficulty and solved state, and shall link each entry to its problem details (F03). | Backlog F02-03 |
| FR-10 | The catalogue UI shall show an empty-catalogue message when the list is empty, and an error message when the list cannot be loaded. | FR-07, FR-08 |

---

## 5. Acceptance Criteria *(Required)*

### AC-01 – Only published problems are listed

- **Given** problem P1 is published and problem P2 is draft
- **When** the catalogue is requested
- **Then** the result contains P1 and does not contain P2

### AC-02 – Entry fields

- **Given** a published problem with a title and difficulty
- **When** the catalogue is requested
- **Then** its entry contains the problem ID, title, difficulty and solved state, and no other problem content

### AC-03 – Solved state is unknown before F02-04

- **Given** F02-04 is not delivered and the learner has submissions for a published problem
- **When** the catalogue is requested
- **Then** the solved state of every entry is `unknown`

### AC-04 – Unpublished problem disappears

- **Given** a problem that was published and is then unpublished
- **When** the catalogue is requested
- **Then** the problem is no longer listed

### AC-05 – Empty catalogue

- **Given** no problem is published
- **When** the catalogue is requested
- **Then** the result is a successful empty list, and the UI shows the empty-catalogue message

### AC-06 – Storage failure

- **Given** the problem storage is unavailable
- **When** the catalogue is requested
- **Then** an error is reported, no list is returned as a success, and the UI shows an error message

### AC-07 – No hidden content

- **Given** a published problem with sample and hidden tests
- **When** the catalogue is requested
- **Then** the response contains no test content, test names, statement or starter template

---

## 6. Technical Design *(Required)*

**Component responsibilities:**

| Component | Responsibility |
|-----------|----------------|
| PostgreSQL | Stores problems as rows (CON-04 P-11, DEC-09 6.1 A). Table and columns per CON-05 §5.8. |
| Problem repository (F02-01, Go) | Returns published problems only (FR-01, FR-02). Reports storage errors as errors (FR-08). Uses the data-access layer from INF-05. |
| Go API (F02-02) | Exposes the catalogue list. Sets solved state to `unknown` (FR-05). |
| Web UI (F02-03) | Renders the list, the empty state and the error state (FR-09, FR-10). |

**Dependencies:**

- CON-04 §3.2 and P-05: the logical problem fields and the published status (Draft; DEC-09 applied in PR #70).
- CON-05 §5.8: the `problems` table, catalogue fields only (blocked until this spec is Approved; PR #69).
- INF-05: migrations and data access (S3-06).
- CON-03: OpenAPI contract for the endpoint (not started).
- F01: caller identity and roles (needed by F02-04 and by the authentication question, §11).

**Architecture decisions:**

- DEC-09 (approved): problems are stored as PostgreSQL rows.
- No new architectural decision is introduced.

---

## 7. Contracts *(Conditional)*

### 7.1 API Endpoints

| Method | Path | Purpose | Auth required |
|--------|------|---------|---------------|
| GET | *To be defined in CON-03 (OQ-01)* | List published problems | *Open question (OQ-02)* |

**Request schema:** No parameters. Filtering is F11 and out of scope. Pagination and sorting are open questions (OQ-03, OQ-04).

**Response schema (logical; the exact JSON belongs to CON-03):**

- Success: a list of entries `{ id, title, difficulty, solved_state }`. The list may be empty (FR-07).
- `solved_state` is `unknown` until F02-04 (FR-05).
- Error: the error envelope `{"error": {"code", "message"}}` used by F01 §7.1, F06 and F08.

### 7.2 Data Models

Logical fields used by the catalogue (CON-04 §3.2). Types, constraints and column names belong to CON-05 §5.8.

| Field | Meaning | Source |
|-------|---------|--------|
| ID | Problem identifier (Proposed: UUID; OQ-07) | CON-04 §3.2 |
| Title | Non-empty text (maximum length: OQ-06, C04-OQ-01) | CON-04 §3.2 |
| Difficulty | Required (value set: OQ-05, C04-OQ-02) | CON-04 §3.2 |
| Status | `draft` or `published` | CON-04 P-05 |

Solved state is not stored in `problems`. It is derived per learner in F02-04.

### 7.3 Messaging Contracts

Not applicable: the catalogue publishes and consumes no messages.

### 7.4 State Transitions

Not changed by this feature. The catalogue reads the `draft` / `published` status, which is set by F09.

---

## 8. Edge Cases and Failure Handling *(Conditional)*

| Scenario | Expected behaviour |
|----------|--------------------|
| No published problems | Successful empty list; UI empty message (FR-07, FR-10) |
| Storage unavailable or query error | Error reported; no success-shaped fallback (FR-08) |
| Problem unpublished between two requests | Absent from the next response (AC-04) |
| Problem unpublished after its details link was rendered | Handled by F03 (problem details); not by F02 |
| Duplicate titles | Allowed; entries are told apart by ID |
| Catalogue query takes too long | No deadline for the catalogue query is defined in this spec (OQ-10). If the request fails or times out, the UI shows the error state (FR-10). A UI-side timeout is OQ-09. |

---

## 9. Security Considerations *(Required)*

- [ ] **Authentication:** Open question (OQ-02). F02-04 needs the caller's identity, so the catalogue likely requires an authenticated caller (F01).
- [ ] **Authorisation:** Every learner sees the same list of published problems. Drafts are never visible through the catalogue (FR-02). Admin views of drafts belong to F09.
- [ ] **Input validation:** The request has no parameters in this spec. If pagination or sorting parameters are added (OQ-03, OQ-04), they are validated by the API.
- [ ] **Sensitive data:** Entries contain no hidden content and no problem content beyond FR-03 (FR-06, CON-04 V-02). Titles are untrusted text and are rendered as plain text in the UI.
- [ ] **Execution isolation:** Not applicable: the catalogue runs no learner code.

---

## 10. Verification Plan *(Required)*

| AC | Verification type | Test or scenario | Automated? |
|----|-------------------|------------------|------------|
| AC-01 | Unit + integration (F02-01) | Repository returns published and excludes draft fixtures; DB integration test | Yes |
| AC-02 | Integration (F02-02) | Response entry has exactly the FR-03 fields | Yes |
| AC-03 | Integration (F02-02) | Every `solved_state` is `unknown` | Yes |
| AC-04 | Integration (F02-01) | Unpublish a fixture, query again | Yes |
| AC-05 | Unit (F02-01, F02-02) + UI test (F02-03) | Empty repository → empty list, empty message | Yes |
| AC-06 | Unit (F02-01, F02-02) + UI test (F02-03) | Repository error → error response, no list; UI error state | Yes |
| AC-07 | Integration (F02-02) | Response searched for test names and inputs of a fixture with hidden tests (CON-04 §5.2) | Yes |

---

## 11. Dependencies and Open Questions *(Required)*

**Related features:**

- F01 – Accounts and access: caller identity and the `401` error envelope (F01 FR-10, §7.1). Needed by F02-04 and by OQ-02.
- F03 – Problem details: the catalogue entry links to the details page by problem ID (FR-04, FR-09). The behaviour for a problem unpublished after the list was shown belongs to F03.
- F04 / F06 – Editor and submission: use the same problem ID (`problem_id`).
- F08 – Submission history: the empty-history page links to the catalogue (F08 FR-18).
- F09 – Problem administration: sets the `draft` / `published` status that the catalogue reads.
- F11 – Catalogue filters: excluded from the committed MVP; not covered here.

**Open questions:**

None of these questions blocks approval of this specification. Each one blocks the later item named in the "Blocks" column. OQ-05, OQ-06 and OQ-07 also block F02-01, because F02-01 uses the CON-05 §5.8 columns that they define.

| # | Question | Owner | Blocks | Proposed default | Status |
|---|----------|-------|--------|------------------|--------|
| OQ-01 | Endpoint path and exact JSON schema of the catalogue response. | Pair C, CON-03 owner | F02-02 | `GET /api/v1/problems`, consistent with `/api/v1/submissions` (SPEC-F06); entries as in §7.1 | Open |
| OQ-02 | Does the catalogue require an authenticated caller? | Pair C, Mentor | F02-02 | Yes, any authenticated role (F01 FR-10, `401`); F02-04 needs the caller's identity anyway | Open |
| OQ-03 | Order of entries in the list. | Pair C, Mentor | F02-02 | No default; the backlog states no order | Open |
| OQ-04 | Is the list paginated? | Pair C, Mentor | F02-02 | No pagination in the MVP; the full published list is returned | Open |
| OQ-05 | Allowed difficulty values (CON-04 C04-OQ-02). | Mentor | CON-05 §5.8 column type; F02-01 | Integer rating 800–3500 in steps of 100 (C04-OQ-02 proposed default) | Open |
| OQ-06 | Maximum title length (CON-04 C04-OQ-01). | Pair C, Pair D | CON-05 §5.8 column constraint; F02-01 | 120 characters (C04-OQ-01 proposed default) | Open |
| OQ-07 | Problem ID type (CON-04 §3.2; closes CON-05 C05-OQ-21). | Pair C, Pair D | CON-05 §5.8; F02-01 | UUID (CON-04 §3.2 proposed) | Open |
| OQ-08 | Solved-state values after F02-04, and the definition of "solved". | Mentor, F02-04 owner | F02-04 | `solved` when the learner has at least one `ACCEPTED` submission (CON-01), otherwise `unsolved` | Open |
| OQ-09 | Client-side timeout for loading the catalogue in the UI. | F02-03 owner | F02-03 | Not set here | Open |
| OQ-10 | Deadline for the catalogue query, for example a request-context timeout for the repository call, and its value. | Pair C | F02-02 | The repository call uses the caller's request context and stops when it is cancelled; the deadline value is set with F02-02 | Open |

**Blockers:**

- For this specification: none.
- For F02-01 (S3-08): approval of this specification; OQ-05, OQ-06 and OQ-07 resolved, either in the agreed CON-05 §5.8 or by a decision recorded before F02-01 starts; and the INF-05 data-access layer (S3-06).
- For F02-02 / F02-03: OQ-01 to OQ-04, OQ-09 and OQ-10, and CON-03. Not scheduled in Sprint 3.

---

## 12. Review and Approval *(Required)*

| Role | Name or pair | Date | Outcome |
|------|--------------|------|---------|
| Author | Pair C | 2026-12-03 | Submitted |
| Reviewer | *Pair A* | *YYYY-MM-DD* | *Approved / Changes requested* |

**Approval checklist:**

- [ ] Acceptance criteria are unambiguous and numbered.
- [ ] Every required contract is defined and agreed.
- [ ] Every acceptance criterion has a verification entry.
- [ ] Security considerations are documented.
- [ ] No critical open questions remain.
- [ ] Reviewer is from a different pair.
