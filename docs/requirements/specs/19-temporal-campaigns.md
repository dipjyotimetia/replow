# SPEC-19: Optional durable campaign orchestration

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M5  
**Prerequisites:** SPEC-07  
**PRD traceability:** OPS-01, PERF-01; §9 C

## Problem Statement

Long-running test campaigns can fail halfway through provisioning, replay or result aggregation; local short runs should not require distributed infrastructure.

## Solution

Use a local scheduler by default and an opt-in Temporal backend for resumable, multi-stage test campaigns with explicit ownership and retry safety.

## User Stories

1. As a developer, I want a local bounded scheduler, so that normal tests need no Temporal service.
2. As a platform engineer, I want an optional durable scheduler, so that multi-hour campaigns survive worker interruption.
3. As an operator, I want progress and stage status, so that I know what completed.
4. As a QE engineer, I want parallel scenario batches, so that large suites finish efficiently.
5. As an operator, I want idempotent fixture provisioning, so that retries do not create duplicate resources.
6. As a security engineer, I want approval before risky stages, so that campaigns stay within scope.
7. As an operator, I want cancellation and compensation, so that owned resources are cleaned.
8. As a reviewer, I want safe result references instead of payloads in history, so that campaign metadata does not expose data.
9. As a maintainer, I want workflow version compatibility tests, so that scheduler upgrades are safe.
10. As a CI engineer, I want consistent outcomes across scheduler backends, so that local and shared runs use the same rules.

## Implementation Decisions

- Scheduler contract submit/cancel/status plus result identity; default local Go scheduler, optional Temporal implementation. Temporal availability not needed for doctor/local quickstart.
- Campaign workflow coordinates prepare, bounded fan-out, verify, aggregate, cleanup and optional approvals; IO only in activities; workflow history contains safe IDs/digests, not full payloads.
- Activities use stable idempotency keys and resource ownership; retries classified per operation. Non-idempotent external operation with unknown outcome requires reconciliation or stops, never blindly retries.
- Set activity deadlines, heartbeats, bounded retries and explicit compensation. Cancellation stops scheduling, waits/cancels owned work and runs bounded cleanup in appropriate context.
- Use separate namespace/task queue and credentials from Temporal systems under test; separate campaign IDs from captured workflow IDs.
- Persist run reports in snapshot/result store, dedupe attempts and preserve errors; expose progress and stage state. Budget across retries and parallel runs.
- Workflow versioning/continue-as-new for long campaigns qualified with native history tests; keep history bounded, no universal exactly-once execution claims.
- User-supplied self-hosted/cloud Temporal or dev server; no hosted service dependency. Scheduler selection explicit and capability-gated.

- Campaign schedule owns stable campaign/stage/run IDs and idempotency keys; persist resource receipt before activity acknowledgment. Reconciliation of unknown side effect required; no blind retry. Temporal activity heartbeats carry safe progress refs, not payloads.
- Keep workflow history free of credentials and sensitive payload, including failure details. Continue-as-new only at durable checkpoint with pending work state preserved. Separate namespace/task queue from SUT.
- Terminal campaign status only after bounded cleanup or explicit cleanup failure; cancellation does not imply already-started external work undone. Local scheduler can run without service; only durable backend claims restart recovery.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Campaign API seam: equivalent local and Temporal run produces matching scenario outcomes; no Temporal connection in local mode.
- **T02** — Kill worker after provisioning and before acknowledgement; resumed activity reuses owned resource, no duplicate side effects.
- **T03** — Inject uncertain non-idempotent external call; no automatic retry, actionable incomplete result.
- **T04** — Cancel during fan-out; no new runs, bounded cleanup and terminal status with failures visible.
- **T05** — Reject approval or exhaust budget; remaining stages do not execute.
- **T06** — Replay campaign workflow history against upgraded worker for compatibility; verify large results absent from history.
- **T07** — Prior art: Temporal Go SDK testsuite, real dev server restart tests; externally observe fixture ownership and campaign status.

- **T08** — Kill worker between side effect and durable receipt, and after receipt before ack; reconcile first, reuse second, no duplicate resource.
- **T09** — Cancel while activity heartbeat stale, then resume; cleanup owned resource, report unresolved work and never success.
- **T10** — Continue-as-new after checkpoint, compare all run IDs and statuses once, no sensitive history fields.

## Out of Scope

- Mandatory Temporal scheduler, general workflow automation platform, arbitrary user code within campaign definitions, exactly-once external IO.

## Further Notes

Distinct from SPEC-13 application Temporal testing; that integration is not a scheduler prerequisite. Load campaigns require SPEC-18 only when selected. ADR: persistent campaign state contract and activity idempotency protocol.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
