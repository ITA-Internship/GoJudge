# CON-05: Data Model (Preliminary)

**Status:** Preliminary  
**Owner:** Pair D  
**Dependent Pairs:** Pair A, Pair B, Pair C

---

## 1. Scope and Exclusions

**In scope:**
- `users`
- `roles`
- `submissions`
- `results`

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
- **Primary Keys:** `UUID` (`NOT NULL`). Generation strategy (DB-side `gen_random_uuid()` v4 vs. Go-side `UUIDv7`) is `C05-OQ-04`; proposed resolution: DB-side (decision D-2, section 5.4).
  - **Exception (`roles`):** text natural key `name` instead of `UUID` (decision D-1, section 5.3).
- **Timestamps:** `TIMESTAMPTZ` stored in UTC. Standard audit columns: `created_at TIMESTAMPTZ NOT NULL DEFAULT now()` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
  - **`updated_at` policy:** Updated explicitly by the application on `UPDATE` queries (no DB triggers).
  - **Exception (`results`):** `results` is immutable (*first terminal write wins*) and has `created_at` only (no `updated_at`).
  - **Exception (`roles`):** never updated by the application, so `created_at` only (section 5.3).
- **Enums:** `TEXT NOT NULL` with explicit `CHECK (...)` constraints instead of native PostgreSQL `ENUM` types. Trade-offs (review of PR #73):

  | | `TEXT` + `CHECK` (chosen) | Native `ENUM` (`CREATE TYPE ... AS ENUM`) | `DOMAIN` over `TEXT` |
      |---|---|---|---|
  | Add a value | Replace the constraint in one migration; the value can be used at once. | `ALTER TYPE ... ADD VALUE`; the new value cannot be used in the same transaction, so goose needs two migrations (or a no-transaction migration) to add a value and use it. | Replace the domain constraint; same as `CHECK`. |
  | Remove or rename a value | Update the rows, then replace the constraint. | No `DROP VALUE`: create a new type, convert the column, drop the old type. | Same as `CHECK`. |
  | Go side (`pgx` + `sqlc`) | Plain `string`; typed Go constants are defined in code (or with an `sqlc` override). | `sqlc` generates a Go type with constants. **Pro.** | Plain `string`. |
  | Storage, readability | Text value per row; the allowed set is in the table definition. | 4 bytes per row; the set is a named type, reusable across tables. **Pro.** | Named and reusable. |
  | Fits this contract | One rule for all enum columns (`submissions.state`, `submissions.verdict`, `problems.status`). | Mixed rules if only some columns use it. | Extra objects for columns used in one table only. |

  Native `ENUM` is rejected because value sets in this MVP are still changing (open questions on verdicts and statuses), and every change would cost a multi-step migration. The `sqlc` benefit is kept by declaring Go constants for each set.
  - **Exception (`submissions.verdict`):** nullable `TEXT`, because `CON-01` requires the verdict to be `null` while the state is `QUEUED` or `RUNNING`. Allowed values are checked together with `state` by `submissions_state_verdict_chk` (section 3.3).
- **Unresolved Constraints:** Any field type, length, or `ON DELETE` policy dependent on unfinalized specs is explicitly recorded in Section 4 (`Open Questions`).
- **Open Question IDs:** two-digit format. `C05-OQ-01`..`C05-OQ-19` are reserved for `users`/`roles`/shared conventions; `C05-OQ-20`+ are reserved for `submissions`/`results`.

---

## 3. Entities

### 3.1 `users` *(Owner: Yevhen)*

Local user record provisioned on the first authenticated request (`SPEC-F01` FR-08, §7.2). Gives `submissions` (3.3) and dependent features (`F06`, `F08`, `F09`, `F10`) a stable internal UUID independent of the external identity provider.

> **Superseded by section 5.2.** The fields, types, constraints and data-access rules of `users` are defined **only** in the Sprint 3 slice: table in 5.2, reference DDL in 5.5, provisioning and profile operations in 5.6. This section keeps no separate table, so there is one definition per entity.

### 3.2 `roles` *(Owner: Yevhen)*

Reference table for the system roles of `SPEC-F01` FR-06 (`learner` and `administrator`).

> **Superseded by section 5.3.** The fields, key and seed rows of `roles` are defined **only** in 5.3 and in the reference DDL in 5.5 (`name TEXT PRIMARY KEY`, no `id`, no `updated_at`; decision D-1 in 5.4). The earlier preliminary table (UUID `id`, `name UNIQUE`, `updated_at`) is withdrawn and must not be used by `F01-01` or `INF-05`.

### 3.3 `submissions`

> **Superseded by section 6.** The schema, constraints, reference DDL, and state-transition/fencing queries for `submissions` are defined **only** in section 6. This section keeps no separate table or index definition.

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
| C05-OQ-20 | ~~Duplicate submission while a previous one is `QUEUED`/`RUNNING` (`F-5`)~~. **Resolved in 6.1/6.2**: one active (QUEUED or RUNNING) submission per (user_id, problem_id), enforced by the partial unique index submissions_one_active_per_user_problem; the API returns 409 Conflict / submission_in_progress. | `submissions` | `CON-01`, `SPEC-F06` / Yulia | — |
| C05-OQ-21 | ~~Exact type and FK constraint for `problem_id` referencing `problems.id`~~. **Resolved in 6.1/6.2**: `UUID NOT NULL REFERENCES problems (id) ON DELETE RESTRICT` (published status check on creation is API-only). | `submissions.problem_id` | `CON-04` / Yulia | — |
| C05-OQ-22 | ~~`ON DELETE` policy for `submissions.user_id` (and so for `results`)~~. **Resolved in 6.1/6.2**: `ON DELETE RESTRICT for both user_id and problem_id` (keeps history; unpublishing uses problems.status = 'draft', never DELETE). | `submissions.user_id`, `results.submission_id` | `SPEC-F01` / Yulia | — |
| C05-OQ-23 | ~~Maximum size of `source_code`, and whether the DB also enforces it~~. **Resolved in 6.1/6.2**: `65536` bytes (64 KiB) enforced in the API (`413 Content Too Large`) and in the DB via `CHECK (octet_length(source_code) BETWEEN 1 AND 65536)`; non-blank check is API-only.| `submissions.source_code` | `SPEC-F06` / Yulia | — |
| C05-OQ-24 | ~~Maximum number of attempts~~. **Resolved in 6.1/6.3**: 3 total attempts; DB enforces `CHECK (attempt >= 0)`, and the orchestrator transitions to` FAILED / INTERNAL_ERROR` once `attempt > 3`. | `submissions.attempt` | `CON-01`, `CON-02` / Yulia | — |
| C05-OQ-25 | ~~Should a terminal write be accepted only from the current attempt?~~ **Resolved (20.11, mentor review on #40):** yes. All writes of a run are fenced by `attempt` (section 3.3, *Attempt fencing*). | `submissions.attempt`, `results.attempt` | `CON-01` / Yulia | — |
| C05-OQ-26 | Which evaluation details `results` stores (per-test results, output, duration, memory), in what form (columns, JSONB or a child table), and whether a row is required for every `COMPLETED`/`FAILED` submission. Depends on test visibility rules. | `results` | `CON-04`, `SPEC-F08` / Yulia | No |
| C05-OQ-27 | ~~Crash recovery: re-claiming a RUNNING submission (CON-02 §4)~~. **Resolved in 6.3**: atomic claim allows `state IN ('QUEUED', 'RUNNING')` with `attempt = attempt + 1`, counted toward the attempt bound. | `submissions.state`, `submissions.attempt` | `CON-01`, `CON-02` / Yulia | — |

---

## 5. Sprint 3 Schema Slice

**Status:** Step 1 (`users`, `roles`) — **Proposed for agreement** (PR #69). Step 2 (`problems`) — **Proposed for agreement**, with two values waiting for other owners (see 5.8.3).  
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

The only definition of `users` (section 3.1 points here). Matches `SPEC-F01` §7.2.

| Field | Type | Nullable | Default | Constraints |
|---|---|---|---|---|
| `id` | `UUID` | NO | `gen_random_uuid()` (D-2) | `PRIMARY KEY`. Stable internal user ID returned by `GET /api/v1/me`. |
| `auth_subject` | `TEXT` | NO | — | `UNIQUE` (constraint `users_auth_subject_key`). `CHECK (char_length(auth_subject) BETWEEN 1 AND 255)` (D-4). Never changes, never returned by the API. |
| `email` | `TEXT` | YES | `NULL` | `CHECK (email IS NULL OR char_length(email) BETWEEN 1 AND 320)`. **Not unique** (D-3). |
| `display_name` | `TEXT` | YES | `NULL` | `CHECK (display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100)`. |
| `role` | `TEXT` | NO | `'learner'` | `REFERENCES roles (name)` (D-1). Authoritative application role (`SPEC-F01` FR-14). |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | — |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2). |

**Profile claim rules.** The API turns each token claim into either a usable value or "no usable value" before writing. "No usable value" is passed to the database as `NULL`.

| Claim | `email` | `display_name` |
|---|---|---|
| Missing | No usable value | No usable value |
| Empty (for `display_name`: empty after trimming leading and trailing whitespace) | No usable value | No usable value |
| Too long | Longer than 320 characters: no usable value | Trimmed, then truncated to 100 characters: **usable** |
| Otherwise | Usable as is | Usable after trimming |

| Case | Effect of "no usable value" |
|---|---|
| New user (U-1) | The column is stored as `NULL`. |
| Existing user (U-2) | The **stored value is kept** — for both `email` and `display_name`. A claim can replace a stored value, but never clears it back to `NULL`. |

`SPEC-F01` §7.2 states "stored value unchanged on refresh" for `email` only; for `display_name` it is silent. This contract applies the same rule to both fields, so a temporarily missing claim cannot erase a profile field (review comment on PR #69). It does not change `SPEC-F01`.

The `CHECK` constraints are the last line of defence: a value that breaks them is a bug in the API, not a user error.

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
| U-1 | Provision user | `$2`/`$3` follow the claim rules in 5.2 (`NULL` = no usable value). `INSERT INTO users (auth_subject, email, display_name) VALUES ($1, $2, $3) ON CONFLICT (auth_subject) DO NOTHING;` then always `SELECT id, email, display_name, role FROM users WHERE auth_subject = $1;`. Concurrent first requests return the same row; a conflict is never an error. The role is never taken from input: new rows get the default `learner`. | `SPEC-F01` FR-08, AC-04, AC-05, §6 |
| U-2 | Refresh profile | `UPDATE users SET email = COALESCE($2, email), display_name = COALESCE($3, display_name), updated_at = now() WHERE id = $1 AND (($2::text IS NOT NULL AND email IS DISTINCT FROM $2) OR ($3::text IS NOT NULL AND display_name IS DISTINCT FROM $3));`. `$2`/`$3` are the claim values after the rules in 5.2, `NULL` = no usable value. `COALESCE` keeps the stored value when the claim is not usable; the `WHERE` condition skips the write (and `updated_at`) when nothing changes. Never changes `role` or `auth_subject`. | `SPEC-F01` §6, §8; 5.2 |
| U-3 | Read own profile and role | `SELECT id, email, display_name, role FROM users WHERE id = $1;`. `auth_subject` is never selected for an API response. | `SPEC-F01` FR-13, FR-14, AC-13 |

Every database error is returned to the caller as an error (the API maps it to `503`, `SPEC-F01` AC-16). No operation returns a partial or default user on failure.

Administrator designation (`SPEC-F01` FR-15, AC-18) is possible with this schema (`UPDATE users SET role = 'administrator', updated_at = now() WHERE auth_subject = $1`), but the procedure belongs to `F01-02` and is not a Sprint 3 operation.

### 5.7 Not decided by this slice

- `C05-OQ-22` (`ON DELETE`) — not needed until a table references `users`.
- Test assets and every `problems` field outside 5.8.

### 5.8 Step 2: `problems`

Catalogue fields only: exactly what `F02-01` needs to store problems and return the published ones (`SPEC-F02` FR-01…FR-03, §7.2). Statement, examples, submission contract, limits, starter template, tests and reference solution (`CON-04` §3.2) are **not** part of the slice; they are added by later migrations when `F03`, `F04`, `F07` and `F09` need them.

**Sources:** `CON-04` §3.2, P-05, P-10 (DEC-09 applied, PR #70); `SPEC-F02` §7.2, §9, OQ-05…OQ-07 (In Review, PR #72).

#### 5.8.1 `problems`

| Field | Type | Nullable | Default | Constraints |
|---|---|---|---|---|
| `id` | `UUID` | NO | `gen_random_uuid()` (D-2, D-5) | `PRIMARY KEY`. Used by `F03` links and, later, by `submissions.problem_id`. |
| `title` | `TEXT` | NO | — | One constraint `problems_title_chk`: not blank and at most 120 characters (D-6, rule in 5.8.6). **Not unique** (`SPEC-F02` §9: duplicate titles are allowed). |
| `difficulty` | `INTEGER` | NO | — | `CHECK (difficulty BETWEEN 800 AND 3500)` (`problems_difficulty_range`, D-7). The step of 100 is checked by the API, not the database. The range is **pending** (5.8.3). |
| `status` | `TEXT` | NO | `'draft'` | `CHECK (status IN ('draft', 'published'))` (`problems_status_chk`, D-8). |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | — |
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Set by the application on every `UPDATE` (section 2), e.g. when `F09` publishes or unpublishes a problem. |

**Index:** `problems_catalogue_idx ON problems (difficulty, title, id) WHERE status = 'published'` (D-9; `SPEC-F02` IDX-01). No other index besides the primary key.

No seed rows: problems are created by `F09` (problem administration). Integration tests for `F02-01` insert their own fixtures.

#### 5.8.2 Decisions proposed for agreement (step 2)

| # | Decision | Closes | Reason | Alternative considered |
|---|---|---|---|---|
| D-5 | `problems.id` is `UUID`, generated by PostgreSQL (D-2). | `C05-OQ-21` (type part), `CON-04` §3.2 ID, `SPEC-F02` OQ-07 | Matches `submissions.problem_id UUID` (3.3) and the examples in `SPEC-F06` and `SPEC-F08`. The FK `submissions.problem_id → problems.id` and its `ON DELETE` rule (`C05-OQ-22`, `C04-OQ-08`) are added together with `submissions`, not in Sprint 3. | Human-readable slug as key: rejected, a title change would change the key. A slug can be added later as a separate unique column. |
| D-6 | `title`: not blank, at most 120 characters, not unique; both checks in one constraint `problems_title_chk`. | `C04-OQ-01`, `SPEC-F02` OQ-06 (owners: Pair C, Pair D) | 120 is the proposed default of both documents. "Not blank" enforces `CON-04` "Yes, non-empty"; which characters count as blank is defined once in 5.8.6 and is the same in the database and in the API. One constraint gives one error name; the API validates first and reports which rule failed (5.8.6). | Two constraints (`not_blank`, `len`): more precise database errors, but the API never relies on them. Check only in the API: rejected, other writers (`F09`, scripts) would bypass it. |
| D-7 | `difficulty` is `INTEGER`; the database checks only the range `800…3500` (`problems_difficulty_range`). The step of `100` is a business rule checked by the API (`F09`). | `C04-OQ-02`, `SPEC-F02` OQ-05 (owner: Mentor) | `CON-04` §3.2 proposes an integer rating, so that the catalogue can sort and filter by range (`F11`). The range protects data integrity (no negative or absurd values from any writer); the step is product policy and can change without a migration (review of PR #73). | Step check in the database (`difficulty % 100 = 0`): rejected, a second business rule in the database makes error handling harder for one constraint name. `TEXT` labels (`easy`/`medium`/`hard`): rejected by `CON-04` §3.2 (no numeric sort or range filter). |
| D-8 | `status` is `TEXT` with `CHECK (status IN ('draft', 'published'))`, default `'draft'`. | `CON-04` P-05 column form | Section 2 enum convention (trade-offs against native `ENUM` and `DOMAIN` are in section 2). Default `'draft'` means that a newly created problem is never shown by accident (`SPEC-F02` FR-02). Unpublishing changes the status and never deletes the row (`CON-04` P-10). | Native `ENUM problem_status`: rejected, see section 2 (adding a value such as `archived` needs a two-step migration). `BOOLEAN is_published`: rejected, a third state would need a type change. |
| D-9 | Partial index `problems_catalogue_idx ON problems (difficulty, title, id) WHERE status = 'published'` in the first migrations; no other secondary index. | `SPEC-F02` IDX-01 | The access pattern is known and is the same on every catalogue request: published rows only, in the `SPEC-F02` FR-08 order, read in keyset pages (P-1). This one index gives the filter, the order and the keyset start point, so PostgreSQL reads one page without a sort step; all three selected columns are in the index (review of PR #73: an index for a known pattern belongs in the first migration). | Index on `(status)` (the previous D-9): replaced, it filters but does not give the order, so every page would need a sort. Index on `(id) INCLUDE (title, difficulty) WHERE status = 'published'`: rejected, `id` order is not the catalogue order, and IDX-01 already covers the same columns. An index for the `F09` draft list is added with `F09`, when its query is known. |

#### 5.8.3 Values still waiting for their owners

| Value | Owner | What happens if it changes |
|---|---|---|
| Difficulty range `800…3500` (D-7, `C04-OQ-02`, `SPEC-F02` OQ-05); the step of `100` is API-only | Mentor | Only `problems_difficulty_range` changes; the column type stays `INTEGER`. If the range is not confirmed before the `INF-05` migration, the migration creates the column **without** `problems_difficulty_range`, and the check is added by a later migration once the range is confirmed. |
| `id` type `UUID` (D-5, `CON-04` §3.2 "Proposed") | Pair C (PR #70) | Agreed when PR #70 records dependent-pair agreement on §3.2. Until then, D-5 is proposed, not decided. |

#### 5.8.4 Reference DDL (step 2)

For review only. The `pressly/goose` migration is the `INF-05` deliverable and must match this DDL (see 5.8.3 for the difficulty check).

```sql
CREATE TABLE problems (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title      TEXT        NOT NULL,
    difficulty INTEGER     NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- not blank (5.8.6: at least one character that is not Unicode White_Space) and at most 120 characters
    CONSTRAINT problems_title_chk        CHECK (title ~ '[^\t\n\v\f\r \u0085\u00A0\u1680\u2000-\u200A\u2028\u2029\u202F\u205F\u3000]' AND char_length(title) <= 120),
    CONSTRAINT problems_difficulty_range CHECK (difficulty BETWEEN 800 AND 3500),
    CONSTRAINT problems_status_chk       CHECK (status IN ('draft', 'published'))
);

CREATE INDEX problems_catalogue_idx ON problems (difficulty, title, id)
    WHERE status = 'published';
```

#### 5.8.5 Data-access operations for `F02-01`

| # | Operation | Behaviour | Source |
|---|---|---|---|
| P-1 | List published problems, one page | **First page:** `SELECT id, title, difficulty FROM problems WHERE status = 'published' ORDER BY difficulty, title, id LIMIT $limit;`. **Next page** (keyset cursor = the last row of the previous page): the same query with `AND (difficulty, title, id) > ($after_difficulty, $after_title, $after_id)`. The order `difficulty, title, id` is fixed and total, because `id` is unique: no row is shown twice or skipped while paging. The caller asks for one row more than the page size to know whether a next page exists (`SPEC-F02` §7.1). Returns an empty result (not an error) when nothing is published or the cursor is past the last row. Never returns `status = 'draft'` rows. Every database error is returned as an error. Page size limits, page tokens and the title search (`F02-02`) belong to the API, not to this operation. | `SPEC-F02` FR-01, FR-02, FR-08, FR-09, §7.1, AC-01, AC-04, AC-09 |
| P-2 | Create problem | `INSERT INTO problems (title, difficulty, status) VALUES ($1, $2, $3) RETURNING id, title, difficulty, status;`. `id`, `created_at` and `updated_at` come from the defaults. The caller validates the input first (5.8.6); a constraint error is reported as invalid input, never as a database outage. In Sprint 3 it is used to store problems for `F02-01` (issue #62 AC-01) and by integration-test fixtures. | Issue #62 AC-01; `CON-04` §3.2 |

Editing, publishing and unpublishing problems, and the administration flow around P-2 (who may create, audit), belong to `F09` and are not Sprint 3 operations.

#### 5.8.6 Title and difficulty rules for writers (API and database)

**Blank title.** A title is blank when every character is Unicode `White_Space`: the 25 code points `U+0009`…`U+000D` (tab, line feed, vertical tab, form feed, carriage return), `U+0020` (space), `U+0085`, `U+00A0` (no-break space), `U+1680`, `U+2000`…`U+200A`, `U+2028`, `U+2029`, `U+202F`, `U+205F`, `U+3000`. This is exactly the set of Go `unicode.IsSpace`, so the API check `strings.TrimSpace(title) == ""` and the database check in `problems_title_chk` reject the same titles (both checked for every Unicode code point; review of PR #73). `btrim` is not used: it removes only ordinary spaces.

| Rule | API (`F09`, before writing) | Database (last line of defence) |
|---|---|---|
| Title not blank | `strings.TrimSpace(title) == ""` → validation error | `problems_title_chk` (same character set) |
| Title length | `utf8.RuneCountInString(title) > 120` → validation error | `problems_title_chk` (`char_length` counts characters, as Go counts runes) |
| Difficulty range `800…3500` | Validation error | `problems_difficulty_range` |
| Difficulty step `100` | Validation error | — (business rule, API only) |

Whether leading and trailing whitespace is trimmed before storing is decided by `F09`; the database accepts a title that is not blank either way. The API validates first and returns its own error for each rule, so a database constraint error on `problems` always means a bug in a writer, never a user error; the data-access layer reports it as an internal error.

### 5.9 Agreement record

| Pair | Role for this slice | Step 1 (`users`, `roles`) | Step 2 (`problems`) |
|---|---|---|---|
| Pair D | Owner; implements `INF-05` | Owner | Owner |
| Pair B | Consumer (`F01-01`) | **Agreed** — PR #69, approval by Aquarium2910 ("Pair B agrees to CON-05 for F01-01"), 2026-12-07 | Not affected |
| Pair C | Consumer (`F02-01`), `SPEC-F01` OQ-5 owner, `SPEC-F02` / `CON-04` owner | Pending | Pending |
| Pair A | Reviewer | Pending | Pending |

A step counts as agreed when every pair marked "Pending" in its column has recorded agreement (PR approval or comment with a link), after review by at least one pair other than Pair D. Agreement of section 5 does not change the Preliminary status of sections 1–4.

---

## 6. Submission schema

### 6.1 `submissions` Schema & Traceability

| Field | Type | Nullable | Default | Constraints & Traceability |
|---|---|---|---|---|
| `id` | `UUID` | NO | `gen_random_uuid()` | `PRIMARY KEY`. Also serves as `idempotency_key` and Kubernetes Job name seed. |
| `user_id` | `UUID` | NO | — | `NOT NULL REFERENCES users (id) ON DELETE RESTRICT`. Owner derived strictly from `F01` auth context. |
| `problem_id` | `UUID` | NO | — | `NOT NULL REFERENCES problems (id) ON DELETE RESTRICT`. `published` status check on creation is enforced at the API layer |
| `source_code` | `TEXT` | NO | — | Submitted Go code; never sent through RabbitMQ and never logged. Must satisfy `octet_length(source_code) BETWEEN 1 AND 65536` (64 KiB) and rejects NUL bytes; non-blank check is enforced at the API layer only |
| `state` | `TEXT` | NO | `'QUEUED'` | Lifecycle state. Constrained via `submissions_state_verdict_chk`. |
| `verdict` | `TEXT` | YES | `NULL` | Evaluation verdict. Nullable because `QUEUED`, `RUNNING`, and `CANCELLED` require `NULL`. Constrained via `submissions_state_verdict_chk`. |
| `attempt` | `INTEGER` | NO | `0` | Evaluation claim counter. `CHECK (attempt >= 0)` (upper bound `3` enforced by orchestrator). Fencing token for worker writes. |
| `created_at` | `TIMESTAMPTZ` | NO | `now()` | Time received; maps to `submitted_at`|
| `updated_at` | `TIMESTAMPTZ` | NO | `now()` | Updated explicitly by the application on every `UPDATE`. |

#### Resolved Open Questions for this Slice
- **`C05-OQ-20` (Duplicate active submission scope):** Proposed default for agreement: **one active (`QUEUED` or `RUNNING`) submission per `(user_id, problem_id)`**
- **`C05-OQ-21` (`problem_id` FK & type):** Resolved as `UUID REFERENCES problems (id) ON DELETE RESTRICT`.
- **`C05-OQ-22` (`ON DELETE` policy):** Resolved as `RESTRICT` for both `user_id` and `problem_id` (preserves submission history; unpublishing uses `problems.status = 'draft'`, never `DELETE`).
- **`C05-OQ-23` (`source_code` max size):** `65536` bytes (64 KiB) enforced in API (`413 Content Too Large`) and as a DB safety bound (`CHECK (octet_length(source_code) BETWEEN 1 AND 65536)`).
- **`C05-OQ-24` (Max attempts):** `3` total attempts. Orchestrator transitions to `FAILED` / `INTERNAL_ERROR` once `attempt > 3`.

### 6.2 Reference DDL

```sql
CREATE TABLE submissions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    problem_id  UUID        NOT NULL REFERENCES problems (id) ON DELETE RESTRICT,
    source_code TEXT        NOT NULL,
    state       TEXT        NOT NULL DEFAULT 'QUEUED',
    verdict     TEXT,
    attempt     INTEGER     NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT submissions_source_code_size_chk CHECK (octet_length(source_code) BETWEEN 1 AND 65536),
    CONSTRAINT submissions_attempt_chk          CHECK (attempt >= 0),
    CONSTRAINT submissions_state_verdict_chk    CHECK (
         (state IN ('QUEUED', 'RUNNING', 'CANCELLED') AND verdict IS NULL)
      OR (state = 'COMPLETED' AND verdict IS NOT NULL AND verdict IN (
            'ACCEPTED', 'WRONG_ANSWER', 'COMPILATION_ERROR', 'RUNTIME_ERROR',
            'TIME_LIMIT_EXCEEDED', 'MEMORY_LIMIT_EXCEEDED', 'OUTPUT_LIMIT_EXCEEDED'))
      OR (state = 'FAILED' AND verdict IS NOT NULL AND verdict = 'INTERNAL_ERROR')
    )
);

CREATE UNIQUE INDEX submissions_one_active_per_user_problem
  ON submissions (user_id, problem_id)
  WHERE state IN ('QUEUED', 'RUNNING');
```

### 6.3 State/Verdict Invariants & Attempt Fencing

1. **Valid `(state, verdict)` pairs:** Enforced in DB by `submissions_state_verdict_chk`
   - `QUEUED`, `RUNNING`, `CANCELLED` → `verdict IS NULL`
   - `COMPLETED` → one of the test verdicts
   - `FAILED` → `'INTERNAL_ERROR'` only

2. **Atomic claim:**
   ```sql
   UPDATE submissions
   SET state = 'RUNNING', attempt = attempt + 1, updated_at = now()
   WHERE id = $1 AND state IN ('QUEUED', 'RUNNING')
   RETURNING attempt;
   ```
   - `0` rows returned → already terminal (`COMPLETED`, `FAILED`, `CANCELLED`); skip and acknowledge.
   - Returned `attempt` is the run's **fencing token**.
   - If returned `attempt > 3`, orchestrator immediately executes a fenced terminal write to `FAILED` / `INTERNAL_ERROR`.

3. **Fenced terminal write:**
   ```sql
   UPDATE submissions
   SET state = $2, verdict = $3, updated_at = now()
   WHERE id = $1 
   AND state = 'RUNNING' 
   AND attempt = $4 
   AND $2 IN ('COMPLETED', 'FAILED');;
   ```
   - Stale workers from an earlier attempt affect `0` rows and are ignored.
   - Once a terminal state is written, `state = 'RUNNING'` is false for all subsequent writes.

4. **Fenced infrastructure retry (`RUNNING → QUEUED`):**
   ```sql
   UPDATE submissions
   SET state = 'QUEUED', updated_at = now()
   WHERE id = $1 AND state = 'RUNNING' AND attempt = $2;
   ```

5. **Cancellation (`QUEUED | RUNNING → CANCELLED`):**
   User-initiated, not attempt-fenced:
   ```sql
   UPDATE submissions
   SET state = 'CANCELLED', verdict = NULL, updated_at = now()
   WHERE id = $1 AND state IN ('QUEUED', 'RUNNING');
   ```
   Any in-flight worker finishing after cancellation affects `0` rows.


### 6.4 Applicable Dispatch & Result Requirements

- **Dispatch:**
  - Publish payload contains IDs only: `schema_version: 1`, `submission_id`, `problem_id`, `user_id`, `submitted_at`, with `idempotency_key = submission_id`.
  - `source_code` is read directly from PostgreSQL never sent via RabbitMQ.
  - Message acknowledgement happens **only after** the state/verdict write commits in PostgreSQL.
  - Exact DB-to-broker consistency mechanism remains governed by `DEC-12`.
- **Result write coupling:**
  - The authoritative verdict lives in `submissions.verdict`.
  - When `results` is implemented in a later slice, its row must be inserted in the **same DB transaction** as the terminal `UPDATE` on `submissions`, only when that `UPDATE` affects `1` row, copying `results.attempt = $fencing_attempt`.


### 6.5 Verification Scenarios

- **Valid rows:** `QUEUED`/`NULL`, `RUNNING`/`NULL`, `CANCELLED`/`NULL`, `COMPLETED`/`ACCEPTED` (and other 6 test verdicts), `FAILED`/`INTERNAL_ERROR`.
- **Rejected by DB constraints:**
  - `COMPLETED` + `NULL` → rejected by `submissions_state_verdict_chk`.
  - `FAILED` + `NULL` or `FAILED` + `WRONG_ANSWER` → rejected.
  - `QUEUED` + `ACCEPTED` or `CANCELLED` + `INTERNAL_ERROR` → rejected.
  - `octet_length(source_code) = 0` or `> 65536` → rejected.
  - `attempt = -1` → rejected.
  - Deleting a `users` or `problems` row that has submissions → rejected (`ON DELETE RESTRICT`).
- **Concurrency & ownership:**
  - Two concurrent `POST`s for the same active key → second hits SQLSTATE `23505` → API returns `409 Conflict` (`submission_in_progress`).
  - Stale worker finishing with `attempt = 1` after a crash-recovery claim incremented `attempt = 2` → `0` rows updated.
  - Worker finishing after `CANCELLED` → `0` rows updated (`state = 'RUNNING'` fails).
  - Learner B calling `GET /api/v1/submissions/{id}` owned by Learner A → `404 Not Found` (`SPEC-F06` FR-09).
---

## 7. Change Log

| Date | Change | Author |
|---|---|---|
| 2026-12-02 | Added section 5 (Sprint 3 slice), step 1: `users` and `roles` decisions D-1…D-4, reference DDL, `F01-01` data-access operations, step 2 placeholder for `problems`, agreement record. Marked `C05-OQ-01`…`04` as having proposed resolutions. | Pair D (Yulia) |
| 2026-12-04 | Review of PR #69: sections 3.1 and 3.2 now point to 5.2 and 5.3 (one definition per entity; the preliminary `roles` table with UUID `id` is withdrawn); `roles` exceptions added to section 2; profile claim rules added to 5.2 (a missing, empty or too-long claim keeps the stored value for both `email` and `display_name`); U-2 rewritten with `COALESCE`; reference DDL re-checked on PostgreSQL 17.11. | Pair D (Yulia) |
| 2026-12-04 | Section 5.8 (step 2): `problems` catalogue fields proposed — decisions D-5…D-9, values waiting for owners (5.8.3), reference DDL, operation P-1 for `F02-01`. `C05-OQ-21` marked as having a proposed resolution. | Pair D (Yulia) |
| 2026-12-08 | Review of PR #73: Unicode `White_Space` blank-title rule, same as Go `strings.TrimSpace` (5.8.6); title checks merged into `problems_title_chk`; difficulty step moved to the API, database keeps `problems_difficulty_range`; `problems_status_idx` added to the first migration (D-9); `TEXT` + `CHECK` vs native `ENUM` / `DOMAIN` trade-offs in section 2. Pair B agreement for step 1 recorded in 5.9. | Pair D (Yulia) |
| 2026-12-13 | Aligned section 5.8 with `SPEC-F02` (merged in PR #72): P-1 now has the FR-08 order and keyset pages (FR-09); new operation P-2 "Create problem" (issue #62 AC-01); D-9 index replaced by `SPEC-F02` IDX-01 `problems_catalogue_idx`. | Pair D (Yulia) |