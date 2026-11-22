# SPEC-13: Temporal workflow compatibility and fresh execution testing

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0 spike/M3  
**Prerequisites:** SPEC-07, SPEC-12  
**PRD traceability:** REP-03, REP-02; §9 A–B

## Problem Statement

Workflow changes may break existing Temporal histories; fresh workflow behaviour, retries and side effects require different tests from native history replay.

## Solution

Provide two separate modes: SDK-native history compatibility verification through an app-owned runner, and fresh isolated workflow execution with controlled activity/dependency fixtures.

## User Stories

1. As a workflow developer, I want authorized history import, so that I can select representative executions safely.
2. As a developer, I want native history replay against candidate code, so that I can catch nondeterminism before deployment.
3. As a developer, I want a runner that uses my workflow definitions and codec, so that replay matches my application SDK.
4. As a reviewer, I want safe history projection separate from replayable fixtures, so that inspection does not expose sensitive payloads.
5. As a QE engineer, I want fresh isolated executions, so that I can test actual new workflow outcomes.
6. As a tester, I want activity replacement or dependency mocks, so that external side effects remain controlled.
7. As a tester, I want signals, updates and timers, so that long-lived workflow interactions are verified.
8. As a tester, I want retry, cancellation and compensation assertions, so that failure handling can be validated.
9. As a developer, I want child workflow and continue-as-new coverage, so that workflow lineage remains visible.
10. As a CI engineer, I want compatibility and integration results separately, so that passing history replay is not mistaken for fresh execution success.
11. As an operator, I want namespace and task queue isolation, so that test workers never poll production tasks.
12. As a developer, I want explicit SDK and converter incompatibility diagnostics, so that unsupported histories do not appear as regressions.

## Implementation Decisions

- Mode A imports authorized history via SDK/client or file; preserve event order, event IDs, type, workflow/run lineage, payload encoding and required metadata. Redacted inspection projection is not automatically replayable.
- Only approved compatible sanitized or synthetic histories enter default snapshot store. If redaction changes command decisions, reject as replay fixture or use approved isolated restricted runner; no raw sensitive history in default store/logs.
- App owns language-specific runner with registered workflow definitions, SDK version, data converter and codecs. Go runner first. Contract receives safe fixture reference and deadline, emits structured compatibility result, SDK identity and safe error class.
- Native SDK replay evaluates workflow determinism against recorded history; reuses recorded activity outcomes, never launches activity side effects. Do not claim replay validates fresh execution or every deployment compatibility dimension.
- Distinguish deterministic incompatibility (FAIL) from missing workflow types/codec/invalid or insufficient history (INCONCLUSIVE), runner crash (INFRA_ERROR) and cancellation. Disable network for history runner where feasible.
- Mode B creates fresh ID, test namespace/server, unique task queue and candidate workers. Start, signal and update through approved profile; use real activity dependencies via mocks or app-owned SDK test harness replacements.
- Observe completion, result, retries, timers, heartbeats, child runs, cancellation, compensation, continue-as-new and downstream events; correlate via trusted IDs. Time skipping only in SDK test environment, not arbitrary real I/O.
- Explicitly bind worker build identity, history fixture digest and runner version to report. Real server compatibility matrix and SDK-specific adapters qualify independently.
- No automated retry of side-effecting starts without ownership/idempotency. Clean only owned workflows/workers; cancellation/termination policy explicit.

- M3 runner protocol is versioned JSON request/result over stdin/stdout, fixture mounted read-only by digest, executable/image explicitly approved and sandboxed; no shell, no source service credentials, network denied for history mode. SDK, application build, workflow type and codec fingerprint required. No arbitrary code from snapshot.
- History replay only verifies SDK-supported deterministic compatibility for supplied history; workflow code executes, so isolate rogue direct IO even though legitimate activity results come from history. Redacted inspection projection is not replay fixture. Restrict default to approved synthetic or demonstrably replay-safe histories, no silent mutation of event IDs or payload encoding.
- Fresh run uses isolated Temporal namespace, unique task queue, IDs and candidate workers, separate activity injection from history replay. Real time vs SDK time-skipping explicitly declared; no claim of production timing from virtual clock. Observe cancellation/compensation and continue-as-new per run lineage.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Mode A public runner seam: known compatible workflow/history passes; candidate changing command sequence fails determinism check; activity trap receives zero invocations.
- **T02** — Missing data converter, unregistered workflow type and malformed/incomplete history produce explicit non-passing classification; canary data absent from reports.
- **T03** — Sensitive history redaction that changes branching cannot become approved compatible fixture automatically.
- **T04** — Mode B app-owned SDK harness: fresh execution with mocked activity returns expected result; assert retry, signal/update, timer, cancellation and compensation outcomes.
- **T05** — Real isolated Temporal server and candidate worker: fresh run with actual mocked dependency, new workflow/run IDs, expected downstream event and no production queue polling.
- **T06** — Test child workflow and continue-as-new lineage; time-skipping test labeled SDK-only; verify integration run uses real time.
- **T07** — Cancel and cleanup with resource ownership; report incomplete cleanup. Separate compatibility vs integration results in CI.
- **T08** — Prior art: Temporal Go SDK WorkflowReplayer, testsuite and dev server; sample runner is reference, not arbitrary-language interpreter.

- **T09** — Runner with wrong workflow registration/codec, malformed history, timeout or nonconforming output yields classified result; genuine nondeterminism fails gate.
- **T10** — Replay known compatible history with activity trap: no activity IO; deliberately unsafe direct workflow IO blocked by sandbox.
- **T11** — Fresh run starts workflow, sends signal, observes mocked activity and compensation on failure; record actual workflow result and no unrelated task queue consumed.

## Out of Scope

- Implementing a Temporal server, arbitrary workflow language execution in Go, replaying activities from old history, universal time travel, production workflow mutation.
- Replow campaign scheduler (SPEC-19).

## Further Notes

M0 prove SDK replay on synthetic fixture and fresh execution against dev server. References: https://docs.temporal.io/develop/go/best-practices/testing-suite and https://docs.temporal.io/workflows . Open ADR: runner protocol, approved history retention, SDK matrix.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
