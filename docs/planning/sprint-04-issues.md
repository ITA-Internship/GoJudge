# GoJudge Sprint 4: GitHub Issue Manifest

**Period:** 14–29 December 2026  
**Status:** Proposed for mentor approval  
**Source:** `sprint4_planning.md`  
**Committed:** 12 issues / 30 PD  
**Stretch:** 5 issues / 9 PD (optional)

All Sprint 3 committed and stretch work is mentor-confirmed complete. Pending merges, green CI and approval records are start-of-sprint gates. No carry-over issues are created. Estimates are pair-days; story points and individual assignees are intentionally not invented. Titles and issue-level criteria below elaborate the planning source, subject to approved specifications and contracts.

## Issue index

| ID | Backlog | Title | Pair | PD | Scope |
|---|---|---|---|---:|---|
| S4-01 | SPEC-F03 | [SPEC-F03] Approve problem details specification | A | 1.5 | Committed |
| S4-02 | F01-03 | [F01-03] Implement sign-in and sign-out UI | A | 1.5 | Committed |
| S4-03 | F02-03 | [F02-03] Implement problem catalogue UI | A | 1.5 | Committed |
| S4-04 | F03-02 | [F03-02] Implement problem details UI and editor integration | A | 1.5 | Committed |
| S4-05 | F01-02b | [F01-02b] Complete endpoint-level authorisation | B | 2 | Committed |
| S4-06 | F02-02 | [F02-02] Implement catalogue list endpoint | B | 3 | Committed |
| S4-07 | F03-01 | [F03-01] Implement problem details endpoint | B | 4 | Committed |
| S4-08 | CON-05b | [CON-05b] Agree submission data-model slice | C | 2 | Committed |
| S4-09 | F06-01 | [F06-01] Implement submission creation endpoint | C | 4 | Committed |
| S4-10 | F06-02a | [F06-02a] Implement initial RabbitMQ dispatch integration | C | 2 | Committed |
| S4-11 | SPEC-F07 | [SPEC-F07] Approve automated judge specification | D | 4 | Committed |
| S4-12 | F07-02a.1 | [F07-02a.1] Implement secure Job specification builder first slice | D | 3 | Committed |
| S4-ST01 | F04-02 | [F04-02] Implement active-session preservation | A | 1.5 | Stretch |
| S4-ST02 | F06-02b | [F06-02b] Complete reliable message dispatch | C | 2 | Stretch |
| S4-ST03 | F07-02a.2 | [F07-02a.2] Complete secure Job specification builder | D | 1 | Stretch |
| S4-ST04 | F06-03 | [F06-03] Implement submission state endpoint | B/C | 1.5 | Stretch |
| S4-ST05 | F08-01 | [F08-01] Implement submission history endpoint | B/C | 3 | Stretch |

## Committed issues

---

### S4-01: [SPEC-F03] Approve problem details specification

**Label:** `type:feature`  
**Responsible pair:** A  
**Estimate:** 1.5 PD  
**Commitment:** Committed

#### Objective

Define published-only problem details, including statement, public examples, starter template, errors and visibility.

#### Dependencies and readiness

CON-04, SPEC-F02, existing editor specification. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: CON-04, SPEC-F02, existing editor specification. Define the published-only details response, statement, examples, starter template, errors and visibility rules. Agree the required data-model and API extensions with B and C. Deliver an approved specification with observable acceptance criteria and cross-pair approval. No implementation in this item.

#### Deliverables

Approved SPEC-F03; agreed API and data-model extension requirements.

#### Acceptance criteria

- [ ] AC-01: Published, draft and missing problem behaviour is specified.
- [ ] AC-02: Public response fields and hidden-content exclusions are explicit.
- [ ] AC-03: Starter-template behaviour is consistent with SPEC-F04.
- [ ] AC-04: B and C agree required contract extensions.
- [ ] AC-05: Observable acceptance criteria and independent approval are recorded.

#### Testing and verification

Review requirement traceability and positive, negative and visibility scenarios.

#### Out of scope

