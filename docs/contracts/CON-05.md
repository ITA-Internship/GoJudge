# CON-05: Data Model (Preliminary)

**Status:** Preliminary  
**Owner:** Pair D  
**Dependent Pairs:** Pair A, Pair B, Pair C

> **Disclaimer:** This document is a **Preliminary** draft and is **NOT** the final approved data contract. Formal approval is blocked until `CON-04` is finalized and dependent pairs agree on the schema.
>
> **Sprint 3 slice (S3-05, issue #59):** Section 5 defines the part of the schema that Sprint 3 work needs (`F01-01`, `INF-05`, later `F02-01`). Only section 5 is put forward for agreement. Agreeing section 5 does **not** approve the rest of this contract, which stays Preliminary.

---

## 1. Scope and Exclusions

**In scope (Preliminary Draft):**
- `users`
- `roles`
- `submissions`
- `results`

**Sprint 3 slice (section 5):**
- Step 1: `users`, `roles` — needed by `F01-01` (Pair B) and `INF-05` (Pair D).
- Step 2: `problems` (catalogue fields only) — needed by `F02-01` (Pair C); waits for the updated `CON-04` (S3-01) and `SPEC-F02` (S3-07).

**Explicitly excluded:**
- `test-asset` entities and every `problem` field not listed in section 5.8 — **waiting for CON-04 final**.
- `submissions` and `results` are **not** part of the Sprint 3 slice: sections 3.3 and 3.4 stay Preliminary and no Sprint 3 migration creates them.
- Database migrations and `INF-05` implementation (this contract defines the schema; `INF-05` implements it).

**Blocking Final Approval:**
- Finalization of `CON-04` (required to define `problem` / `test-asset` entities and resolve foreign keys/types referencing `problems`).
- Resolution of open questions from `SPEC-F01` (`OQ-1`, `OQ-2`, `OQ-9`) affecting `users` and `roles`.
- Agreement from dependent pairs (`Pair A`, `Pair B`, `Pair C`).

---

## 2. Database Conventions (PostgreSQL)

- **Naming:** `snake_case`; plural table names (`users`, `roles`, `submissions`, `results`); foreign keys formatted as `<singular_table>_id`.
- **Primary Keys:** `UUID` (`NOT NULL`). Generation strategy (DB-side `gen_random_uuid()` v4 vs. Go-side `UUIDv7`) is deferred to `C05-OQ-04` (`INF-05`).
- **Timestamps:** `TIMESTAMPTZ` stored in UTC. Standard audit columns: `created_at TIMESTAMPTZ NOT NULL DEFAULT now()` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
  - **`updated_at` policy:** Updated explicitly by the application on `UPDATE` queries (no DB triggers).
  - **Exception (`results`):** `results` is immutable (*first terminal write wins*) and has `created_at` only (no `updated_at`).
- **Enums:** `TEXT NOT NULL` with explicit `CHECK (...)` constraints instead of native PostgreSQL `ENUM` types.
  - **Exception (`submissions.verdict`):** nullable `TEXT`, because `CON-01` requires the verdict to be `null` while the state is `QUEUED` or `RUNNING`. Allowed values are checked together with `state` by `submissions_state_verdict_chk` (section 3.3).
- **Unresolved Constraints:** Any field type, length, or `ON DELETE` policy dependent on unfinalized specs is explicitly recorded in Section 4 (`Open Questions`).
- **Open Question IDs:** two-digit format. `C05-OQ-01`..`C05-OQ-19` are reserved for `users`/`roles`/shared conventions; `C05-OQ-20`+ are reserved for `submissions`/`results`.

---

## 3. Entities

### 3.1 `users` *(Owner: Yevhen)*

Local user record provisioned on the first authenticated request (`SPEC-F01` FR-08, §7.2). Gives `submissions` (3.3) and dependent features (`F06`, `F08`, `F09`, `F10`) a stable internal UUID independent of the external identity provider.

| Field | Type | Nullable | Default | Constraints / Description |
|---|---|---|---|---|
| `id` | `UUID` | NO | — (see `C05-OQ-04`) | Primary key. Referenced by `submissions.user_id`. |
| `auth_subject` | `TEXT` | NO | — | `UNIQUE`. Identity provider subject (`sub` claim, `SPEC-F01` FR-08). `CHECK (char_length(auth_subject) BETWEEN 1 AND 255)`. Immutable once created; never exposed in API responses (`SPEC-F01` §7.1). |
| `email` | `TEXT` | **YES** | `NULL` | Email from IdP claim (`SPEC-F01` §7.2). Empty or `> 320` chars treated as `NULL` on insert and left unchanged on refresh. `CHECK (email IS NULL OR char_length(email) BETWEEN 1 AND 320)`. Uniqueness constraint: `C05-OQ-03`. |
| `display_name` | `TEXT` | **YES** | `NULL` | Trimmed display name from IdP claim (`SPEC-F01` §7.2; empty after trim treated as `NULL`, truncated to 100 chars). `CHECK (display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100)`. |
| `role` | `TEXT` | NO | `'learner'` | PostgreSQL is the authoritative source of application roles and permissions (mentor-approved SPEC-F01 OQ-1 / C05-OQ-01). The physical representation—inline here or normalized through `role_id` → `roles.id`—remains open in `C05-OQ-01` and `C05-OQ-03`. JWT role claims alone do not grant privileges. |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | Time the local user record was provisioned. |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2), e.g. when refreshing `email`/`display_name` or designating an administrator (`SPEC-F01` FR-15). |

