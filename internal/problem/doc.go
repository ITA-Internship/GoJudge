// Package problem implements F02-01 (S3-08): problem persistence and the
// published-only catalogue query of SPEC-F02
// (specs/features/F02-problem-catalogue.md).
//
// Layers:
//
//	Repository (this package, Pair C) – feature rules: validation on create,
//	        published-only list in the FR-08 order, keyset pages (FR-09),
//	        the repository deadline and error classification (FR-13).
//	    │ uses
//	    ▼
//	Store (port, this package) – the data-access capability the repository
//	        needs. The PostgreSQL implementation comes from INF-05 (Pair D),
//	        on the problems table of CON-05 §5.8.
//
// Not in this package (SPEC-F02 §6): the HTTP endpoint, page_size
// normalisation, page-token encoding, the title search (FR-11) and the
// cache. They belong to F02-02.
//
// Open items, marked in the code:
//
//   - TODO(OQ-02): difficulty value set (no range check yet).
//   - TODO(OQ-03): problem ID type (string until UUID is confirmed).
//   - TODO(F02-02): where the title-search condition is added.
//   - BLOCKED(INF-05): PostgreSQL Store and integration tests.
//
// This package defines no database fields, constraints, indexes or
// migrations: Pair D owns them (S3-08, CON-05).
package problem
