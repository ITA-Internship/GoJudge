# GoJudge — Sprint 4 Planning

**Status:** Proposed for mentor approval  
**Period:** 14–29 December 2026  
**Sprint goal:** From Working Components to an Integrated Learner Journey and Judge Foundation

## 1. Planning baseline

All Sprint 3 committed and stretch tasks are considered completed, as confirmed by the mentor. Outstanding merges are scheduled for 14 December. No Sprint 3 work is carried over. Integration into `main`, green CI and recorded specification/contract approvals remain start-of-sprint gates, not new implementation tasks.

The baseline includes CON-04, INF-08, F04-01, F01-01, the Sprint 3 CON-05 slice, INF-05, SPEC-F02, F02-01, INF-12a, TST-01, CON-03a, INF-06 and F01-02a. Partial backlog items remain partial: CON-03a does not complete the entire OpenAPI contract; F01-02a does not complete endpoint-level authorisation.

| Capacity measure | Value |
|---|---:|
| Interns / pairs | 8 / 4 |
| Working days | 10 |
| Gross capacity | 40 PD |
| Maximum committed task workload | 30 PD |
| Organisational, review and integration allowance | 10 PD |

Holidays: 24–27 December. Working dates: 14–18, 21–23 and 28–29 December. Pair membership is assigned by the mentor. PD means pair-days; estimates are planning estimates, not measured effort.

## 2. Sprint objectives

- Integrate authentication, public catalogue, problem details and the existing Go editor.
- Complete endpoint-level access control for the Sprint 4 API surface.
- Persist authenticated submissions and establish the first dispatch integration.
- Approve the automated judge specification and implement a bounded, testable first slice of the secure Job builder.
- Preserve the SDD approval gates and security boundaries.

## 3. Committed backlog

| Sprint ID | Backlog ID | Task | Pair | PD |
|---|---|---|---|---:|
| S4-01 | SPEC-F03 | Approve problem details specification | A | 1.5 |
| S4-02 | F01-03 | Sign-in / sign-out UI | A | 1.5 |
| S4-03 | F02-03 | Catalogue UI | A | 1.5 |
| S4-04 | F03-02 | Problem details UI and editor integration | A | 1.5 |
| S4-05 | F01-02b | Complete endpoint-level authorisation | B | 2 |
| S4-06 | F02-02 | Catalogue list endpoint | B | 3 |
| S4-07 | F03-01 | Problem details endpoint | B | 4 |
| S4-08 | CON-05b | Agree submission data-model slice | C | 2 |
| S4-09 | F06-01 | Submission creation endpoint | C | 4 |
| S4-10 | F06-02a | Initial RabbitMQ dispatch integration | C | 2 |
| S4-11 | SPEC-F07 | Approve automated judge specification | D | 4 |
| S4-12 | F07-02a.1 | Secure Job specification builder, first slice | D | 3 |
| | | **Total** | | **30** |

| Pair | Workstream | Committed PD | Gross headroom |
|---|---|---:|---:|
| A | Learner frontend and problem specification | 6 | 4 |
| B | Problem API and access control | 9 | 1 |
| C | Submission pipeline | 8 | 2 |
| D | Automated judge foundation | 7 | 3 |
| | **Total** | **30** | **10** |

Pair B has limited review headroom. The mentor should redistribute review duties and, if necessary, an independently deliverable API slice before commitment. Gross headroom is not automatically available for stretch work.

## 4. Committed task descriptions

### S4-01 — SPEC-F03: Problem details specification (A, 1.5 PD)

Dependencies: CON-04, SPEC-F02, existing editor specification. Define the published-only details response, statement, examples, starter template, errors and visibility rules. Agree the required data-model and API extensions with B and C. Deliver an approved specification with observable acceptance criteria and cross-pair approval. No implementation in this item.

### S4-02 — F01-03: Sign-in / sign-out UI (A, 1.5 PD)

Dependencies: approved SPEC-F01, F01-01, INF-08, agreed identity flow. Integrate Auth0 sign-in/sign-out and authenticated profile handling; cover loading, failure and signed-out states. Do not treat frontend role checks as server authorisation. Deliver tested React integration without embedded secrets.