**Provisioning rule (`SPEC-F01` §6, AC-04, AC-05):**
- Concurrent first requests for the same `auth_subject` must be idempotent: insert via `INSERT INTO users (...) VALUES (...) ON CONFLICT (auth_subject) DO NOTHING`, followed by `SELECT` by `auth_subject` to return the single existing `users.id`.
- Account deletion is out of scope in `SPEC-F01` §3 (affects `ON DELETE` policy in `C05-OQ-22`).

### 3.2 `roles` *(Owner: Yevhen)*

Provisional reference table for system roles (`SPEC-F01` FR-06: `learner` and `administrator`).

> **Modeling status (`C05-OQ-01`, `C05-OQ-03`):** PostgreSQL is the approved source of application roles and permissions; JWT role claims alone are not authoritative. The physical representation—inline `users.role` or a foreign key `users.role_id → roles.id`—and related table details remain open for CON-05 agreement under `SPEC-F01` OQ-9.

| Field | Type | Nullable | Default | Constraints / Description |
|---|---|---|---|---|
| `id` | `UUID` | NO | — (see `C05-OQ-04`) | Primary key. |
| `name` | `TEXT` | NO | — | `UNIQUE`. Allowed role names per `SPEC-F01` FR-06: `CHECK (name IN ('learner', 'administrator'))`. |
| `description` | `TEXT` | **YES** | `NULL` | Optional human-readable role description. |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | Time the role record was created. |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2). |

### 3.3 `submissions` *(Owner: Yulia)*

One row per submission. Holds the lifecycle **state** (CON-01 §1) and the final **verdict** (CON-01 §2). The pair (`state`, `verdict`) is checked by one DB constraint, so the CON-01 state–verdict invariants cannot be broken by any writer.

| Field | Type | Nullable | Default | Constraints / Description |
|---|---|---|---|---|
| `id` | `UUID` | NO | — (see `C05-OQ-04`) | Primary key. Also the idempotency key for messaging (`CON-02` §4: `idempotency_key = submission_id`), so no separate key column. |
| `user_id` | `UUID` | NO | — | FK → `users.id`. Owner of the submission (`SPEC-F01`: "Submission records reference `users.id` as owner"). `ON DELETE` policy: `C05-OQ-22`. |
| `problem_id` | `UUID` | NO | — | FK → `problems.id` (placeholder). Type and FK: `C05-OQ-21` (blocked by `CON-04`). |
| `source_code` | `TEXT` | NO | — | Submitted Go code. Loaded by the Orchestrator from PostgreSQL, never sent through the broker (`CON-02` §3). Maximum size: `C05-OQ-23`. |
| `state` | `TEXT` | NO | `'QUEUED'` | Names match `CON-01` §1. See `submissions_state_verdict_chk` below. |
| `verdict` | `TEXT` | **YES** | `NULL` | Names match `CON-01` §2. `NULL` until a terminal state with a verdict is written. See `submissions_state_verdict_chk` below. **Exception to section 2** (enums are `NOT NULL`): `CON-01` requires the verdict to be `null` while `QUEUED`/`RUNNING`. |
| `attempt` | `INTEGER` | NO | `0` | Number of times an evaluation was started: incremented on each `QUEUED` → `RUNNING`, and when a `RUNNING` submission is taken again after a redelivered message (crash recovery, `C05-OQ-27`). `CHECK (attempt >= 0)`. Upper bound: `C05-OQ-24`. Fencing value for terminal writes (see *Attempt fencing* below). |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | Time the submission was received. Maps to `submitted_at` in the `CON-02` message. |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2). |

