# SPEC-14: Schema registry, database fixtures, CDC and storage dependencies

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M2 schema/M6 state  
**Prerequisites:** SPEC-03, SPEC-06, SPEC-07  
**PRD traceability:** SIM-02, SIM-03, REP-02; §§3,7,11

## Problem Statement

Event schemas and hidden dependency state are not reliably recoverable from captured request/response data alone.

## Solution

Provide approved schema resolution, explicit seed/reset/state verification, real disposable dependency backends and scoped CDC capture with clear limitations.

## User Stories

1. As a developer, I want versioned protobuf, Avro and JSON schemas, so that recorded messages can be decoded reproducibly.
2. As a reviewer, I want schema compatibility evidence, so that consumer breaking changes are detected.
3. As a security engineer, I want schema-aware tokenization, so that binary data can be safely sanitized.
4. As a QE engineer, I want explicit synthetic database fixtures, so that tests have known initial state.
5. As a tester, I want isolated reset between runs, so that baseline and candidate start equivalently.
6. As a developer, I want PostgreSQL protocol subset mocking, so that simple SQL dependencies can run locally.
7. As a developer, I want Redis command subset mocking, so that cache interactions can be tested.
8. As a tester, I want real database fixture fallback, so that transactions and constraints are tested accurately.
9. As a QE engineer, I want state invariants after replay, so that side effects can be verified.
10. As an operator, I want scoped CDC ingestion, so that state changes can enrich scenarios without treating CDC as a snapshot.
11. As a developer, I want object storage fixtures, so that file-backed dependencies can be reproduced safely.

## Implementation Decisions

- Resolve explicitly approved schema registry IDs/versions and descriptor digests; cache safe schemas locally with provenance. Registry credentials supplied at runtime; no automatic network fetch from untrusted payload URL.
- Schema compatibility checks use protocol-specific rules and reviewed policy; tag inferred schemas separately from authoritative schemas.
- StateProvider lifecycle prepare, seed, reset, verify, cleanup. Fixture declares backend, version, digest, ownership and safe credentials reference; do not seed production.
- Use real PostgreSQL/Redis containers for complex queries, transactions, locks, TTL and constraints. Initial protocol mocks limited to documented common operations; unsupported command fails strict.
- Use pgx/pgproto3 and go-redis candidates; capture SQL bind values only when policy can safely redact; schema-aware handling of result rows/errors.
- CDC (e.g. Debezium connector) later consumes approved topics, retains operation and ordering evidence, redacts before persistence. No assumption of initial full state, exactly-once or transaction completeness.
- Object storage driver captures approved operations and content digests; isolated bucket/prefix and synthetic fixtures. No indiscriminate filesystem capture.
- Extensions MySQL, MongoDB, DynamoDB, Firestore, Blob storage via same lifecycle only after conformance; feature flag safe fingerprints as scenario context, never secret values.

- M2 deliver schema resolve subset only (JSON schema + approved Protobuf descriptor sets + one approved Avro registry format); pin schemas by digest and distinguish writer/reader versions; registry endpoint allowlist, no automatic fetch from payload URL. Unknown schema cannot pass semantic assertion.
- M6 database fixture milestone starts with real PostgreSQL/Redis; explicit fixture DDL/data, synthetic secrets and reset lifecycle. Protocol fake is separate qualified subset; no SQL parsing assumption for all dialects, transactions or state from capture alone.
- CDC requires source position, connector identity, transaction metadata where available and gap flags; do not reconstruct initial state absent a consistent snapshot/offset boundary. Capture feature flag/config safe fingerprint only.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Public fixture lifecycle with actual PostgreSQL/Redis: seed, run app, verify observable state, reset and repeat; compare normalized state.
- **T02** — Try wrong database/project or unowned cleanup; reject and trap shows no mutations.
- **T03** — Replay transaction/TTL behaviour on real backend; unsupported fake operation fails explicitly.
- **T04** — Process Avro/Protobuf messages with known and unknown descriptor; validate redaction and compatibility diagnostics.
- **T05** — CDC fixture receives duplicate, gap and schema change; report evidence precisely and cannot claim complete initial state.
- **T06** — Object fixture put/get with digest and isolated prefix; no external source bucket access.
- **T07** — Prior art: Testcontainers-go, protocol fixtures, schema registry compatibility tests, Debezium reference envelopes.

- **T08** — Resolve writer and reader schemas with same ID from different registries; avoid collision and detect incompatible types. Unknown schema and oversized descriptor rejected safely.
- **T09** — Seed PostgreSQL/Redis twice, test rollback/TTL and cleanup failure, verify no source DB mutation and strict state assertion evidence.
- **T10** — Simulate CDC snapshot boundary/gap; full state assertion inconclusive without complete verified baseline.

## Out of Scope

- Full database server or distributed transaction emulation, cloning production DB, complete CDC reconstruction, arbitrary filesystem snapshot.

## Further Notes

Split schema resolver foundational delivery from full state backend in M6. ADR: registry support and fixture export privacy policy.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
