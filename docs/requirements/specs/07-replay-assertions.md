# SPEC-07: Scenario replay, assertions and CI reports

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M1–M3  
**Prerequisites:** SPEC-03, SPEC-06, SPEC-02  
**PRD traceability:** REP-01, REP-02, CI-01; §7

## Problem Statement

A recorded request succeeding is not enough to verify a distributed transaction. Teams need reproducible evidence and clear failure classifications.

## Solution

Execute reviewed scenarios against isolated targets, with protocol driver orchestration, bounded eventual assertions and stable reports.

## User Stories

1. As a developer, I want a replay against an isolated target, so that I can reproduce behaviour safely.
2. As a QE engineer, I want response and contract assertions, so that regressions are caught.
3. As a QE engineer, I want event count and partial-order assertions, so that asynchronous flows are verified.
4. As a tester, I want bounded eventual assertions, so that slow systems do not hang tests.
5. As a developer, I want entry point selection, so that downstream events are not accidentally reinjected.
6. As a CI engineer, I want JSON and JUnit reports, so that I can integrate with pipelines.
7. As a reviewer, I want explicit inconclusive outcomes, so that missing evidence never becomes a pass.
8. As an operator, I want cancel and timeout behaviour, so that test work is bounded.
9. As a developer, I want reproducible seeds and run metadata, so that I can investigate failures.
10. As a QE engineer, I want reviewed invariants independent of recorded outputs, so that recorded defects are not treated as truth.
11. As a tester, I want negative side-effect assertions, so that unexpected duplicate payments or events are detected.

## Implementation Decisions

- Scenario references immutable snapshot digest and selects entry points, dependency boundary, assertions, variables and environment profile. Validate references, cycle-free execution dependencies and capabilities before executing.
- Replay driver lifecycle prepare, execute, observe, cleanup; local bounded scheduler first. Run IDs, seeds, build identities and policy digests included in evidence.
- Drive only selected input boundary; observe resulting events, not reinject outputs that the system under test is expected to create.
- Support exact/semantic body, status, schema and expected dependency calls for M1; event count, key, partial order, deadlines, absence and compensation in M2–M3.
- Use observation windows with authoritative source/coverage; missing required data returns INCONCLUSIVE, not a negative assertion pass.
- Compare JSON structurally, protobuf with descriptors and approved binaries by hash; normalize only reviewed rules. Async deadlines use monotonic runner time.
- Report per assertion expected/actual safe evidence, status, reason, recording ID and execution context. Use CONTRACTS.md precedence: infrastructure error > cancellation > required failure > inconclusive > pass; preserve underlying outcomes. JUnit maps inconclusive to non-passing error; exit contract SPEC-01.
- Clean up only owned resources and expose cleanup failure even if assertions passed. No blind retries of non-idempotent calls.

- Use normative result precedence and exit contract in CONTRACTS.md. A run has prepare, execute, observe, cleanup, terminal stages; report assertion outcomes separately from execution status. No successful exit if cleanup fails or any required evidence is unavailable.
- Preflight resolves all entry points and dependency mappings; reject duplicate IDs, cyclic explicit execution edges, unknown assertion type and unsupported capability before side effects. Required assertion defaults true; advisory assertions cannot satisfy a required gate.
- Absence/count assertions require defined observation source, start/end watermark, finite observation window and no relevant loss; duplicate messages distinguished from redelivery. Use run monotonic deadlines, not source wall time.
- M1 report stable reason codes and JSON/JUnit mapping; output atomically to caller path, safe stdout if report write fails. Captured expected response not an oracle until reviewed scenario asserts it.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — CLI end-to-end record/mock/replay fixture with one passing and one failing assertion; verify exit codes and JSON/JUnit.
- **T02** — Replay snapshot marked partial for required ack evidence; observe INCONCLUSIVE and nonzero exit.
- **T03** — Run synthetic checkout where entry point emits event; verify exactly one application-produced output, not duplicate replay injection.
- **T04** — Exercise events before/after deadline, duplicate count, missing event, invalid order and negative assertion with observer gap.
- **T05** — Cancel while waiting; verify terminal cancellation and disposal of owned resources.
- **T06** — Re-run fixture from same seed and snapshot; compare assertions and scenario identity, excluding run-specific metadata.
- **T07** — Prior art: integration tests and JUnit conventions; assert external HTTP/event observations and report schema.

- **T08** — Run canonical outcome matrix from CONTRACTS.md including failure + missing evidence and pass + cleanup failure. Validate JSON and JUnit result counts/exit.
- **T09** — Run with missing or cyclic entry IDs; zero target requests. Supply output event as entry point without explicit reviewed role; reject.
- **T10** — Verify absence with exact observation window, a lost event and a late event; only complete window can pass absence; no inference beyond window.

## Out of Scope

- Load generation, multi-version comparison, live AI judgement, global deterministic execution of arbitrary distributed state.

## Further Notes

M1 implements synchronous assertion subset; M2 adds event observation; M3 causal/workflow assertions. The evidence policy is authoritative across all drivers.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
