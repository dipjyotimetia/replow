# SPEC-03: Portable behaviour recording and snapshot storage

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M1  
**Prerequisites:** SPEC-01, SPEC-02  
**PRD traceability:** REC-01, REC-02; §§5–6

## Problem Statement

Traffic files alone omit capture provenance, missing evidence, protocol semantics and safe portability.

## Solution

Provide an immutable, versioned recording format with event envelopes, typed links, payload digests, capture health and atomic snapshot publication.

## User Stories

1. As a developer, I want a portable snapshot, so that I can reproduce a scenario on another machine.
2. As a reviewer, I want capture completeness and redaction provenance, so that I can decide whether evidence is trustworthy.
3. As an integrator, I want a stable public schema, so that external tools can read the recording.
4. As an operator, I want atomic snapshot publishing, so that a crash cannot expose a corrupt finished recording.
5. As a developer, I want binary payload support when approved, so that non-JSON APIs can be tested.
6. As a maintainer, I want schema migration rules, so that old recordings remain usable.
7. As an operator, I want bounded local storage, so that long capture cannot exhaust disk.
8. As a CI engineer, I want checksum validation, so that tampered fixtures cannot silently pass.
9. As a platform engineer, I want object store support, so that serverless instances can share durable recordings.
10. As a dataset owner, I want retention-aware deletion, so that unneeded content is removed safely.

## Implementation Decisions

- A recording is immutable observed events plus manifest, coverage and provenance; a scenario is separate mutable selection/assertions; environment profile is separate mapping and credentials reference.
- Event envelope includes ID, version, source/service/revision, provider, protocol, operation/phase, direction, wall/monotonic time and clock domain, typed attributes, trace refs, redaction policy, completeness and payload reference.
- Typed links include request-response, publish-deliver, happens-before, parent, retry-of and derived-from; evidence and confidence required; dangling links explicitly marked.
- Use exact-byte SHA-256 JSON manifest, NDJSON event segments and uncompressed sanitized payloads for v0.1. Optional compression is a later versioned capability.
- Local files with optional rebuildable index; commit only after all referenced segments and checksums exist. Cloud backend uses conditional immutable writes and manifest last; retry safely.
- Mark dropped, truncated, unknown, sampled and partial evidence at event/session/recording level. Never silently coerce partial data into complete.
- Reject unsupported major schema versions; preserve compatible unknown optional fields; migrations create derived snapshot with parent digest.
- No raw payloads, credentials, private keys or secret environment mappings in manifests. Imports use same policy boundary as live capture.
- Object store implementation deferred except minimal Cloud Run smoke; local M1 requires no SQLite.

- Adopt CONTRACTS.md as normative v0.1 compatibility contract: content-addressed immutable manifest, exact byte hashing, sanitized NDJSON event segment, opaque payload blobs; nonessential SQLite index is deferred until query need. Local snapshot is portable with only manifest/segments/blobs.
- Publish via durable staged writes, file fsync and atomic rename on same filesystem, then directory fsync on supported filesystems; lock by recording commit and never trust unverified index. Cloud conditional create and manifest-last, with scoped object names and generation checks.
- Use explicit coverage window and status per required interaction; sampled-out or unknown events cannot imply absence. Distinguish redacted-but-usable fields versus unavailable fields. Verify reference paths/digests, event ID uniqueness and link endpoints on import.
- For reliable broker ingestion use a durable sanitized receipt journal keyed by source identity, before committing offsets or acking; snapshot seal consumes journal without losing receipts on crash. Do not acknowledge raw or rejected payloads as successful evidence; explicit metadata-only acceptance is permitted by policy.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Snapshot import/export seam: round-trip JSON and binary safe fixtures; compare canonical content digests and provenance.
- **T02** — Crash before and after manifest commit; only fully valid published snapshots visible; recover or clean staged data.
- **T03** — Corrupt segment, missing reference, path traversal archive and decompression bomb; fail closed with safe errors.
- **T04** — Import newer incompatible major version and compatible optional field; reject first, preserve second.
- **T05** — Generate dropped/truncated events; inspect shows partial coverage and required evidence unavailable.
- **T06** — Rebuild SQLite index from manifest and compare query results.
- **T07** — Object-store contract: concurrent commits with same digest and network retry do not expose incomplete manifests.
- **T08** — Prior art: content-addressed stores, JSON Schema compatibility tests, filesystem fault injection.

- **T09** — Mutate one byte of serialized event or blob; inspect rejects digest before replay. Import snapshot with duplicate ID, invalid link or symlink escape; no visible recording.
- **T10** — Kill writer between file sync, manifest publish and durable ack; restart and recover committed evidence without duplicate source record.
- **T11** — Export then import portable snapshot without index; exact manifest digest remains on validated unchanged data, sanitized derivation receives new digest.

## Out of Scope

- Graph database, raw PCAP archival, full application memory or database snapshot.
- Universal encrypted payload decoding.

## Further Notes

Open decisions: schema encoding, compression limits, SQLite driver, object store conformance and migration policy. Publish sample fixtures and schema compatibility matrix.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
