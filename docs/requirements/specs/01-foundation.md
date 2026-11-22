# SPEC-01: Core architecture, CLI and capability discovery

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0–M1  
**Prerequisites:** None  
**PRD traceability:** OPS-01, CI-01; §§5, 13–15

## Problem Statement

Developers need a tool that runs locally without accounts or an infrastructure stack. Contributors need boundaries that prevent platform-specific capture from leaking into replay logic.

## Solution

A Go modular monolith with a standalone CLI, stable capability and error contracts, and separately deployable privileged capture. Start with a small local vertical slice and publish limitations.

## User Stories

1. As a developer, I want a single local executable, so that I can start offline.
2. As a contributor, I want a consistent adapter contract, so that I can extend protocols without rewriting the engine.
3. As a platform engineer, I want a capability report, so that I know which capture modes work on a host.
4. As a CI engineer, I want stable exit codes, so that I can gate builds reliably.
5. As an operator, I want bounded resource defaults, so that a local run cannot consume unlimited memory.
6. As a maintainer, I want a dependency and license inventory, so that I can distribute releases safely.
7. As a developer, I want actionable configuration errors, so that I can correct invalid input before execution.
8. As a developer, I want cancellation and graceful shutdown, so that I can stop a test without abandoned resources.
9. As a contributor, I want a documented glossary, so that we use the same domain terms.
10. As an operator, I want opt-in remote features, so that local use never requires external services.

## Implementation Decisions

- Use Go for userspace; C/Clang CO-RE for BPF; TypeScript only for optional UI. No Rust until profiling and an ADR justify it.
- Use interfaces for capture provider, protocol adapter, snapshot store, replay driver, state provider, scheduler and assertion evaluator; version external contracts only when needed.
- Use Cobra or equivalent CLI; expose doctor, record, inspect, mock, replay and verify initially. Later commands are capability-gated, not placeholders that report success.
- Define run outcomes PASS, FAIL, INCONCLUSIVE, INFRA_ERROR, CANCELLED; CLI exit codes 0, 1, 2, 3, 4 respectively; invalid configuration uses 64; unsupported otherwise-valid requests return 2. JSON reports carry stable reason codes.
- Resolve defaults < config < explicit environment overrides < flags, except security policies cannot be weakened by overrides; reject unknown configuration keys.
- Execution context carries deadline, cancellation, immutable policy and run ID. Bound workers and queues; no mandatory database, broker, Temporal or LLM.
- Doctor probes OS, architecture, provider permissions and available backends without elevation or side effects. Report unsupported and unavailable distinctly.
- Record build version, schema versions and dependency provenance; use signed artifacts and SBOM at release.

- Lock the local artifact and CLI contract in CONTRACTS.md; use `doctor --json`, `record`, `inspect`, `mock`, `replay`, and `verify`. `record` publishes a snapshot only after a graceful stop or deadline; print its content digest. `mock` is a long-lived process with readiness on its bound address; `replay` returns a terminal report.
- Use Go toolchain version pinned at bootstrap (current supported stable release verified in M0), reproducible dependency lock, Linux amd64 and arm64 plus macOS amd64/arm64 proxy builds. Windows is experimental until tested. No native plugin ABI.
- No command may exit zero for an unsupported capture mode, invalid scenario, or failed/unknown run. `doctor` exits zero for successful inspection even when optional features are unavailable; requested `--require` capability must be present.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — CLI seam: run doctor on Linux/macOS and an unsupported host fixture; supported/unsupported outputs are explicit and no probes are attached.
- **T02** — Run a local quickstart with outbound internet denied; no account or cloud call is required.
- **T03** — Supply invalid config, incompatible adapter and unknown flag; observe exit 64 before network or disk mutation.
- **T04** — Interrupt a running synthetic job; observe cancellation result and bounded shutdown.
- **T05** — Exercise each outcome via public command and parse JSON and exit status; ensure no inconclusive result returns zero.
- **T06** — Prior art: Cobra CLI conventions, Go integration/race tests, Testcontainers; validate public contract using subprocess tests.

- **T07** — Invoke `doctor --require ebpf` on a platform without BPF; observe nonzero and unsupported reason; plain doctor succeeds.
- **T08** — Start two mock processes on the same port; second fails without corrupting the first. SIGTERM terminates a run within the configured drain deadline and produces the cancellation report if storage is available.
- **T09** — Run the documented CLI commands using the canonical acceptance fixture in M1-IMPLEMENTATION.md; compare exit and report against the public contract.

## Out of Scope

- Full control plane, plugin marketplace, mandatory distributed services.
- Specific implementation layout and a second systems language.

## Further Notes

M0 spike: select supported Go release, build targets and benchmark host. ADRs: language, adapter boundaries, error taxonomy. This specification is the initial dependency root.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