### S4-03 — F02-03: Catalogue UI (A, 1.5 PD)

Dependencies: approved SPEC-F02, agreed OpenAPI extension, F02-02 for final integration. Implement published catalogue, search, pagination and empty/error states according to the approved specification. Display solved state as `unknown` until F02-04. Use contract-based fixtures while the endpoint is being implemented. Verify real API integration before closure.

### S4-04 — F03-02: Problem details UI (A, 1.5 PD)

Dependencies: approved SPEC-F03, agreed API contract, F03-01, F04-01. Display statement and public examples, integrate the existing Monaco editor and starter template, handle missing/unavailable problems. No hidden assets or code execution. Verify the catalogue-to-details-to-editor journey.

### S4-05 — F01-02b: Endpoint-level authorisation (B, 2 PD)

Dependencies: F01-02a, approved SPEC-F01, F01-01, agreed role model. Apply existing middleware to the applicable endpoints; explicitly allow-list public routes; enforce authenticated and administrator-only access where relevant. Verify 401/403 behaviour, default denial and PostgreSQL role authority. Future endpoints must apply the same policy when introduced.

### S4-06 — F02-02: Catalogue list endpoint (B, 3 PD)

Dependencies: approved SPEC-F02, F02-01, agreed CON-03 extension. Implement published-only listing, ordering, keyset pagination, title search, caching and error handling as required by the approved specification. Return `unknown` solved state. Extend OpenAPI and test real PostgreSQL integration, including exclusion of drafts. Re-estimate if the approved search/cache requirements exceed the original backlog estimate.

### S4-07 — F03-01: Problem details endpoint (B, 4 PD)

Dependencies: approved SPEC-F03, CON-04, agreed problem-details data-model extension and OpenAPI contract. Implement public details retrieval, examples and starter template without exposing hidden tests or reference solutions. Include required schema/data-access changes within this estimate only if agreed with the migration owner; otherwise replan explicitly. Test published/draft/missing cases and contract compliance.

### S4-08 — CON-05b: Submission data-model slice (C, 2 PD)

Dependencies: CON-01, CON-02, existing CON-05 slice, approved SPEC-F06. Agree submission fields, foreign keys, source limits, state/verdict invariants, ownership, attempt fencing and applicable result/dispatch requirements. Record dependent-pair agreement and resolve blocking questions. Coordinate problem-details schema ownership with B. No blanket approval of the remaining preliminary CON-05 sections.

### S4-09 — F06-01: Submission creation endpoint (C, 4 PD)

Dependencies: approved SPEC-F06, F01-02, CON-01, agreed CON-05b and OpenAPI extension. Implement necessary submission migrations/data access, authenticated creation, published-problem validation and persisted QUEUED state. Return submission ID and state; verify invalid inputs, access boundaries and database failure behaviour. Follow the agreed dispatch consistency design if it affects the transaction. No claim that a persisted submission has been evaluated.

### S4-10 — F06-02a: Initial RabbitMQ dispatch integration (C, 2 PD)

Dependencies: F06-01, CON-02, SPK-03, approved DEC-04 and DEC-12. Implement the initial Watermill publisher integration against the agreed message contract, using trusted integration fixtures. Verify message format, successful publication and error handling. The full reliable dispatch guarantee is deferred to F06-02b; do not expose an incomplete delivery path as production-ready. Final split must follow DEC-12, without introducing an inconsistent database/publish design.

### S4-11 — SPEC-F07: Automated judge specification (D, 4 PD)

Dependencies: CON-01, CON-02, CON-04, SPK-01, SPK-05, SPK-06 evidence and applicable approved decisions. Specify lifecycle, isolation, resource limits, test visibility, failure classification, retry/idempotency and security acceptance criteria. Record unresolved risks and obtain independent approval. No untrusted code execution.

### S4-12 — F07-02a.1: Secure Job builder, first slice (D, 3 PD)