Implementation, migrations and endpoint code.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-02: [F01-03] Implement sign-in and sign-out UI

**Label:** `type:feature`  
**Responsible pair:** A  
**Estimate:** 1.5 PD  
**Commitment:** Committed

#### Objective

Integrate the agreed Auth0 flow and authenticated profile into React.

#### Dependencies and readiness

approved SPEC-F01, F01-01, INF-08, agreed identity flow. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F01, F01-01, INF-08, agreed identity flow. Integrate Auth0 sign-in/sign-out and authenticated profile handling; cover loading, failure and signed-out states. Do not treat frontend role checks as server authorisation. Deliver tested React integration without embedded secrets.

#### Deliverables

Working authentication UI and automated tests.

#### Acceptance criteria

- [ ] AC-01: Sign-in and sign-out follow the agreed identity flow.
- [ ] AC-02: Authenticated profile is retrieved through F01-01.
- [ ] AC-03: Loading, failure and signed-out states are handled.
- [ ] AC-04: No embedded secrets.
- [ ] AC-05: Client-side role checks do not replace server authorisation.

#### Testing and verification

Test successful authentication flow using appropriate fixtures, profile failure and sign-out; verify integration with the agreed development identity setup.

#### Out of scope

New identity provider, role administration and server authorisation changes.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-03: [F02-03] Implement problem catalogue UI

**Label:** `type:feature`  
**Responsible pair:** A  
**Estimate:** 1.5 PD  
**Commitment:** Committed

#### Objective

Build catalogue listing, search, pagination and empty/error states using the agreed API.

#### Dependencies and readiness

approved SPEC-F02, agreed OpenAPI extension, F02-02 for final integration. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F02, agreed OpenAPI extension, F02-02 for final integration. Implement published catalogue, search, pagination and empty/error states according to the approved specification. Display solved state as `unknown` until F02-04. Use contract-based fixtures while the endpoint is being implemented. Verify real API integration before closure.

#### Deliverables

React catalogue integrated with F02-02.

#### Acceptance criteria

- [ ] AC-01: Only API-provided published entries are displayed.
- [ ] AC-02: Search and pagination follow approved SPEC-F02.
- [ ] AC-03: Empty, no-match and error states are handled.
- [ ] AC-04: Solved state is unknown until F02-04.
- [ ] AC-05: Real API integration is verified.

#### Testing and verification

Component tests with contract fixtures; integration test against the real catalogue endpoint.

#### Out of scope

Solved-state calculation, difficulty filters and problem administration.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-04: [F03-02] Implement problem details UI and editor integration

**Label:** `type:feature`  
**Responsible pair:** A  
**Estimate:** 1.5 PD  
**Commitment:** Committed

#### Objective

Display statement and public examples; connect existing Monaco editor and starter template.

#### Dependencies and readiness

approved SPEC-F03, agreed API contract, F03-01, F04-01. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F03, agreed API contract, F03-01, F04-01. Display statement and public examples, integrate the existing Monaco editor and starter template, handle missing/unavailable problems. No hidden assets or code execution. Verify the catalogue-to-details-to-editor journey.

#### Deliverables

Integrated catalogue-to-details-to-editor journey.

#### Acceptance criteria

- [ ] AC-01: Published problem details render according to SPEC-F03.
- [ ] AC-02: Public examples and starter template are displayed correctly.
- [ ] AC-03: Missing/unavailable problems are handled.
- [ ] AC-04: Existing editor behaviour is preserved.
- [ ] AC-05: Hidden assets are never displayed.
- [ ] AC-06: Real endpoint integration is verified.

#### Testing and verification

Component tests for valid, missing and unavailable details and template handling; integrated navigation test.

#### Out of scope

Code execution, submission action and hidden test display.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-05: [F01-02b] Complete endpoint-level authorisation

**Label:** `type:feature`  
**Responsible pair:** B  
**Estimate:** 2 PD  
**Commitment:** Committed

#### Objective

Apply existing role middleware and explicit public route allow-list to applicable endpoints.