**Constraint `submissions_state_verdict_chk`** (CON-01 §1 "State-Verdict Invariants"):

```sql
CONSTRAINT submissions_state_verdict_chk CHECK (
     (state IN ('QUEUED', 'RUNNING', 'CANCELLED') AND verdict IS NULL)
  OR (state = 'COMPLETED' AND verdict IS NOT NULL AND verdict IN (
        'ACCEPTED', 'WRONG_ANSWER', 'COMPILATION_ERROR', 'RUNTIME_ERROR',
        'TIME_LIMIT_EXCEEDED', 'MEMORY_LIMIT_EXCEEDED', 'OUTPUT_LIMIT_EXCEEDED'))
  OR (state = 'FAILED' AND verdict IS NOT NULL AND verdict = 'INTERNAL_ERROR')
)
```

**Why `verdict IS NOT NULL` is needed.** SQL uses three-valued logic: `NULL IN (...)` and `NULL = '...'` are `NULL`, not `FALSE`. PostgreSQL accepts a row when a `CHECK` is `TRUE` **or `NULL`**, so without the explicit test `COMPLETED` / `FAILED` with a `NULL` verdict would pass. With it, every invalid pair evaluates to `FALSE`.

| `state` | `verdict` |
|---|---|
| `QUEUED`, `RUNNING` | `NULL` |
| `COMPLETED` | one of the 7 test verdicts |
| `FAILED` | `INTERNAL_ERROR` |
| `CANCELLED` | `NULL` (`CON-01` defines no verdict for `CANCELLED`) |

The same constraint also limits `state` and `verdict` to the `CON-01` names, so no separate `CHECK` per column is needed.

**Index `submissions_one_active_per_user`** (proposed default for `C05-OQ-20`):

```sql
CREATE UNIQUE INDEX submissions_one_active_per_user
  ON submissions (user_id)
  WHERE state IN ('QUEUED', 'RUNNING');
```

A user can have at most one active (`QUEUED` or `RUNNING`) submission across all problems. A second `INSERT` fails with `unique_violation` (SQLSTATE `23505`), which the API maps to `409 Conflict` (`CON-01` default). The retry flow `RUNNING → QUEUED` keeps the row active, so it does not conflict with itself.

**Rules for state changes (CON-01 §1):**
- Allowed transitions: `QUEUED → RUNNING`, `RUNNING → COMPLETED | FAILED`, `QUEUED | RUNNING → CANCELLED`, `RUNNING → QUEUED` (infrastructure retry). Taking a `RUNNING` submission again after an Orchestrator crash is not defined in `CON-01`: `C05-OQ-27`. The DB checks valid (`state`, `verdict`) pairs but not transitions; the application enforces transitions with a conditional update.
- **Taking a submission (claim).** The Orchestrator takes a submission with one atomic statement that also counts the attempt (`CON-02` §4):
  ```sql
  UPDATE submissions
  SET state = 'RUNNING', attempt = attempt + 1, updated_at = now()
  WHERE id = $id AND state IN ('QUEUED', 'RUNNING')
  RETURNING attempt;
  ```
  The returned `attempt` is this run's **fencing value**. 0 rows = the submission is already terminal: skip and acknowledge.
- **Attempt fencing.** Every later write of this run (terminal state, `RUNNING → QUEUED`) must match both `state = 'RUNNING'` and the fencing value. A new claim increments `attempt`, so a result from an older, stale attempt affects 0 rows and is ignored:
  ```sql
  UPDATE submissions
  SET state = 'COMPLETED', verdict = $verdict, updated_at = now()
  WHERE id = $id AND state = 'RUNNING' AND attempt = $attempt;
  ```
  `FAILED` / `INTERNAL_ERROR` uses the same condition.
- *First terminal write wins* follows from the same condition: once the state is terminal, `state = 'RUNNING'` is false and every later write affects 0 rows.
- `CANCELLED` is a user action, not part of a run, so it is not fenced: `WHERE id = $id AND state IN ('QUEUED', 'RUNNING')`. A run that finishes after the cancellation affects 0 rows.
- If a `results` row is written (3.4), it is inserted in the same transaction as the terminal update, only when that update affected 1 row, with `results.attempt` = the fencing value.