Dependencies: approved SPEC-F07, DEC-02 and DEC-08, applicable mentor security approval. Implement a pure Go builder for the agreed Kubernetes Job structure and mandatory container security/resource settings, with unit tests and explicit validation of required configuration. Network isolation must be represented through the approved mechanism, not assumed from the Job object alone. Document remaining builder requirements for F07-02a.2. No cluster execution or claim of verified isolation. If security decisions are not approved, do not implement against an assumed mechanism; replan the allocation.

## 5. Stretch backlog (not committed)

| Stretch ID | Backlog ID | Task | Suggested pair | PD |
|---|---|---|---|---:|
| S4-ST01 | F04-02 | Active-session preservation | A | 1.5 |
| S4-ST02 | F06-02b | Complete reliable message dispatch | C | 2 |
| S4-ST03 | F07-02a.2 | Complete secure Job builder | D | 1 |
| S4-ST04 | F06-03 | Submission state endpoint | B/C | 1.5 |
| S4-ST05 | F08-01 | Submission history endpoint | B/C | 3 |
| | | **Total candidate stretch workload** | | **9** |

### S4-ST01 — F04-02: Active-session preservation (1.5 PD)

Dependencies: F04-01, approved DEC-13. Preserve current editor work within the agreed active-session scope; test navigation, restoration and session boundaries. No unapproved cross-device persistence.

### S4-ST02 — F06-02b: Complete reliable message dispatch (2 PD)

Dependencies: F06-02a, F06-01, DEC-12. Complete the agreed consistency mechanism, failure recovery and retry behaviour. Verify database/publisher failure cases and duplicate-delivery handling at the dispatch boundary. Do not claim exactly-once processing or completion of F07-06.

### S4-ST03 — F07-02a.2: Complete secure Job builder (1 PD)

Dependencies: F07-02a.1, approved SPEC-F07 and isolation decisions. Complete the remaining builder requirements, negative configuration tests and review evidence. Close parent F07-02a only when all original acceptance criteria are met. Cluster lifecycle and adversarial isolation tests remain separate backlog items.

### S4-ST04 — F06-03: Submission state endpoint (1.5 PD)

Dependencies: F06-01, agreed OpenAPI extension and access policy. Return the current submission state to its authorised owner, with correct missing/forbidden behaviour and no hidden data. Test ownership and state representation.

### S4-ST05 — F08-01: Submission history endpoint (3 PD)

Dependencies: approved SPEC-F08, F06-01, CON-01, F01-02 and agreed OpenAPI extension. Return only the caller's submissions with timestamps, states and available verdicts. Do not fabricate verdicts before evaluation. Test ownership isolation and approved history query behaviour.

### Stretch activation policy

Stretch work requires mentor approval, confirmed remaining capacity, completed committed work for the assigned pair, satisfied dependencies and sufficient review/integration capacity. Prioritise completion of reliable dispatch and the secure builder where their gates are met. Stretch estimates are a candidate pool, not an additional nine-PD commitment. No pair may exceed its available capacity. Unactivated items remain in the product backlog.

## 6. Dependency and integration gates

```mermaid
flowchart TD
    S3[Sprint 3 merges and approval records] --> A1[SPEC-F03]
    S3 --> B1[F01-02b]
    S3 --> B2[F02-02]
    B2 --> A3[F02-03]
    A1 --> B3[F03-01]
    B3 --> A4[F03-02]
    S3 --> A2[F01-03]
    S3 --> C1[CON-05b]
    C1 --> C2[F06-01]
    B1 --> C2
    C2 --> C3[F06-02a]
    DEC12[Approved DEC-12 and DEC-04] --> C3
    S3 --> D1[SPEC-F07]
    D1 --> D2[F07-02a.1]
    DEC08[Approved execution and isolation decisions] --> D2
    C3 --> ST2[F06-02b stretch]
    D2 --> ST3[F07-02a.2 stretch]
    C2 --> ST4[F06-03 / F08-01 stretch]
```

The diagram shows principal dependencies only. Each feature additionally requires its approved specification and applicable agreed contracts. Contract-based fixtures may support parallel development but cannot replace final integration evidence. OpenAPI changes must be agreed before dependent implementation and validated through the existing INF-06 CI check.