#### Dependencies and readiness

F01-02a, approved SPEC-F01, F01-01, agreed role model. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F01-02a, approved SPEC-F01, F01-01, agreed role model. Apply existing middleware to the applicable endpoints; explicitly allow-list public routes; enforce authenticated and administrator-only access where relevant. Verify 401/403 behaviour, default denial and PostgreSQL role authority. Future endpoints must apply the same policy when introduced.

#### Deliverables

Endpoint access policy and regression tests.

#### Acceptance criteria

- [ ] AC-01: Public routes are explicitly allow-listed.
- [ ] AC-02: Protected routes reject unauthenticated callers with 401.
- [ ] AC-03: Insufficient roles receive 403 where applicable.
- [ ] AC-04: PostgreSQL remains authoritative for roles.
- [ ] AC-05: Default denial is enforced.
- [ ] AC-06: Newly introduced endpoints follow the same policy.

#### Testing and verification

Test anonymous, learner and administrator access and denied access; verify role authority and middleware integration.

#### Out of scope

Role administration, new identity provider and unrelated endpoint implementation.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-06: [F02-02] Implement catalogue list endpoint

**Label:** `type:feature`  
**Responsible pair:** B  
**Estimate:** 3 PD  
**Commitment:** Committed

#### Objective

Implement approved listing, ordering, keyset pagination, title search, caching and error handling.

#### Dependencies and readiness

approved SPEC-F02, F02-01, agreed CON-03 extension. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F02, F02-01, agreed CON-03 extension. Implement published-only listing, ordering, keyset pagination, title search, caching and error handling as required by the approved specification. Return `unknown` solved state. Extend OpenAPI and test real PostgreSQL integration, including exclusion of drafts. Re-estimate if the approved search/cache requirements exceed the original backlog estimate.

#### Deliverables

Catalogue endpoint, OpenAPI extension and PostgreSQL integration tests.

#### Acceptance criteria

- [ ] AC-01: Only published problems are returned.
- [ ] AC-02: Ordering and keyset pagination follow approved SPEC-F02.
- [ ] AC-03: Title search and caching follow approved requirements.
- [ ] AC-04: Solved state is unknown.
- [ ] AC-05: Invalid parameters and storage failures follow the agreed contract.
- [ ] AC-06: Drafts and hidden content are excluded.
- [ ] AC-07: OpenAPI validation passes.

#### Testing and verification

Real PostgreSQL tests for published/draft records, ordering, pagination, search, empty results and failures; contract validation.

#### Out of scope

Solved-state calculation, catalogue UI and unapproved search/cache mechanisms.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-07: [F03-01] Implement problem details endpoint

**Label:** `type:feature`  
**Responsible pair:** B  
**Estimate:** 4 PD  
**Commitment:** Committed

#### Objective

Retrieve published problem details, public examples and starter template; coordinate schema changes with migration owner.

#### Dependencies and readiness

approved SPEC-F03, CON-04, agreed problem-details data-model extension and OpenAPI contract. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F03, CON-04, agreed problem-details data-model extension and OpenAPI contract. Implement public details retrieval, examples and starter template without exposing hidden tests or reference solutions. Include required schema/data-access changes within this estimate only if agreed with the migration owner; otherwise replan explicitly. Test published/draft/missing cases and contract compliance.

#### Deliverables

Details endpoint, agreed data-access changes, OpenAPI extension and tests.

#### Acceptance criteria

- [ ] AC-01: Published details conform to approved SPEC-F03.
- [ ] AC-02: Draft and missing problems follow agreed error semantics.
- [ ] AC-03: Hidden tests and reference solutions are excluded.
- [ ] AC-04: Required schema changes are agreed before implementation.
- [ ] AC-05: OpenAPI contract is validated.
- [ ] AC-06: Database integration is verified.

#### Testing and verification

Real PostgreSQL tests for published, draft and missing cases; visibility and response contract tests.

#### Out of scope

Administration, code execution and unagreed migrations.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-08: [CON-05b] Agree submission data-model slice

