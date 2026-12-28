# Feature Spec: F07 – Automated judge

---

## 1. Feature Metadata *(Required)*

| Field            | Value                                                            |
|------------------|------------------------------------------------------------------|
| Feature ID       | F07                                                              |
| Title            | Automated judge                                                  |
| Status           | Approved                                                         |
| Responsible pair | Pair D                                                           |
| Reviewer pair    | Pair A                                                           |
| GitHub Issue     | [issue #92](https://github.com/ITA-Internship/GoJudge/issues/92) |
| Last updated     | 2026-12-21                                                       |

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
- Residual risks and open decisions.

**Out of scope:**

- Implementing the judge runtime and executing untrusted code (F07-01 to F07-08).
- Submission intake, API and dispatch (F06).
- Submission history (F08).
- Public sample runs (F05).
- Defining states, verdicts, message schema, problem packaging or database schema (CON-01, CON-02, CON-04, CON-05). This spec references them and does not redefine them.
- Cluster-level controls for the judge namespace (INF-10).
- Comparing isolation mechanisms (done in SPK-05 and SPK-06). This spec uses gVisor with `network=none` (DEC-08).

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
| FR-07 | Each message handler shall wait synchronously for its own Job to finish; handlers run in parallel (FR-25). Slow Kubernetes failures (eviction, lost node, pod pending) are bounded by the Job's `activeDeadlineSeconds`; no separate timeout mechanism is used. |
| FR-08 | The judge shall create each Job with `backoffLimit: 0`, so Kubernetes does not retry on its own. |
| FR-09 | After the Job finishes, the judge shall classify the result by the table in §8. A test failure is written as `COMPLETED` with its verdict and is never retried. |
| FR-10 | The judge shall report `TIME_LIMIT_EXCEEDED` only when test execution exceeds its time limit. Pod startup and compilation do not count against it. A Job deadline reached before the container started is an infrastructure failure. |
| FR-11 | The judge shall report `ACCEPTED` only if every expected test of the problem reported a pass. If the code compiled, no time, memory or output limit was exceeded, and expected tests are missing from the result (for example, the code called `os.Exit`), the verdict is `RUNTIME_ERROR`, not an infrastructure failure. |
| FR-12 | On an infrastructure failure the handler shall return an error, so the `Retry` middleware (CON-02 §6: 1 s, 2 s) calls it again. Each call takes the submission (`attempt + 1`). If the previous Job ended in an infrastructure failure, the judge deletes it, waits until the Job and its Pods are gone, and only then creates a new one. The Job name stays derived from `submission_id`. If a Job of this submission still exists and did not end in an infrastructure failure (it is running or has finished, for example after a redelivery), the judge creates no new Job: it waits for that Job if needed and collects its result (CON-02 §4). |
| FR-13 | After the third failed attempt the judge shall write `FAILED` with `INTERNAL_ERROR` and acknowledge the message. If a take returns `attempt` above 3 (redelivery after a crash), the judge shall write the same result without starting a Job. |
| FR-14 | The judge shall read hidden tests only to pass them into the Job. Hidden content (CON-04 §2) shall not appear in any learner-facing data. |
| FR-15 | Learner-facing result data shall contain only the verdict and the permitted counts (passed and total hidden tests, CON-04 V-11). Counts are set only when the hidden tests ran to the end (`ACCEPTED`, `WRONG_ANSWER`); in every other case they are null. Proposal, pending C04-OQ-13 and C04-OQ-14. |
| FR-16 | The output of a hidden-test run (stdout, stderr, `go test` output, panic messages, stack traces) shall not be returned to the learner or placed in learner-facing data (CON-04 V-05, V-12). |
| FR-17 | For `COMPILATION_ERROR` the judge shall return only the verdict, with no compiler text, until the filtering rule of C04-OQ-10 is decided. |
| FR-18 | Judge logs shall refer to tests by ID or index only. They shall contain no hidden content and no learner source code (CON-04 V-03). |
| FR-19 | Every judge Job shall run under gVisor with `network=none`: no external network, DNS or Kubernetes API access from the first instruction. The Job builder shall always set this `runtimeClassName`. |
| FR-20 | The container shall run as non-root with no privilege escalation, all capabilities dropped, the `RuntimeDefault` seccomp profile, a read-only root filesystem with `/tmp` (`emptyDir`) as the only writable path, no service-account token and no application secrets. |
| FR-21 | Learner code and tests shall be provided to the Pod from outside as read-only volumes. Results leave the Pod only through stdout and the exit code. |
| FR-22 | Every Job shall have the limits of §9. CPU and memory requests shall equal the limits, so that other Jobs on the node cannot reduce the resources of a run. |
| FR-23 | Time and memory limits are set per problem and shall not exceed the platform maximum (proposed default of C04-OQ-05). |
| FR-24 | Compilation shall have its own time budget, separate from the learner's time limit. |
| FR-25 | The judge shall evaluate up to N submissions concurrently. N is configurable and shall not exceed what the cluster can schedule with the requests of FR-22. Further submissions wait in `submissions.dispatch` as `QUEUED`, where no Job deadline is running. |
| FR-26 | The judge shall collect the result before the Job is cleaned up, and finished Jobs shall be removed automatically (TTL). |
| FR-27 | A Pod evicted because learner code exceeded the `/tmp` size limit shall be reported as `RUNTIME_ERROR` and not retried. Other evictions remain infrastructure failures. |
| FR-28 | The judge shall read at most a fixed number of bytes from the Pod log (`PodLogOptions.LimitBytes`), as a second layer behind the output wrapper. The wrapper shall be set non-dumpable (`PR_SET_DUMPABLE=0`) to make writing to `/proc/1/fd/1` harder. If the log reaches this byte limit, or was cut by the output limit, the verdict is `OUTPUT_LIMIT_EXCEEDED` with no retry. This check takes priority over FR-11 (missing expected tests). |
| FR-29 | The judge shall use its own database user. It can read submissions, problem tests and problem limits, update the state, verdict and attempt of a submission, and insert results. It has no access to other tables. |
| FR-30 | In Kubernetes the judge can only manage its own runs (Jobs, their Pods, logs and input files), and only in one dedicated namespace. That namespace contains no secrets. The judge service itself runs outside it. |
| FR-31 | After a run, no Job, Pod or object holding learner code or tests (for example a ConfigMap) shall remain in the cluster. |
| FR-32 | The judge shall not be exposed to public use until the adversarial tests (F07-07) pass and the security review of the isolation mechanism (HRD-01) is done (MVP proposal §7). |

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
- **Then** the judge takes the submission again (`attempt` increases), creates no second Job while the first one still exists, and only one final result is written.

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

### AC-09 – Expected tests did not report

- **Given** a solution that compiles and calls `os.Exit(0)` before the tests run, with or without printing a fake `PASS`
- **When** the judge classifies the result
- **Then** the verdict is `RUNTIME_ERROR`, not `ACCEPTED`, and no retry happens.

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

### AC-14 – Sandbox boundaries hold

- **Given** a test fixture that tries to open network connections, write outside `/tmp`, call `setuid(0)` and read a service-account token
- **When** it runs in a judge Job
- **Then** every attempt fails.

### AC-15 – Job specification is complete

- **Given** any submission
- **When** the Job builder creates the Job specification
- **Then** it contains the gVisor `runtimeClassName`, the security settings of FR-20 and the limits of §9, with CPU and memory requests equal to limits.

### AC-16 – Load does not change the verdict

- **Given** a CPU-bound solution that is `ACCEPTED` within its time limit on an idle cluster
- **When** it is judged while the judge runs its maximum number of concurrent Jobs
- **Then** the verdict is still `ACCEPTED` and no Job fails for lack of capacity.

### AC-17 – Compilation time is not the learner's time

- **Given** a correct solution whose compilation takes longer than the problem's time limit but stays within the compile budget
- **When** the judge evaluates it
- **Then** the verdict is not `TIME_LIMIT_EXCEEDED`.

### AC-18 – Submissions are evaluated in parallel

- **Given** a judge configured with N concurrent evaluations (N ≥ 2) and more than N `QUEUED` submissions
- **When** the judge consumes them
- **Then** N submissions are `RUNNING` at the same time, the rest stay `QUEUED`, and each is taken when a running one finishes.

### AC-19 – Filling `/tmp` is a learner failure

- **Given** learner code that fills the temporary folder `/tmp` over its size limit, so that Kubernetes stops the run
- **When** the judge classifies the result
- **Then** the verdict is `RUNTIME_ERROR`, exactly one Job was created, and no retry happens.

### AC-20 – Output limit cannot be bypassed

- **Given** learner code that tries to get around the output limit by writing a large text straight to the container output (`/proc/1/fd/1`), past the wrapper that cuts it
- **When** the judge collects the result
- **Then** the judge reads no more than the byte limit of FR-28, the verdict is `OUTPUT_LIMIT_EXCEEDED`, even if no test result is in the part it read, and no retry happens.

### AC-21 – Fork bomb stays inside the run

- **Given** learner code that keeps starting new processes without end (a fork bomb)
- **When** the judge evaluates it
- **Then** the verdict is a test verdict other than `ACCEPTED`, not `INTERNAL_ERROR`, the node stays healthy and other runs finish normally.

### AC-22 – Reading hidden test files leaks nothing

- **Given** learner code that, instead of solving the task, looks for the hidden test files and prints what it finds
- **When** the judge evaluates it
- **Then** even if the code can read test files, nothing it prints appears in any learner-facing data or log.

### AC-23 – No secrets inside the run

- **Given** learner code that looks for passwords and access keys in its environment variables and files
- **When** it runs in a judge Job
- **Then** it finds no database or broker credentials, no service-account token and no application secrets.

### AC-24 – Nothing remains after a run

- **Given** a finished, failed or retried submission
- **When** cleanup has completed
- **Then** the judge namespace holds no Job, Pod or input object of that submission.

### AC-25 – The judge has only the rights it needs

- **Given** the credentials of the judge service
- **When** they are used to read another database table, or to read secrets or manage objects in another namespace
- **Then** every such attempt is refused.

### AC-26 – No public use before the security gate

- **Given** the judge is not yet reviewed
- **When** a release for public use is proposed
- **Then** it is allowed only with a passing adversarial test run and a completed security review on record.

---

## 6. Technical Design *(Required)*

**Component responsibilities:**

| Component | Responsibility |
|-----------|----------------|
| Orchestrator (F07-01, F07-06) | Consumes messages, takes submissions, retries, writes the final state |
| Job builder (F07-02a) | Builds the Job specification with the security settings and limits |
| Job runner (F07-02b, F07-03) | Creates, watches and deletes Jobs, collects the result before cleanup |
| Job input delivery (F07-04) | Provides learner code and tests, including hidden ones, to the Pod as read-only volumes |
| Verdict mapping (F07-05) | Classifies the result per §8 |

**Dependencies:**

- PostgreSQL (submissions, problem tests, results) and RabbitMQ (CON-02).
- Kubernetes through `client-go`.
- gVisor (`runsc`) with a `network=none` handler and its RuntimeClass on every judge node.
- Judge namespace, RBAC and quotas (INF-10), judge runner image (INF-12b).

**Architecture decisions:**

- One Kubernetes Job per submission (DEC-02).
- gVisor with `network=none` is the isolation mechanism (DEC-08). Evidence: SPK-05, SPK-06. Cilium is the fallback if the gVisor conditions cannot be met (SPK-05 SC-B).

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
| `RUNNING` | `FAILED` | Third attempt ends in an infrastructure failure, or a take returns `attempt` above 3 | Verdict `INTERNAL_ERROR` (FR-13) |
| `QUEUED` / `RUNNING` | `CANCELLED` | User cancels | Mechanism open (see §11, question 1) |
| any terminal | - | Any further update | Ignored |

**Difference from CON-01:** CON-01 §1 lists an infrastructure retry flow `RUNNING → QUEUED`. This spec follows CON-02 §4 instead: a retry takes the submission in `RUNNING` again and increments `attempt`, so the state never returns to `QUEUED`. CON-01 is not changed.

---

## 8. Edge Cases and Failure Handling *(Conditional)*

### Failure classification

Classes and verdicts are defined in CON-01 §2 and §3. This table maps what the judge observes to them. The signals come from SPK-01 and SPK-06.

| Observed result | Class | Result | Retried |
|-----------------|-------|--------|---------|
| Job `Complete`, exit 0, every expected test reported a pass | Test | `COMPLETED` / `ACCEPTED` | No |
| Tests ran, at least one failed | Test | `COMPLETED` / `WRONG_ANSWER` | No |
| Code does not compile | Test | `COMPLETED` / `COMPILATION_ERROR` | No |
| Panic or non-zero exit outside a failed assertion | Test | `COMPLETED` / `RUNTIME_ERROR` | No |
| Test execution exceeded its time limit | Test | `COMPLETED` / `TIME_LIMIT_EXCEEDED` | No |
| Container `OOMKilled` (exit 137) | Test | `COMPLETED` / `MEMORY_LIMIT_EXCEEDED` | No |
| Output cut by the output limit (truncation marker), or log reached the byte limit of FR-28; takes priority over missing expected tests | Test | `COMPLETED` / `OUTPUT_LIMIT_EXCEEDED` | No |
| Pod never started (image pull error, pending) or deadline reached before the container started | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |
| Pod evicted because `/tmp` exceeded its size limit | Test | `COMPLETED` / `RUNTIME_ERROR` | No |
| Pod evicted for any other reason, node lost, node memory pressure | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |
| Code compiled, but expected tests did not report (for example, `os.Exit`) | Test | `COMPLETED` / `RUNTIME_ERROR` | No |
| Database or Kubernetes API error, judge crash | Infrastructure | `FAILED` / `INTERNAL_ERROR` after retries | Yes |

How `WRONG_ANSWER` and `RUNTIME_ERROR` are told apart (both can exit 1), and how compile errors are detected, is decided in F07-05. Compile and runtime of learner code were not measured in the spikes (SPK-06 limitations).

### Edge cases

| Scenario | Expected behaviour |
|----------|--------------------|
| Message for an already terminal submission | Skipped and acknowledged (AC-02) |
| Message redelivered while an old Job still runs | Submission is taken again (`attempt + 1`). The running Job is not deleted and no second Job is created: the judge waits for it and writes its result with the new `attempt` (FR-12, CON-02 §4) |
| Late result from an earlier attempt | Ignored: the final write needs state `RUNNING` and the `attempt` of its own take. A newer take increments `attempt`, so the stale write affects 0 rows; a terminal state is never overwritten |
| Learner code fails (any test verdict) | Final, no retry (AC-04) |
| Infrastructure failure, attempts left | Handler returns an error, `Retry` calls it again after 1 s, then 2 s (AC-05) |
| Infrastructure failure on the third attempt | `FAILED` / `INTERNAL_ERROR`, message acknowledged (AC-06) |
| Message that cannot be parsed or has an unknown `schema_version` | Goes to `submissions.dead` (CON-02 §7) |
| Database unavailable when writing the result | Handler returns an error and is retried; if retries are exhausted the message goes to `submissions.dead` and the submission stays unfinished (residual risk) |

---

## 9. Security Considerations *(Required)*

- [x] **Authentication:** The judge has no HTTP endpoints; learners are authenticated by F06. The judge connects to PostgreSQL, RabbitMQ and Kubernetes with its own credentials.
- [x] **Authorisation:** Least privilege in the database and in Kubernetes (FR-29, FR-30). The concrete cluster settings belong to INF-10.
- [x] **Input validation:** The message is checked against the CON-02 schema and version. `problem_id` and `source_code` are taken from the database, not from the message. Learner code and Pod output are untrusted data: they are never placed into a shell command or a file name, and output is read with a size limit (FR-28).
- [x] **Sensitive data:** Hidden tests (code, inputs, expected outputs, fixtures, names) and the output of hidden-test runs are never returned to a learner and never written to a log (FR-14 to FR-18; CON-04 V-02 to V-05, V-11, V-12). Only the judge and administrator endpoints read hidden assets (CON-04 V-04). Learner source code is not logged.
- [x] **Execution isolation:** gVisor with `network=none` plus the Pod settings of FR-19 to FR-22. CON-04 V-06 (learner code must not read hidden test assets) is required but its enforcement is open (C04-OQ-09).

**Resource limits.** Starting values come from the SPK-06 experiments, which ran trusted fixtures without compilation. F07-02a confirms or changes them by measurement.

| Limit | Starting value (also the platform maximum) | Set | Evidence under gVisor |
|-------|--------------------------------------------|-----|-----------------------|
| Test execution time | 5 s | Per problem | Job deadline verified (E11); a separate test time limit was not measured |
| Memory (request = limit) | 512Mi | Per problem | Verified on the host, one probe Pod (E17) |
| CPU (request = limit) | 1 core | Platform | Limit verified on the host, one probe Pod (E16); request = limit not measured |
| `/tmp` | 256Mi | Platform | Verified writable only there (E12); size limit and eviction not measured |
| Output | 1 MiB | Platform | Wrapper verified (E13); bypass through `/proc/1/fd/1` not tested (SPK-01 §5) |
| Processes | Value set by F07-02a (SPK-06 used 128) | Platform | Not verified (E14, E15) |
| Compile time budget | Value set by F07-02a | Platform | Not measured |
| Job `activeDeadlineSeconds` | Covers startup, compile and tests; value set by F07-02a | Platform | Mechanism verified (E11) |

Under gVisor, figures measured inside the sandbox are not evidence that a limit holds. Limits are verified from the host cgroup or from the Pod and Job status (SPK-06).

---

## 10. Verification Plan *(Required)*

| AC    | Verification type | Test or scenario | Automated? |
|-------|-------------------|------------------|------------|
| AC-01 | Integration | Publish a message for a `QUEUED` submission with a mock executor; assert `RUNNING` then `COMPLETED`, `attempt = 1`, ack after write | Yes |
| AC-02 | Integration | Deliver a message for a `COMPLETED` submission; assert no state change, no Job, message acknowledged | Yes |
| AC-03 | Integration | Kill the consumer before ack while the Job runs; assert redelivery, `attempt = 2`, still one Job, one final result | Yes |
| AC-04 | Integration | Mock executor returns each test failure; assert `COMPLETED`, matching verdict, `attempt = 1`, one Job | Yes |
| AC-05 | Integration | Executor fails once with an infrastructure error; assert old Job deleted, new Job, `attempt = 2`, `COMPLETED` | Yes |
| AC-06 | Integration | Executor always fails with an infrastructure error; assert `FAILED` / `INTERNAL_ERROR`, exactly 3 attempts, ack | Yes |
| AC-07 | Integration | Set `attempt = 3` on a `RUNNING` submission and deliver its message; assert `attempt = 4`, no Job, `FAILED` / `INTERNAL_ERROR`, ack | Yes |
| AC-08 | Integration (cluster) | Job that cannot be scheduled until the deadline; assert infrastructure failure, not `TIME_LIMIT_EXCEEDED` (F07-08) | Yes |
| AC-09 | Unit and integration (cluster) | Parser input with missing and faked test events; a solution calling `os.Exit(0)` in `init`; assert `RUNTIME_ERROR` | Yes |
| AC-10 | Integration | Judge a submission of a problem with hidden tests; assert the learner-facing data holds only the verdict and the counts (null for other verdicts), and search it for hidden inputs, expected outputs and test names (CON-04 §5.2 V-11, V-12) | Yes |
| AC-11 | Integration | Submit a solution that prints its test input; assert the printed text is absent from all learner-facing data (CON-04 V-05) | Yes |
| AC-12 | Integration | Submit code that does not compile; assert `COMPILATION_ERROR` and no compiler text in learner-facing data | Yes |
| AC-13 | Log review | Run a full judge run and search its logs for hidden inputs, expected outputs and test names (CON-04 V-03, RSK-07) | Partly (search is scripted, review is manual) |
| AC-14 | Adversarial (cluster) | SPK-06 network and filesystem fixtures and the SPK-01 privilege check, run through the production Job builder (F07-07) | Yes |
| AC-15 | Unit | Assert the fields of the built Job specification, without a cluster (F07-02a) | Yes |
| AC-16 | Integration (cluster) | Judge a CPU-bound reference solution alone and under maximum concurrency; assert the same verdict (TST-03) | Yes |
| AC-17 | Integration (cluster) | Judge a slow-to-compile reference solution; assert the verdict is not `TIME_LIMIT_EXCEEDED` | Yes |
| AC-18 | Integration | Mock executor that blocks; publish more than N messages; assert exactly N submissions `RUNNING` and the rest `QUEUED`, then release and assert all complete (TST-03 on staging) | Yes |
| AC-19 | Adversarial (cluster) | Fill `/tmp` past its limit; assert `RUNTIME_ERROR` and one Job (F07-07) | Yes |
| AC-20 | Adversarial (cluster) | Flood `/proc/1/fd/1`; assert the bytes read are bounded and the verdict is `OUTPUT_LIMIT_EXCEEDED` (F07-07) | Yes |
| AC-21 | Adversarial (cluster) | SPK-06 process fixture through the production Job builder; assert a test verdict, a healthy node and a normal parallel run (F07-07) | Yes |
| AC-22 | Adversarial (cluster) | Submit code that looks for test files and prints them; search learner-facing data and logs (CON-04 §5.2 V-06, F07-07) | Yes |
| AC-23 | Adversarial (cluster) | Submit code that prints its environment variables and mounted files; assert no credentials or tokens (F07-07) | Yes |
| AC-24 | Integration (cluster) | List the namespace after successful, failed and retried runs; assert it is empty of judge objects | Yes |
| AC-25 | Integration (cluster) | Try the forbidden database and Kubernetes actions with the judge credentials; assert refusal (INF-10) | Yes |
| AC-26 | Manual (release checklist) | Check the F07-07 results and the HRD-01 record before public deployment (TST-04) | No |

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
| 8 | **Compilation:** what is the compile time budget, what is the verdict when it or the memory limit is exceeded during compilation, and can a pre-warmed build cache in the image shorten it? (SPK-01: about 49 s without a cache, on runc) | F07-02a | Open |
| 9 | **Process limit:** which value and mechanism enforce it under gVisor? | F07-02a | Open |
| 10 | **Database grants:** which task creates the judge's database user with the rights of FR-29? | Mentor | Open |

**Residual risks:**

- In the worst case a submission uses up to 3 deadlines in a row, and for all that time its message stays unacknowledged and occupies one of the N concurrent slots (FR-07, FR-12, FR-25).
- If the database is down when a result must be written, the submission is left unfinished and its message goes to `submissions.dead` for manual handling (CON-02 §7).
- The signals for `COMPILATION_ERROR`, `RUNTIME_ERROR` and `OUTPUT_LIMIT_EXCEEDED` were not measured with learner code in the spikes; the mapping in §8 is based on CON-01 and trusted fixtures.
- Hidden tests are compiled together with the learner's code (CON-04 6.2 B), so they run in one process. This spec guarantees that no hidden content is returned or logged, not that learner code cannot read it (V-06, question 5).
- Side channels remain: each submission leaks the verdict and the counts, and the count reveals the number of hidden tests (CON-04 6.4 B).
- Learner code shares the process and stdout with the tests, so a determined solution may forge test output. FR-11 stops the simple cases only.
- Under gVisor, non-root enforcement, TTL cleanup, cancellation and compilation of learner code were not tested, and the process limit is not verified (SPK-06).
- The output wrapper and the learner code run as the same user, so a test can write to the container's stdout directly and bypass the wrapper (SPK-01 §5). FR-28 limits what the judge reads; neither mitigation was tested.
- Kubelet does not evict a Pod that exceeds the `/tmp` limit immediately, and telling this eviction apart from other evictions was not tested.
- The RuntimeClass is chosen per Pod. A Pod without it has a normal network; cluster-level enforcement (INF-10) is not tested (SPK-05).
- A broken problem package (for example, tests that never report) shows up as `RUNTIME_ERROR` for the learner. Checking a reference solution before publishing would catch it, but that is only proposed (C04-OQ-06).
- Equal CPU requests and limits reserve a core, but run time can still vary with gVisor overhead and the node hardware, so solutions close to the time limit may get different verdicts.

**Idempotency boundary:** The judge's idempotency (key `submission_id`) covers only repeated delivery of the same submission. Two submissions with identical code and different IDs are evaluated independently; the judge does not deduplicate by content. Duplicate requests at intake are decided by F06 OQ-01 (reject with `409` or queue).

---

## 12. Review and Approval *(Required)*

| Role     | Name or pair | Date | Outcome |
|----------|--------------|------|---------|
| Author   | Pair D       | 2026-12-18 | Submitted |
| Reviewer | Pair A       | 2026-12-18 | Approved |

**Approval checklist:**

- [ ] Acceptance criteria are unambiguous and numbered.
- [ ] Every required contract is defined and agreed.
- [ ] Every acceptance criterion has a verification entry.
- [ ] Security considerations are documented.
- [ ] No critical open questions remain.
- [ ] Reviewer is from a different pair.