## 7. Decisions and readiness checks

| Decision | Required action |
|---|---|
| DEC-01 / DEC-02 | Verify approved evaluation and orchestration decisions against spike evidence |
| DEC-04 | Verify RabbitMQ/Watermill decision and delivery assumptions |
| DEC-07 | Confirm hosting direction; no provisioning without approval |
| DEC-08 | Approve isolation mechanism and residual risks before secure builder implementation |
| DEC-10 | Confirm sample execution isolation policy for subsequent work |
| DEC-12 | Approve database/publish consistency design before dispatch implementation |
| DEC-13 | Confirm session preservation mechanism before activating F04-02 |

Do not reopen already approved decisions. Verify actual ADRs and approval records rather than treating historical backlog statuses as current. Check SPEC-F01, F02, F04 and F06 approval records on day one. SPEC-F08 approval is required if its stretch item is activated.

## 8. Suggested execution sequence

| Dates | Focus |
|---|---|
| 14 Dec | Merge Sprint 3, rotate pairs, confirm estimates, approve blocking decisions, assign contract/migration ownership |
| 15–18 Dec | Specifications, contracts, auth UI/access control, catalogue API and frontend fixtures; Friday demo |
| 21–23 Dec | Problem details integration, submission persistence, judge builder after approval; pre-holiday integration checkpoint |
| 24–27 Dec | Holiday break |
| 28–29 Dec | Complete integration, tests, cross-pair reviews, merges and sprint exit demo |

Friday demos are not merge gates. Review and integration occur continuously. No work is assumed during holidays.

## 9. Definition of Done and sprint exit

Each committed issue must satisfy its acceptance criteria, applicable specification/contract approvals, tests, green CI, independent cross-pair review and merge to `main`. Record evidence in the PR and close the issue only when its scope is complete. Use existing `type:*` labels, not status labels. Partial tasks close only their defined slices, not their parent backlog items.

Expected sprint exit: an integrated sign-in/catalogue/details/editor journey; authenticated submission creation verified through the API; initial dispatch integration verified in a controlled environment; approved judge specification and tested first builder slice. The browser Submit action and state polling (F06-04), full reliable dispatch, actual judge execution and verdict display are not committed Sprint 4 deliverables. Do not expose learner-code execution before the required isolation approvals and security tests.

## 10. Planning assumptions and risks

- Completion of all Sprint 3 work is mentor-confirmed; pending merges and approval metadata must still be checked on 14 December.
- The 30 PD ceiling is selected from the mentor-approved increased capacity range. Actual individual availability and pair membership remain to be confirmed.
- F01-02b, CON-05b, F06-02a/b and F07-02a.1/.2 are proposed planning slices. Deduct completed slices from parent estimates; do not double-count them in future sprints.
- CON-05b is estimated at 2 PD; F06-02 and F07-02a splits preserve their original 4 PD parent estimates. Other estimates require team validation, especially expanded catalogue requirements and problem-details/submission migrations.
- Pair B's 9 PD workload is a scheduling risk. If reviews or schema work exceed the allowance, redistribute or defer scope explicitly rather than bypassing SDD gates.
- The remaining judge lifecycle, hidden assets, verdict mapping, retries, adversarial tests, staging and administration form a substantial critical path. Re-estimate remaining MVP work at sprint exit; no MVP scope reduction is implied here.

## 11. References

- [Product backlog](https://github.com/ITA-Internship/GoJudge/blob/main/docs/product/product-backlog.md)
- [Sprint 3 plan](https://github.com/ITA-Internship/GoJudge/blob/main/docs/planning/sprint-03.md)
- [SDD workflow](https://github.com/ITA-Internship/GoJudge/blob/main/docs/sdd-workflow.md)
- [CON-05](https://github.com/ITA-Internship/GoJudge/blob/main/docs/contracts/CON-05.md)
- [SPEC-F02](https://github.com/ITA-Internship/GoJudge/blob/main/specs/features/F02-problem-catalogue.md)