**Label:** `type:contract`  
**Responsible pair:** C  
**Estimate:** 2 PD  
**Commitment:** Committed

#### Objective

Agree submission fields, foreign keys, source limits, state/verdict invariants, ownership, attempt fencing and applicable result/dispatch requirements.

#### Dependencies and readiness

CON-01, CON-02, existing CON-05 slice, approved SPEC-F06. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: CON-01, CON-02, existing CON-05 slice, approved SPEC-F06. Agree submission fields, foreign keys, source limits, state/verdict invariants, ownership, attempt fencing and applicable result/dispatch requirements. Record dependent-pair agreement and resolve blocking questions. Coordinate problem-details schema ownership with B. No blanket approval of the remaining preliminary CON-05 sections.

#### Deliverables

Agreed CON-05b slice with blocking questions resolved and dependent-pair agreement recorded.

#### Acceptance criteria

- [ ] AC-01: Fields and constraints are traceable to approved contracts.
- [ ] AC-02: Ownership and foreign keys are defined.
- [ ] AC-03: State/verdict invariants and attempt fencing are specified.
- [ ] AC-04: Applicable dispatch/result requirements are recorded.
- [ ] AC-05: Migration ownership is coordinated with B.
- [ ] AC-06: Dependent pairs agree the slice.
- [ ] AC-07: Remaining preliminary sections are not blanket-approved.

#### Testing and verification

Review schema examples, invalid state combinations, ownership and concurrent-write scenarios against CON-01 and CON-02.

#### Out of scope

Implementation and approval of unrelated CON-05 sections.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

Completion of this slice does not approve or complete the entire parent contract or backlog item.


---

### S4-09: [F06-01] Implement submission creation endpoint

**Label:** `type:feature`  
**Responsible pair:** C  
**Estimate:** 4 PD  
**Commitment:** Committed

#### Objective

Implement agreed migrations and data access, authenticated creation and published-problem validation.

#### Dependencies and readiness

approved SPEC-F06, F01-02, CON-01, agreed CON-05b and OpenAPI extension. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F06, F01-02, CON-01, agreed CON-05b and OpenAPI extension. Implement necessary submission migrations/data access, authenticated creation, published-problem validation and persisted QUEUED state. Return submission ID and state; verify invalid inputs, access boundaries and database failure behaviour. Follow the agreed dispatch consistency design if it affects the transaction. No claim that a persisted submission has been evaluated.

#### Deliverables

Persisted QUEUED submission and API response containing ID and state.

#### Acceptance criteria

- [ ] AC-01: Only authorised callers can create submissions.
- [ ] AC-02: Ownership derives from authenticated identity.
- [ ] AC-03: Input and published-problem validation follow approved SPEC-F06.
- [ ] AC-04: Submission is persisted in QUEUED state.
- [ ] AC-05: Response contains agreed ID and state.
- [ ] AC-06: Database failures follow agreed error semantics.
- [ ] AC-07: Transaction design respects DEC-12 where applicable.

#### Testing and verification

Real PostgreSQL migration and persistence tests; invalid inputs, unauthorised access, draft/missing problem and database failure tests; OpenAPI validation.

#### Out of scope

Browser Submit action, actual evaluation, verdict generation and full dispatch implementation.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-10: [F06-02a] Implement initial RabbitMQ dispatch integration

**Label:** `type:feature`  
**Responsible pair:** C  
**Estimate:** 2 PD  
**Commitment:** Committed

#### Objective

Implement initial Watermill publisher using CON-02 and approved DEC-12 with trusted fixtures.

#### Dependencies and readiness

F06-01, CON-02, SPK-03, approved DEC-04 and DEC-12. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F06-01, CON-02, SPK-03, approved DEC-04 and DEC-12. Implement the initial Watermill publisher integration against the agreed message contract, using trusted integration fixtures. Verify message format, successful publication and error handling. The full reliable dispatch guarantee is deferred to F06-02b; do not expose an incomplete delivery path as production-ready. Final split must follow DEC-12, without introducing an inconsistent database/publish design.

