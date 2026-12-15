# Feature Spec: F07 – Automated judge

---

## 1. Feature Metadata *(Required)*

| Field            | Value                                                            |
|------------------|------------------------------------------------------------------|
| Feature ID       | F07                                                              |
| Title            | Automated judge                                                  |
| Status           | Draft                                                            |
| Responsible pair | Pair D                                    |
| Reviewer pair    | TBD (must differ from Pair D)                                    |
| GitHub Issue     | [issue #92](https://github.com/ITA-Internship/GoJudge/issues/92) |
| Last updated     | 2026-12-15                                                       |

---

## 2. Overview and User Story *(Required)*

**Purpose:** Evaluate each queued Go submission automatically: compile and run it in isolation against the problem's tests, then record a final state and verdict. This specification defines how the judge behaves and what it must guarantee before any judge code is written.

**User story:**

> As a **learner**,
> I want my submitted solution to be compiled and tested automatically against hidden tests, without access to those tests,
> so that I get a trustworthy verdict on my solution.

**Expected value:** The platform gets a safe way to run untrusted learner code and a consistent verdict model. Isolation, limits and failure rules are agreed up front, so F07-01 to F07-08 can be implemented and reviewed against one reference.

---

## 3. Scope *(Required)*

**In scope:**

- Judge lifecycle: consuming a queued submission and moving it `QUEUED → RUNNING → COMPLETED` or `FAILED` per [CON-01](../../docs/contracts/CON-01.md) and [CON-02](../../docs/contracts/CON-02.md).
- Isolation of learner code and resource limits (CPU, memory, time, output, network, filesystem).
- Test visibility enforced by the judge: hidden tests are available only to the judge Job and are never returned to learners, per [CON-04](../../docs/contracts/CON-04.md).
- Failure classification: learner-code failures (verdicts) versus infrastructure failures (`FAILED`).
- Retry and idempotency: redelivery does not create duplicate final results.
- Security acceptance criteria that can be observed and tested.
- Residual risks and open decisions (DEC-08 isolation mechanism, CON-04 status).

**Out of scope:**

- Implementing the judge runtime and executing untrusted code (F07-01 to F07-08).
- Submission intake, API and dispatch (F06).
- Submission history (F08).
- Public sample runs (F05).
- Defining states, verdicts, message schema, problem packaging or database schema (CON-01, CON-02, CON-04, CON-05). This spec references them and does not redefine them.
- Cluster-level controls for the judge namespace (INF-10).
- Choosing the isolation mechanism (DEC-08). This spec records the candidates and evidence only.

---

## 4. Functional Requirements *(Required)*

| ID    | Requirement |
|-------|-------------|
| FR-01 | The judge shall consume messages from `submissions.dispatch` and load the submission source code and problem tests from PostgreSQL, never from the message. |
| FR-02 | The judge shall take a submission into work with one atomic update that sets `RUNNING` and increments `attempt` only if the state is `QUEUED` or `RUNNING`. |
| FR-03 | If the atomic update changes 0 rows, the submission is already terminal: the judge shall start no Job, write nothing, and acknowledge the message. |
| FR-04 | The judge shall write the final state and verdict only while the state is still `RUNNING` and `attempt` equals the value returned by its own take (attempt fencing, CON-05 §3.3). A write to a terminal submission, or from an older attempt, affects 0 rows and is ignored ("first terminal write wins", CON-01). The `results` row, if written, is inserted in the same transaction, only when that update affected 1 row. |
| FR-05 | The judge shall keep `verdict` null while the state is `QUEUED` or `RUNNING`, and set it together with the terminal state. |
| FR-06 | The judge shall acknowledge a message only after the result is written to PostgreSQL. |
| FR-07 | The judge handler shall wait synchronously for the Job to finish. Slow Kubernetes failures (eviction, lost node, pod pending) are bounded by the Job's `activeDeadlineSeconds`; no separate timeout mechanism is used. |
| FR-08 | The judge shall create each Job with `backoffLimit: 0`, so Kubernetes does not retry on its own. |
| FR-09 | After the Job finishes, the judge shall classify the result by the table in §8. A test failure is written as `COMPLETED` with its verdict and is never retried. |
| FR-10 | The judge shall report `TIME_LIMIT_EXCEEDED` only if the container started. A deadline reached before the container started is an infrastructure failure. |
| FR-11 | A run that exits 0 but executed zero tests shall not be `ACCEPTED`; it is an infrastructure failure. |
| FR-12 | On an infrastructure failure the handler shall return an error, so the `Retry` middleware (CON-02 §6: 1 s, 2 s) calls it again. Each call takes the submission (`attempt + 1`), deletes the previous Job of this submission, and creates a new one. The Job name stays derived from `submission_id`. |
| FR-13 | After the third failed attempt the judge shall write `FAILED` with `INTERNAL_ERROR` and acknowledge the message. If a take returns `attempt` above 3 (redelivery after a crash), the judge shall write the same result without starting a Job. |
| FR-14 | The judge shall read hidden tests only to pass them into the Job. Hidden content (CON-04 §2) shall not appear in any learner-facing data. |
| FR-15 | Learner-facing result data shall contain only the verdict and the permitted counts (passed and total hidden tests, CON-04 V-11). Counts are set only when the hidden tests ran to the end (`ACCEPTED`, `WRONG_ANSWER`); in every other case they are null. Proposal, pending C04-OQ-13 and C04-OQ-14. |
| FR-16 | The output of a hidden-test run (stdout, stderr, `go test` output, panic messages, stack traces) shall not be returned to the learner or placed in learner-facing data (CON-04 V-05, V-12). |
| FR-17 | For `COMPILATION_ERROR` the judge shall return only the verdict, with no compiler text, until the filtering rule of C04-OQ-10 is decided. |
| FR-18 | Judge logs shall refer to tests by ID or index only. They shall contain no hidden content and no learner source code (CON-04 V-03). |

---

## 5. Acceptance Criteria *(Required)*

### AC-01 – Normal evaluation

- **Given** a `QUEUED` submission with a message in `submissions.dispatch`
- **When** the judge consumes the message and the evaluation finishes
- **Then** the state goes `QUEUED → RUNNING → COMPLETED` with `attempt = 1` and a test verdict, and the message is acknowledged after the write.

### AC-02 – Message for a terminal submission

- **Given** a submission already in `COMPLETED`, `FAILED` or `CANCELLED`
- **When** a message for it is delivered again
- **Then** the judge changes nothing, starts no Job, and acknowledges the message.

### AC-03 – Redelivery after a judge crash

- **Given** a submission in `RUNNING` and an unacknowledged message (the consumer lost its broker connection before ack)
- **When** the broker redelivers the message to a live judge
- **Then** the judge takes the submission again (`attempt` increases), and only one final result is written.

### AC-04 – Learner failure is final

- **Given** a submission whose code fails a test, or exceeds a time, memory or output limit
- **When** the judge evaluates it
- **Then** the state is `COMPLETED` with the matching verdict, `attempt = 1`, exactly one Job was created, and no retry happens.

### AC-05 – Infrastructure failure is retried

- **Given** a submission whose first Job cannot start (for example an image pull error)
- **When** the first attempt ends in an infrastructure failure and the second attempt succeeds
- **Then** the judge deleted the first Job and created a new one with the same name, `attempt = 2`, and the final state is `COMPLETED`.

### AC-06 – Retries exhausted

- **Given** a submission whose Job fails for infrastructure reasons on every attempt
- **When** the third attempt fails
- **Then** the state is `FAILED` with verdict `INTERNAL_ERROR`, no fourth Job is created, and the message is acknowledged.

### AC-07 – Redelivery after retries are used up

- **Given** a submission in `RUNNING` with `attempt = 3` whose judge crashed before writing the result
- **When** the broker redelivers the message and the judge takes the submission (`attempt = 4`)
- **Then** the judge starts no Job, writes `FAILED` with `INTERNAL_ERROR`, and acknowledges the message.

### AC-08 – Deadline before the container started

- **Given** a Job whose pod stays pending until `activeDeadlineSeconds` passes
- **When** the judge classifies the result
- **Then** it is an infrastructure failure (retried), not `TIME_LIMIT_EXCEEDED`.

### AC-09 – No tests executed

- **Given** a run that exits 0 with zero tests executed
- **When** the judge classifies the result
- **Then** the verdict is not `ACCEPTED`; it is handled as an infrastructure failure.

### AC-10 – Only verdict and counts are learner-visible

- **Given** a judged submission of a problem with hidden tests
- **When** the learner-facing data of the submission is inspected
- **Then** it contains the verdict and, for `ACCEPTED` and `WRONG_ANSWER`, the passed and total hidden counts. For every other verdict the counts are null. It contains no hidden test code, input, expected output or test name.

### AC-11 – Printing a hidden input does not leak it

- **Given** a solution that prints the input it receives from a hidden test
- **When** the judge evaluates it
- **Then** the printed text appears in no learner-facing data.

### AC-12 – Compilation error without compiler text

- **Given** a solution that does not compile
- **When** the judge evaluates it
- **Then** the verdict is `COMPILATION_ERROR` and no compiler message is returned to the learner.

### AC-13 – Logs contain no hidden content

- **Given** a full judge run for a problem with hidden tests
- **When** the judge logs of the run are searched for the hidden inputs, expected outputs and test names
- **Then** none is found, and tests are referred to only by ID or index.

---

## 6. Technical Design *(Required)*

**Component responsibilities:**

| Component | Responsibility |
|-----------|----------------|
| TBD       | TBD            |

**Dependencies:**

- TBD

**Architecture decisions:**

- TBD

---

## 7. Contracts *(Conditional)*

### 7.1 API Endpoints

Not applicable: the judge exposes no HTTP endpoints. Submission API is defined in F06.

### 7.2 Data Models

Schema is owned by CON-05. The judge uses these fields of a submission:

| Field | Judge access | Note |
|-------|--------------|------|
| `source_code` | read | Loaded by `submission_id`, never from the message |
| `state` | read, write | Values per CON-01 |
| `verdict` | write | Per CON-01 state-verdict invariants |
| `attempt` | read, write | Incremented on every take; stored in PostgreSQL so a crash does not reset it |

Problem tests are read by `problem_id` (packaging and visibility per CON-04).

When a submission finishes, the judge also inserts one row into `results` (CON-05 §3.4), in the same transaction as the final update. CON-05 does not yet define columns for the test counts (C05-OQ-26).

### 7.3 Messaging Contracts

Defined in [CON-02](../../docs/contracts/CON-02.md). The judge is the consumer; there is no reply message, the result is written to PostgreSQL.

- Queue: `submissions.dispatch` (durable). The judge declares it, `submissions.dlx` and `submissions.dead` at startup before consuming.
- Message: `{ schema_version, submission_id, problem_id, user_id, submitted_at }`, IDs only. Idempotency key is `submission_id`.
- Unparsable message or unknown `schema_version`: goes to `submissions.dead`.
- Acknowledgement only after the result is written (FR-06).

### 7.4 State Transitions

States and verdicts are defined in [CON-01](../../docs/contracts/CON-01.md). Transitions performed by the judge:

| From | To | Trigger | Rule |
|------|----|---------|------|
| `QUEUED` | `RUNNING` | Judge takes the message | Atomic update, `attempt + 1` |
| `RUNNING` | `RUNNING` | Redelivery or infrastructure retry | Taken again, `attempt + 1`; the state does not go back to `QUEUED` |
| `RUNNING` | `COMPLETED` | Evaluation finished | Verdict is a test verdict (CON-01 §2); written only if state is still `RUNNING` and `attempt` matches this run's take (FR-04) |
| `RUNNING` | `FAILED` | Infrastructure failure, `attempt` above 3 | Verdict `INTERNAL_ERROR` |
| `QUEUED` / `RUNNING` | `CANCELLED` | User cancels | Mechanism open (see §11, question 1) |
| any terminal | - | Any further update | Ignored |

**Difference from CON-01:** CON-01 §1 lists an infrastructure retry flow `RUNNING → QUEUED`. This spec follows CON-02 §4 instead: a retry takes the submission in `RUNNING` again and increments `attempt`, so the state never returns to `QUEUED`. CON-01 is not changed.

---

## 8. Edge Cases and Failure Handling *(Conditional)*

### Failure classification

Classes and verdicts are defined in CON-01 §2 and §3. This table maps what the judge observes to them. The signals come from SPK-01 and SPK-06.

| Observed result | Class | Result | Retried |
|-----------------|-------|--------|---------|
| Job `Complete`, exit 0, tests run, none failed | Test | `COMPLETED` / `ACCEPTED` | No |
| Tests ran, at least one failed | Test | `COMPLETED` / `WRONG_ANSWER` | No |
| Code does not compile | Test | `COMPLETED` / `COMPILATION_ERROR` | No |
| Panic or non-zero exit outside a failed assertion | Test | `COMPLETED` / `RUNTIME_ERROR` | No |
| Container started, Job `DeadlineExceeded` (exit 143) | Test | `COMPLETED` / `TIME_LIMIT_EXCEEDED` | No |
| Container `OOMKilled` (exit 137) | Test | `COMPLETED` / `MEMORY_LIMIT_EXCEEDED` | No |
| Output cut by the output limit (truncation marker) | Test | `COMPLETED` / `OUTPUT_LIMIT_EXCEEDED` | No |
| Pod never started (image pull error, pending) or deadline reached before the container started | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |
| Pod evicted, node lost, node memory pressure | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |
| Exit 0 with zero tests executed (broken problem package, SPK-01 "no tests to run") | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |
| Database or Kubernetes API error, judge crash | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |

How `WRONG_ANSWER` and `RUNTIME_ERROR` are told apart (both can exit 1), and how compile errors are detected, is decided in F07-05. Compile and runtime of learner code were not measured in the spikes (SPK-06 limitations).

### Edge cases

| Scenario | Expected behaviour |
|----------|--------------------|
| Message for an already terminal submission | Skipped and acknowledged (AC-02) |
| Message redelivered while an old Job still runs | Submission is taken again (`attempt + 1`), the old Job is deleted, a new Job is created; only the first terminal write counts |
| Late result from an earlier attempt | Ignored: the final write needs state `RUNNING` and the `attempt` of its own take. A newer take increments `attempt`, so the stale write affects 0 rows; a terminal state is never overwritten |
| Learner code fails (any test verdict) | Final, no retry (AC-04) |
| Infrastructure failure, attempts left | Handler returns an error, `Retry` calls it again after 1 s, then 2 s (AC-05) |
| Infrastructure failure on the third attempt | `FAILED` / `INTERNAL_ERROR`, message acknowledged (AC-06) |
| Message that cannot be parsed or has an unknown `schema_version` | Goes to `submissions.dead` (CON-02 §7) |
| Database unavailable when writing the result | Handler returns an error and is retried; if retries are exhausted the message goes to `submissions.dead` and the submission stays unfinished (residual risk) |

---

## 9. Security Considerations *(Required)*

- [ ] **Authentication:** TBD
- [ ] **Authorisation:** TBD
- [ ] **Input validation:** TBD
- [x] **Sensitive data:** Hidden tests (code, inputs, expected outputs, fixtures, names) and the output of hidden-test runs are never returned to a learner and never written to a log (FR-14 to FR-18; CON-04 V-02 to V-05, V-11, V-12). Only the judge and administrator endpoints read hidden assets (CON-04 V-04). Learner source code is not logged.
- [ ] **Execution isolation:** TBD (next iteration). Includes CON-04 V-06: learner code must not be able to read hidden test assets while it runs. How this is enforced is open (C04-OQ-09, DEC-08).

---

## 10. Verification Plan *(Required)*

| AC    | Verification type | Test or scenario | Automated? |
|-------|-------------------|------------------|------------|
| AC-01 | Integration | Publish a message for a `QUEUED` submission with a mock executor; assert `RUNNING` then `COMPLETED`, `attempt = 1`, ack after write | Yes |
| AC-02 | Integration | Deliver a message for a `COMPLETED` submission; assert no state change, no Job, message acknowledged | Yes |
| AC-03 | Integration | Kill the consumer before ack; assert redelivery, `attempt = 2`, one final result | Yes |
| AC-04 | Integration | Mock executor returns each test failure; assert `COMPLETED`, matching verdict, `attempt = 1`, one Job | Yes |
| AC-05 | Integration | Executor fails once with an infrastructure error; assert old Job deleted, new Job, `attempt = 2`, `COMPLETED` | Yes |
| AC-06 | Integration | Executor always fails with an infrastructure error; assert `FAILED` / `INTERNAL_ERROR`, exactly 3 attempts, ack | Yes |
| AC-07 | Integration | Set `attempt = 3` on a `RUNNING` submission and deliver its message; assert `attempt = 4`, no Job, `FAILED` / `INTERNAL_ERROR`, ack | Yes |
| AC-08 | Integration (cluster) | Job that cannot be scheduled until the deadline; assert infrastructure failure, not `TIME_LIMIT_EXCEEDED` (F07-08) | Yes |
| AC-09 | Unit | Parser input with exit 0 and zero tests; assert not `ACCEPTED` | Yes |
| AC-10 | Integration | Judge a submission of a problem with hidden tests; assert the learner-facing data holds only the verdict and the counts (null for other verdicts), and search it for hidden inputs, expected outputs and test names (CON-04 §5.2 V-11, V-12) | Yes |
| AC-11 | Integration | Submit a solution that prints its test input; assert the printed text is absent from all learner-facing data (CON-04 V-05) | Yes |
| AC-12 | Integration | Submit code that does not compile; assert `COMPILATION_ERROR` and no compiler text in learner-facing data | Yes |
| AC-13 | Log review | Run a full judge run and search its logs for hidden inputs, expected outputs and test names (CON-04 V-03, RSK-07) | Partly (search is scripted, review is manual) |

---

## 11. Dependencies and Open Questions *(Required)*

**Related features:**

- F06 – Submit solution: produces queued submissions.
- F08 – Submission history: displays states and verdicts set by the judge.

**Open questions:**

| # | Question | Owner | Status |
|---|----------|-------|--------|
| 1 | **Cancellation:** how does `CANCELLED` reach an evaluation that is already running? Also, which feature owns the cancel action? (CON-02 open question) | F07-01 | Open |
| 2 | **Hung judge:** redelivery happens only when the broker sees the consumer connection close. A judge that hangs but stays connected is not redelivered until the broker's consumer ack timeout (a broker setting, not defined in CON-02). Is an ack timeout or a sweeper for stale `RUNNING` submissions needed? | Pair D | Open |
| 3 | **Compiler diagnostics:** hidden test files are compiled with the learner's file, so a raw compiler message can contain hidden test code. Until a filtering rule exists the judge returns no compiler text (FR-17). (C04-OQ-10) | Pair C | Open |
| 4 | **Counts:** what counts as one hidden test (top-level test, subtest or file), and which counts are returned when hidden tests did not finish. FR-15 is a proposal. (C04-OQ-13, C04-OQ-14) | Pair C, Mentor | Open |
| 5 | **Hidden asset protection:** how the Job keeps hidden test assets unreadable by learner code (CON-04 V-06). (C04-OQ-09, depends on DEC-08) | Pair C, Pair B | Open |
| 6 | **Stored details:** which evaluation details `results` stores and whether a row exists for every `COMPLETED` and `FAILED` submission. (C05-OQ-26) | CON-05 owner | Open |
| 7 | **Per-problem limits and test version:** are time and memory limits per problem, and is the test version recorded with the result? (C04-OQ-05, C04-OQ-07) | Mentor, Pair C | Open |

**Residual risks:**

- In the worst case a submission uses up to 3 deadlines in a row, and for all that time its message stays unacknowledged and blocks the consumer (FR-07, FR-12).
- If the database is down when a result must be written, the submission is left unfinished and its message goes to `submissions.dead` for manual handling (CON-02 §7).
- The signals for `COMPILATION_ERROR`, `RUNTIME_ERROR` and `OUTPUT_LIMIT_EXCEEDED` were not measured with learner code in the spikes; the mapping in §8 is based on CON-01 and trusted fixtures.
- Hidden tests are compiled together with the learner's code (CON-04 6.2 B), so they run in one process. This spec guarantees that no hidden content is returned or logged, not that learner code cannot read it (V-06, question 5).
- Side channels remain: each submission leaks the verdict and the counts, and the count reveals the number of hidden tests (CON-04 6.4 B).

**Idempotency boundary:** The judge's idempotency (key `submission_id`) covers only repeated delivery of the same submission. Two submissions with identical code and different IDs are evaluated independently; the judge does not deduplicate by content. Duplicate requests at intake are decided by F06 OQ-01 (reject with `409` or queue).

**Blockers:**

- DEC-04 and DEC-12 are not approved; CON-02 changes if either changes (CON-02 header).
- CON-04 is Draft: C04-OQ-09, 10, 13 and 14 block its approval, and Pair D has not recorded its agreement (CON-04 §10).

---

## 12. Review and Approval *(Required)*

| Role     | Name or pair | Date | Outcome |
|----------|--------------|------|---------|
| Author   | Pair D       | TBD  | TBD     |
| Reviewer | TBD          | TBD  | TBD     |

**Approval checklist:**

- [ ] Acceptance criteria are unambiguous and numbered.
- [ ] Every required contract is defined and agreed.
- [ ] Every acceptance criterion has a verification entry.
- [ ] Security considerations are documented.
- [ ] No critical open questions remain.
- [ ] Reviewer is from a different pair.
