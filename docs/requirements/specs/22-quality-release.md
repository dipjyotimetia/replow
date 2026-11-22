# SPEC-22: Conformance, performance gates and open-source release

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0–M6 continuous  
**Prerequisites:** None  
**PRD traceability:** CI-01, OPS-01; §§14–16; all acceptance gates

## Problem Statement

Without published, reproducible test evidence, claimed protocol support and performance targets cannot be trusted by contributors or adopters.

## Solution

Create a release evidence program with public conformance fixtures, security and portability checks, measured targets and contributor governance.

## User Stories

1. As a contributor, I want a repeatable local test suite, so that I can validate changes before review.
2. As a maintainer, I want protocol-version conformance matrix, so that supported capabilities are precise.
3. As a security engineer, I want decoder fuzz and canary tests, so that malicious inputs and secret leaks are caught.
4. As an SRE, I want reproducible benchmarks, so that overhead claims have context.
5. As a developer, I want a ten-minute quickstart target, so that I can evaluate adoption quickly.
6. As a CI engineer, I want release-blocking acceptance gates, so that failures cannot silently ship.
7. As a maintainer, I want signed binaries and SBOM, so that supply chain provenance is visible.
8. As a contributor, I want clear licenses and contribution instructions, so that I can participate safely.
9. As an operator, I want failure and soak testing, so that resource leaks and loss are observable.
10. As a reviewer, I want coverage of each PRD requirement, so that scope gaps are explicit.

## Implementation Decisions

- Maintain per-protocol/version/platform support matrix split capture/decode/redaction/mock/replay/assert. Mark experimental/qualified/unsupported independently. No marketing claims without evidence.
- M0 feasibility spikes: HTTP vertical slice, Linux BPF, Cloud Run proxy/push, Kafka/PubSub fixtures and Temporal SDK history/fresh runner. These are exploration, not gates claiming full features.
- M1 quickstart goal <10 min on documented environment; target 99% supported fixture capture and repeatability, with numerator/denominator and missing events included. Zero persisted canary secrets and unauthorized connections in test suite.
- Benchmark goals (not results): HTTP 10k RPS small payload, p99 added latency <2ms, passive capture p95 overhead ≤5%, idle RSS <100MB defined mode; Kafka 50k small events/s defined broker/codec/storage. Declare host, versions, payload size, concurrency, TLS, sampling and storage.
- Record baseline and repeated trials, warmup, CPU/RSS, GC/allocations, dropped events and scheduler misses. No performance claim from unsupported workload or incomparable hardware. Introduce Rust only after measured bottleneck and equivalent end-to-end correctness/distribution tests.
- Go race detector, fuzz parsers and archive import, integration tests with real brokers/emulators, VM kernel/TLS matrix, kind/GKE and opt-in Cloud Run smoke tests. Default CI offline or reproducible local dependencies; separate paid cloud gates.
- Release signed artifacts, checksums, SBOM, license inventory, dependency scanning, disclosure policy, contribution guide, code of conduct and ADRs. Apache-2.0 userspace/spec; explicitly identify compatible BPF and dependency licenses.
- Milestone qualification references spec-specific tests in addition to shared gates; document not-run and experimental status. Never claim certification or complete production equivalence.

- Per capability publish tested toolchain/dependency/platform matrix with separate capture/decode/sanitize/mock/replay/assert states. Unsupported and not-run distinct. Default CI: schema/contracts, Go unit/integration/race/fuzz smoke, Linux isolated network trap, no paid services. Tiered real Kafka/emulator/Temporal, VM BPF and cloud suites pinned; no claim without run evidence.
- Quantitative fixture denominator = known generated eligible complete interactions, missing/truncated counted as loss; repeatability = equivalent terminal outcomes over declared repeats including failed runs. Benchmark targets from PRD are aspirations until M0 pins host, workload, trial count and acceptance threshold.
- Release checklist includes reproducible build from lock, dependency versions, license review of code/probes/images/emulator redistribution, SBOM and signatures; no bundled proprietary emulator unless distribution rights verified. Record open security findings and release blockers.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Fresh machine quickstart with network disabled after prerequisites installed; capture/mock/replay and verify report within target measurement protocol.
- **T02** — Run canonical end-to-end fixture suite; compare fidelity numerator/denominator and repeat outcome across repeated seeds/runs.
- **T03** — Run benchmark baseline/capture and proxy under pinned hardware/config; report p95/p99, RPS, drops and resource usage; publish regressions, not invented numbers.
- **T04** — Run fuzz/malformed payload, archive bomb, race and cancellation soak tests; no panic, unbounded resource leak or secret persistence in qualified fixtures.
- **T05** — Execute per-platform conformance and mark unsupported/not-run honestly; paid tests use scoped budget and cleanup.
- **T06** — Verify artifacts signature/checksum and SBOM/license inclusion; release gate fails if required evidence missing.
- **T07** — Prior art: Go testing/fuzz/race, pprof, Testcontainers, protocol conformance suites, GoReleaser and reproducible CI patterns.

- **T08** — Validate required release evidence contains commit, toolchain, fixture digest, platform, test IDs, outcome, logs reference and timestamp; missing evidence prevents qualified support label.
- **T09** — Run capture benchmark with intentional missing events; denominator includes them and cannot report 100% fidelity.
- **T10** — Verify default pipeline can run from pre-fetched dependencies/images without cloud credentials; paid tests require explicit scoped project and cleanup receipts.

## Out of Scope

- Guarantees beyond qualified fixtures, certification, committed release dates, compulsory cloud testing for ordinary contributors.

## Further Notes

This is a continuous release policy, not a dependency on all future specs. Each milestone includes its applicable adapter tests. Naming/trademark clearance before public release.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