#### Deliverables

Controlled publisher integration and message-contract tests.

#### Acceptance criteria

- [ ] AC-01: Publisher conforms to CON-02.
- [ ] AC-02: Successful publication is demonstrated.
- [ ] AC-03: Publication failures are handled according to the agreed first slice.
- [ ] AC-04: Implementation respects DEC-12 without introducing inconsistent database/publish design.
- [ ] AC-05: Remaining reliability requirements are documented.
- [ ] AC-06: Incomplete path is not exposed as production-ready.

#### Testing and verification

Trusted RabbitMQ integration fixtures for successful publication, message format and publication failure.

#### Out of scope

Full reliable dispatch, judge consumer and exactly-once processing claims.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

Completion of this slice does not approve or complete the entire parent contract or backlog item.


---

### S4-11: [SPEC-F07] Approve automated judge specification

**Label:** `type:feature`  
**Responsible pair:** D  
**Estimate:** 4 PD  
**Commitment:** Committed

#### Objective

Specify lifecycle, isolation, limits, visibility, failure classification, retry/idempotency and security acceptance criteria.

#### Dependencies and readiness

CON-01, CON-02, CON-04, SPK-01, SPK-05, SPK-06 evidence and applicable approved decisions. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: CON-01, CON-02, CON-04, SPK-01, SPK-05, SPK-06 evidence and applicable approved decisions. Specify lifecycle, isolation, resource limits, test visibility, failure classification, retry/idempotency and security acceptance criteria. Record unresolved risks and obtain independent approval. No untrusted code execution.

#### Deliverables

Approved SPEC-F07 with evidence and residual risks recorded.

#### Acceptance criteria

- [ ] AC-01: Lifecycle aligns with CON-01 and CON-02.
- [ ] AC-02: Test visibility aligns with CON-04.
- [ ] AC-03: Isolation and resource limits reference approved decisions and spike evidence.
- [ ] AC-04: Failure classification and retry/idempotency semantics are explicit.
- [ ] AC-05: Security acceptance criteria are observable.
- [ ] AC-06: Unresolved risks are recorded.
- [ ] AC-07: Independent approval is obtained.

#### Testing and verification

Review traceability to SPK-01, SPK-05, SPK-06 and security requirements; review failure and adversarial acceptance scenarios.

#### Out of scope

Executing untrusted code and implementing judge runtime.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.


---

### S4-12: [F07-02a.1] Implement secure Job specification builder first slice

**Label:** `type:feature`  
**Responsible pair:** D  
**Estimate:** 3 PD  
**Commitment:** Committed

#### Objective

Build the agreed Kubernetes Job structure and mandatory container security/resource settings in pure Go.

#### Dependencies and readiness

approved SPEC-F07, DEC-02 and DEC-08, applicable mentor security approval. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F07, DEC-02 and DEC-08, applicable mentor security approval. Implement a pure Go builder for the agreed Kubernetes Job structure and mandatory container security/resource settings, with unit tests and explicit validation of required configuration. Network isolation must be represented through the approved mechanism, not assumed from the Job object alone. Document remaining builder requirements for F07-02a.2. No cluster execution or claim of verified isolation. If security decisions are not approved, do not implement against an assumed mechanism; replan the allocation.

#### Deliverables

Unit-tested first builder slice and documented remaining requirements.

#### Acceptance criteria

- [ ] AC-01: SPEC-F07 and execution/isolation decisions are approved before implementation.
- [ ] AC-02: Builder emits agreed Job structure and mandatory security/resource settings within the defined slice.
- [ ] AC-03: Required configuration is validated.
- [ ] AC-04: Network isolation is represented through the approved mechanism.
- [ ] AC-05: Unit tests require no cluster.
- [ ] AC-06: Remaining parent requirements are documented.
- [ ] AC-07: No verified-isolation claim is made.

#### Testing and verification

Unit tests for generated Job fields, required configuration and security/resource settings; review against approved isolation design.

#### Out of scope