### 3.4 `results` *(Owner: Yulia)*

Immutable evaluation report of a finished submission: inserted once, never updated or deleted by the application (`created_at` only, no `updated_at`). The verdict is **not** duplicated here; it lives in `submissions.verdict` (3.3).

| Field | Type | Nullable | Default | Constraints / Description |
|---|---|---|---|---|
| `id` | `UUID` | NO | — (see `C05-OQ-04`) | Primary key. |
| `submission_id` | `UUID` | NO | — | FK → `submissions.id`. `UNIQUE`: at most one report per submission. `ON DELETE` follows `C05-OQ-22`. |
| `attempt` | `INTEGER` | NO | — | Attempt that produced this report (copy of `submissions.attempt` at write time). `CHECK (attempt >= 1)`. |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | Time the report was written. |
| *(details)* | — | — | — | Per-test results, output, duration and memory usage: **not defined in this draft**, see `C05-OQ-26`. |

A row exists only for `COMPLETED` and `FAILED` submissions. Whether it is required for every such submission is part of `C05-OQ-26`. A `CHECK` cannot read another table, so this link is enforced by the application, not by the DB.

---

## 4. Open Questions

| ID | Question | Affected Entity / Field | Source / Owner | Blocks Final Approval? |
|---|---|---|---|---|
| C05-OQ-01 | Role authority is resolved: PostgreSQL is authoritative and JWT role claims alone do not grant privileges. Remaining schema question: inline `users.role` or normalized `users.role_id → roles.id` representation. | `users`, `roles` | Mentor decision 2026-11-27; schema agreement / SPEC-F01 OQ-9 | Yes — **proposed resolution in 5.4 (D-1)**, closes when 5.9 is agreed |
| C05-OQ-02 | Auth0 is approved under DEC-03 / ADR-004. Confirm the selected Auth0 subject format/length (`<= 255`) and profile claim mapping; this question does not reopen IdP selection (`SPEC-F01` OQ-5). | `users.auth_subject`, `users.email`, `users.display_name` | `SPEC-F01` / Yevhen | Yes — **proposed resolution in 5.4 (D-4)**; claim names stay with `SPEC-F01` OQ-5 |
| C05-OQ-03 | Final agreement on the `users` and `roles` table model (`SPEC-F01` OQ-9), including inline `users.role` vs. `roles` lookup FK and whether `users.email` remains non-unique (`SPEC-F01` §7.2) or needs a partial unique index (`WHERE email IS NOT NULL`). | `users`, `roles` | `SPEC-F01` / Yevhen | Yes — **proposed resolution in 5.4 (D-1, D-3)**, closes when 5.9 is agreed |
| C05-OQ-04 | UUID generation strategy: DB-side (`gen_random_uuid()`, v4) vs. Go-side (`UUIDv7`) | All entities (`id`) | `INF-05` / Yevhen | No — **proposed resolution in 5.4 (D-2)**; needed by the first `INF-05` migration |
| C05-OQ-20 | Duplicate submission while a previous one is `QUEUED`/`RUNNING` (`F-5`). **Proposed default:** one active submission per user across all problems, enforced by the partial unique index `submissions_one_active_per_user`; the API returns `409 Conflict` / `submission_in_progress` (`CON-01` default). `SPEC-F06` (FR-10, OQ-01) currently describes the case per user **and problem**: the scope must be aligned with Pair A, then confirmed by the mentor. | `submissions` | `CON-01`, `SPEC-F06` / Yulia | Yes |
| C05-OQ-21 | Exact type and FK constraint for `problem_id` referencing `problems.id` | `submissions.problem_id` | `CON-04` / Yulia | Yes |
| C05-OQ-22 | `ON DELETE` policy for `submissions.user_id` (and so for `results`): `RESTRICT` (keep history, block user deletion) or `CASCADE`. Depends on whether users can be deleted (`SPEC-F01`). | `submissions.user_id`, `results.submission_id` | `SPEC-F01` / Yulia | Yes |
| C05-OQ-23 | Maximum size of `source_code`, and whether the DB also enforces it with `CHECK (octet_length(source_code) <= N)` or only the API does (`SPEC-F06` FR-04, OQ-04: `413 Content Too Large`). | `submissions.source_code` | `SPEC-F06` / Yulia | No |
| C05-OQ-24 | Maximum number of attempts. **Proposed resolution:** 3 attempts in total, counted in `submissions.attempt`; above 3 the submission becomes `FAILED` / `INTERNAL_ERROR` (`CON-02` §4, §6 in PR #38, aligned with `CON-01`). Closes when `CON-02` is merged. | `submissions.attempt` | `CON-01`, `CON-02` / Yulia | No |
| C05-OQ-25 | ~~Should a terminal write be accepted only from the current attempt?~~ **Resolved (20.11, mentor review on #40):** yes. All writes of a run are fenced by `attempt` (section 3.3, *Attempt fencing*). | `submissions.attempt`, `results.attempt` | `CON-01` / Yulia | — |
| C05-OQ-26 | Which evaluation details `results` stores (per-test results, output, duration, memory), in what form (columns, JSONB or a child table), and whether a row is required for every `COMPLETED`/`FAILED` submission. Depends on test visibility rules. | `results` | `CON-04`, `SPEC-F08` / Yulia | No |
| C05-OQ-27 | Crash recovery: `CON-01` defines retry only as `RUNNING → QUEUED` "triggered by the orchestrator". After an Orchestrator crash nobody makes this transition, and the redelivered message finds the submission still `RUNNING` (`CON-02` §4). Is taking a `RUNNING` submission again an allowed transition (with `attempt + 1`), and does it count toward the attempt bound (`C05-OQ-24`)? Needs a `CON-01` update. | `submissions.state`, `submissions.attempt` | `CON-01`, `CON-02` / Yulia | No |

---

## 5. Sprint 3 Schema Slice

**Status:** Step 1 (`users`, `roles`) — **Proposed for agreement**. Step 2 (`problems`) — **Not yet proposed** (blocked, see 5.8).  
**Owner:** Pair D  
**Issue:** S3-05 / [#59](https://github.com/ITA-Internship/GoJudge/issues/59)  
**Consumers:** `F01-01` (Pair B, S3-04), `INF-05` (Pair D, S3-06), `F02-01` (Pair C, S3-08)

### 5.1 Scope of the slice

The slice contains only what Sprint 3 work needs. Anything not listed here keeps the status it has in sections 3 and 4.

| Entity | In the slice? | Needed by | Section |
|---|---|---|---|
| `users` | Yes (step 1) | `F01-01` provisioning and `GET /api/v1/me`; `INF-05` migration | 5.2 |
| `roles` | Yes (step 1) | `F01-01` role resolution; `INF-05` migration | 5.3 |
| `problems` | Yes, catalogue fields only (step 2) | `F02-01` published-problem persistence | 5.8 |
| `submissions`, `results` | **No** | — (`F06`/`F07`/`F08` are not in Sprint 3) | 3.3, 3.4 stay Preliminary |
| test assets | **No** | — | Waits for CON-04 final |

### 5.2 `users`

Unchanged from 3.1 except where a decision in 5.4 makes it concrete. Matches `SPEC-F01` §7.2.

| Field | Type | Nullable | Default | Constraints |
|---|---|---|---|---|
| `id` | `UUID` | NO | `gen_random_uuid()` (D-2) | `PRIMARY KEY`. Stable internal user ID returned by `GET /api/v1/me`. |
| `auth_subject` | `TEXT` | NO | — | `UNIQUE` (constraint `users_auth_subject_key`). `CHECK (char_length(auth_subject) BETWEEN 1 AND 255)` (D-4). Never changes, never returned by the API. |
| `email` | `TEXT` | YES | `NULL` | `CHECK (email IS NULL OR char_length(email) BETWEEN 1 AND 320)`. **Not unique** (D-3). |
| `display_name` | `TEXT` | YES | `NULL` | `CHECK (display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100)`. |
| `role` | `TEXT` | NO | `'learner'` | `REFERENCES roles (name)` (D-1). Authoritative application role (`SPEC-F01` FR-14). |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | — |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2). |

Trimming, truncation and "empty or too long → `NULL` / unchanged" rules for `email` and `display_name` are applied by the API before writing (`SPEC-F01` §7.2, §8). The `CHECK` constraints are the last line of defence: a value that breaks them is a bug, not a user error.

### 5.3 `roles`

Lookup table with the two roles of `SPEC-F01` FR-06. Its rows are inserted by the migration that creates it; the application only reads them.

| Field | Type | Nullable | Default | Constraints |
|---|---|---|---|---|
| `name` | `TEXT` | NO | — | `PRIMARY KEY`. `CHECK (name IN ('learner', 'administrator'))`. |
| `description` | `TEXT` | YES | `NULL` | Human-readable description. |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | — |

**Seed rows (part of the same migration):** `('learner', 'Default role for every new user')`, `('administrator', 'Problem and test administration')`.

**Exceptions to section 2, and why:**
- **Text primary key instead of `UUID`.** The role name is the natural key. `users.role` stays a readable text value, exactly as in `SPEC-F01` §7.2 and in the `"role": "learner"` field of `GET /api/v1/me`, so reading a role needs no join.
- **No `updated_at`.** The application never updates `roles`; a new role means a new migration and a `SPEC-F01` change.

### 5.4 Decisions proposed for agreement (step 1)

| # | Decision | Closes | Reason | Alternative considered |
|---|---|---|---|---|
| D-1 | Roles are stored in a lookup table `roles (name TEXT PRIMARY KEY)`; `users.role TEXT NOT NULL DEFAULT 'learner' REFERENCES roles (name)`. | `C05-OQ-01` (representation), `C05-OQ-03` (table model), `SPEC-F01` OQ-9 | Keeps `roles` as an entity (backlog §4.1 CON-05, Sprint 3 architecture sketch), while `users.role` keeps the exact shape of `SPEC-F01` §7.2. The foreign key allows only existing roles, so the set of roles is defined in one place. `F01-01` reads the role with `SELECT role FROM users`, with or without the lookup table. | **A. Inline `CHECK (role IN (...))` on `users.role`, no `roles` table.** Simplest and equally safe; rejected only because the team modelled `roles` as an entity. **B. `users.role_id UUID → roles.id`.** Rejected: needs a join on every request and changes the `SPEC-F01` §7.2 field. |
| D-2 | All `UUID` primary keys are generated by PostgreSQL: `DEFAULT gen_random_uuid()` (UUID v4). | `C05-OQ-04` | Built into PostgreSQL 13+ (the local environment uses `postgres:17.11`, `infra/k8s/postgres/postgres.yaml`), no extension and no new Go dependency. Fits provisioning: `INSERT ... ON CONFLICT DO NOTHING` does not need the ID in advance. | **Go-side UUIDv7.** Time-ordered IDs give better index locality, which does not matter at MVP scale; it needs a new Go library (Sprint 3 rule 7: no new technology). Can be revisited by a later migration (`ALTER ... DROP DEFAULT`) without changing column types. |
| D-3 | `users.email` is **not unique**; no index on it. | `C05-OQ-03` (email part) | Identity is `auth_subject` (`SPEC-F01` FR-08). Duplicate registration is rejected by Auth0 (FR-02). No Sprint 3 query looks a user up by email. A unique index could make provisioning fail for a valid token if two Auth0 subjects report the same email. | Partial unique index `WHERE email IS NOT NULL`. |
| D-4 | `users.auth_subject` length is `1..255`. | `C05-OQ-02` (length part) | Matches `SPEC-F01` §7.2. Which profile claims the token carries stays with `SPEC-F01` OQ-5 (Pair C); both profile fields are nullable, so OQ-5 does not change the schema. | — |

`ON DELETE` (`C05-OQ-22`) is **not needed** in this slice: no Sprint 3 table references `users`, and account deletion is out of scope (`SPEC-F01` §3).

### 5.5 Reference DDL (step 1)

For review only. The `pressly/goose` migration itself is the `INF-05` deliverable (ADR-003) and must match this DDL.

```sql
CREATE TABLE roles (
    name        TEXT        PRIMARY KEY,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT roles_name_chk CHECK (name IN ('learner', 'administrator'))
);

INSERT INTO roles (name, description) VALUES
    ('learner',       'Default role for every new user'),
    ('administrator', 'Problem and test administration');

CREATE TABLE users (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_subject TEXT        NOT NULL,
    email        TEXT,
    display_name TEXT,
    role         TEXT        NOT NULL DEFAULT 'learner' REFERENCES roles (name),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_auth_subject_key   UNIQUE (auth_subject),
    CONSTRAINT users_auth_subject_len   CHECK (char_length(auth_subject) BETWEEN 1 AND 255),
    CONSTRAINT users_email_len          CHECK (email IS NULL OR char_length(email) BETWEEN 1 AND 320),
    CONSTRAINT users_display_name_len   CHECK (display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100)
);
```

### 5.6 Data-access operations for `F01-01` (step 1)

These are the operations `INF-05` provides for `F01-01`. Names of Go functions are chosen by `INF-05`; the behaviour is fixed here.

| # | Operation | Behaviour | Source |
|---|---|---|---|
| U-1 | Provision user | `INSERT INTO users (auth_subject, email, display_name) VALUES ($1, $2, $3) ON CONFLICT (auth_subject) DO NOTHING;` then always `SELECT id, email, display_name, role FROM users WHERE auth_subject = $1;`. Concurrent first requests return the same row; a conflict is never an error. The role is never taken from input: new rows get the default `learner`. | `SPEC-F01` FR-08, AC-04, AC-05, §6 |
| U-2 | Refresh profile | `UPDATE users SET email = $2, display_name = $3, updated_at = now() WHERE id = $1 AND (email IS DISTINCT FROM $2 OR display_name IS DISTINCT FROM $3);`. The API computes `$2`/`$3` with the §7.2 rules (an invalid claim keeps the stored value). Never changes `role` or `auth_subject`. | `SPEC-F01` §6, §8 |
| U-3 | Read own profile and role | `SELECT id, email, display_name, role FROM users WHERE id = $1;`. `auth_subject` is never selected for an API response. | `SPEC-F01` FR-13, FR-14, AC-13 |

Every database error is returned to the caller as an error (the API maps it to `503`, `SPEC-F01` AC-16). No operation returns a partial or default user on failure.

Administrator designation (`SPEC-F01` FR-15, AC-18) is possible with this schema (`UPDATE users SET role = 'administrator', updated_at = now() WHERE auth_subject = $1`), but the procedure belongs to `F01-02` and is not a Sprint 3 operation.

### 5.7 Not decided by this slice

- `submissions` / `results` and `C05-OQ-20`…`C05-OQ-27` — unchanged, stay open.
- `C05-OQ-22` (`ON DELETE`) — not needed until a table references `users`.
- Test assets and every `problems` field outside 5.8.

### 5.8 Step 2: `problems` (not yet proposed)

**Blocked by:** S3-01 (updated `CON-04` with DEC-09 choices and dependent-pair agreement) and S3-07 (`SPEC-F02` Approved). `INF-05` must not create `problems` before this section is agreed.

Candidate fields for `F02-01` only. Nothing here is a decision yet.

| Candidate field | Source | Current status |
|---|---|---|
| `id` `UUID` | `CON-04` §3.2 (Proposed) | Waiting for CON-04; closes `C05-OQ-21` |
| `title` | `CON-04` §3.2 (Stated); length `C04-OQ-01` | Max length open (proposed 120) |
| `difficulty` | `CON-04` §3.2 (Stated); values `C04-OQ-02` | Type and range open (proposed integer 800–3500) |
| `status` (`draft` / `published`) | `CON-04` P-05 (Stated) | Value names and default to be confirmed by `SPEC-F02` |
| `created_at`, `updated_at` | Section 2 conventions | Follows the conventions |

Statement, limits, starter template, tests and reference solution are **not** part of `F02-01` and stay outside the slice.

### 5.9 Agreement record

| Pair | Role for this slice | Step 1 (`users`, `roles`) | Step 2 (`problems`) |
|---|---|---|---|
| Pair D | Owner; implements `INF-05` | Proposed — | — |
| Pair B | Consumer (`F01-01`) | Pending | Not affected |
| Pair C | Consumer (`F02-01`), `SPEC-F01` OQ-5 owner | Pending | Pending |
| Pair A | Reviewer | Pending | Pending |

A step counts as agreed when every pair marked "Pending" in its column has recorded agreement (PR approval or comment with a link), after review by at least one pair other than Pair D. Agreement of section 5 does not change the Preliminary status of sections 1–4.

---

## 6. Change Log

| Date | Change | Author |
|---|---|---|
| 2026-12-02 | Added section 5 (Sprint 3 slice), step 1: `users` and `roles` decisions D-1…D-4, reference DDL, `F01-01` data-access operations, step 2 placeholder for `problems`, agreement record. Marked `C05-OQ-01`…`04` as having proposed resolutions. | Pair D (Yulia) |