Cluster execution, Job lifecycle, adversarial isolation tests and completion of the parent item.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

Completion of this slice does not approve or complete the entire parent contract or backlog item.


## Stretch issues (optional, not committed)

---

### S4-ST01: [F04-02] Implement active-session preservation

**Label:** `type:feature`  
**Responsible pair:** A  
**Estimate:** 1.5 PD  
**Commitment:** Stretch

#### Objective

Preserve editor work within approved DEC-13 active-session scope.

#### Dependencies and readiness

F04-01, approved DEC-13. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F04-01, approved DEC-13. Preserve current editor work within the agreed active-session scope; test navigation, restoration and session boundaries. No unapproved cross-device persistence.

#### Deliverables

Tested editor session restoration.

#### Acceptance criteria

- [ ] AC-01: Current work is preserved according to DEC-13.
- [ ] AC-02: Navigation and restoration behave as specified.
- [ ] AC-03: Session boundaries are respected.
- [ ] AC-04: No unapproved cross-device persistence is introduced.

#### Testing and verification

Test navigation, restoration and session boundaries.

#### Out of scope

Cross-device persistence and unapproved storage mechanisms.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

#### Activation conditions

Mentor approval, confirmed remaining pair capacity, completion of assigned committed work, satisfied dependencies and sufficient review/integration capacity are required. Leave unactivated work in the product backlog.


---

### S4-ST02: [F06-02b] Complete reliable message dispatch

**Label:** `type:feature`  
**Responsible pair:** C  
**Estimate:** 2 PD  
**Commitment:** Stretch

#### Objective

Complete DEC-12 consistency mechanism, failure recovery and retry behaviour.

#### Dependencies and readiness

F06-02a, F06-01, DEC-12. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F06-02a, F06-01, DEC-12. Complete the agreed consistency mechanism, failure recovery and retry behaviour. Verify database/publisher failure cases and duplicate-delivery handling at the dispatch boundary. Do not claim exactly-once processing or completion of F07-06.

#### Deliverables

Completed dispatch implementation and reliability evidence.

#### Acceptance criteria

- [ ] AC-01: Agreed database/publish consistency mechanism is complete.
- [ ] AC-02: Database and publisher failures follow approved recovery rules.
- [ ] AC-03: Retry behaviour is verified.
- [ ] AC-04: Duplicate delivery is handled at the dispatch boundary as agreed.
- [ ] AC-05: No exactly-once or F07-06 completion claim is made.

#### Testing and verification

Integration tests for database/publisher failures, recovery, retries and duplicate delivery at the dispatch boundary.

#### Out of scope

Judge consumer idempotency and F07-06 implementation.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

#### Activation conditions

Mentor approval, confirmed remaining pair capacity, completion of assigned committed work, satisfied dependencies and sufficient review/integration capacity are required. Leave unactivated work in the product backlog.


---

### S4-ST03: [F07-02a.2] Complete secure Job specification builder

**Label:** `type:feature`  
**Responsible pair:** D  
**Estimate:** 1 PD  
**Commitment:** Stretch

#### Objective

Complete remaining requirements recorded by F07-02a.1.

#### Dependencies and readiness

F07-02a.1, approved SPEC-F07 and isolation decisions. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F07-02a.1, approved SPEC-F07 and isolation decisions. Complete the remaining builder requirements, negative configuration tests and review evidence. Close parent F07-02a only when all original acceptance criteria are met. Cluster lifecycle and adversarial isolation tests remain separate backlog items.

#### Deliverables

Complete parent builder and negative configuration tests.

#### Acceptance criteria

- [ ] AC-01: All remaining approved builder requirements are implemented.
- [ ] AC-02: Invalid configuration is rejected as specified.
- [ ] AC-03: Unit tests and review evidence cover the full parent scope.
- [ ] AC-04: Parent F07-02a closes only after all original criteria are met.

#### Testing and verification

Run complete builder unit suite and negative configuration tests; review against approved SPEC-F07 and isolation decisions.

#### Out of scope

Cluster lifecycle and adversarial isolation verification.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

#### Activation conditions

Mentor approval, confirmed remaining pair capacity, completion of assigned committed work, satisfied dependencies and sufficient review/integration capacity are required. Leave unactivated work in the product backlog.


---

### S4-ST04: [F06-03] Implement submission state endpoint

**Label:** `type:feature`  
**Responsible pair:** B/C  
**Estimate:** 1.5 PD  
**Commitment:** Stretch

#### Objective

Return current submission state to its authorised owner.

#### Dependencies and readiness

F06-01, agreed OpenAPI extension and access policy. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: F06-01, agreed OpenAPI extension and access policy. Return the current submission state to its authorised owner, with correct missing/forbidden behaviour and no hidden data. Test ownership and state representation.

#### Deliverables

State endpoint, OpenAPI extension and ownership tests.

#### Acceptance criteria

- [ ] AC-01: Authorised owner receives agreed state representation.
- [ ] AC-02: Missing and forbidden cases follow agreed policy.
- [ ] AC-03: Other users cannot access submission state.
- [ ] AC-04: Hidden data is excluded.
- [ ] AC-05: OpenAPI validation passes.

#### Testing and verification

Test owner/non-owner access, missing records and state representation.

#### Out of scope

Polling UI, judge execution and verdict generation.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

#### Activation conditions

Mentor approval, confirmed remaining pair capacity, completion of assigned committed work, satisfied dependencies and sufficient review/integration capacity are required. Leave unactivated work in the product backlog.


---

### S4-ST05: [F08-01] Implement submission history endpoint

**Label:** `type:feature`  
**Responsible pair:** B/C  
**Estimate:** 3 PD  
**Commitment:** Stretch

#### Objective

Return only caller-owned submissions with timestamps, states and available verdicts.

#### Dependencies and readiness

approved SPEC-F08, F06-01, CON-01, F01-02 and agreed OpenAPI extension. Applicable specification approvals and dependent-pair contract agreements must be recorded before dependent implementation.

#### Scope

Dependencies: approved SPEC-F08, F06-01, CON-01, F01-02 and agreed OpenAPI extension. Return only the caller's submissions with timestamps, states and available verdicts. Do not fabricate verdicts before evaluation. Test ownership isolation and approved history query behaviour.

#### Deliverables

History endpoint, OpenAPI extension and integration tests.

#### Acceptance criteria

- [ ] AC-01: Only caller-owned submissions are returned.
- [ ] AC-02: Timestamps and states follow approved SPEC-F08 and CON-01.
- [ ] AC-03: Verdicts are included only when available.
- [ ] AC-04: Approved history query behaviour is implemented.
- [ ] AC-05: Ownership isolation is verified.
- [ ] AC-06: OpenAPI validation passes.

#### Testing and verification

Real database tests for multiple owners, empty history, available/unavailable verdicts and approved query behaviour.

#### Out of scope

History UI and verdict generation.

#### Definition of Done

- [ ] All issue-specific acceptance criteria are met and evidence is recorded in the PR.
- [ ] Applicable specifications and contracts are approved or agreed; any changed specification receives renewed review.
- [ ] Applicable tests and CI checks pass.
- [ ] At least one reviewer from a different pair approves the PR.
- [ ] Changes are merged to `main`; close only the completed issue scope.

#### Activation conditions

Mentor approval, confirmed remaining pair capacity, completion of assigned committed work, satisfied dependencies and sufficient review/integration capacity are required. Leave unactivated work in the product backlog.


## Planning controls

Pair A: 6 PD; Pair B: 9 PD; Pair C: 8 PD; Pair D: 7 PD. Pair B has limited review headroom. Rebalance or replan explicitly if necessary. Stretch estimates are not additional commitments. Prioritise reliable dispatch and builder completion when eligible. Do not double-count partial parent items in later sprints. Friday demos are not merge gates. Use existing type labels only. No untrusted code execution is authorised by this manifest.

References: `sprint4_planning.md`, `docs/product/product-backlog.md`, `docs/sdd-workflow.md`.
