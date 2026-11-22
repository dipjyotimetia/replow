# SPEC-04: Capture providers and normalized ingestion

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0–M1  
**Prerequisites:** SPEC-01, SPEC-02, SPEC-03  
**PRD traceability:** CAP-01–05, REC-01; §5

## Problem Statement

Capture sources differ in privileges, event boundaries, timing and reliability. Without a common pipeline downstream code would duplicate handling and hide loss.

## Solution

Introduce a bounded provider lifecycle and shared ingestion flow that publishes sanitized normalized events and actionable health indicators.

## User Stories

1. As a developer, I want a common record command for providers, so that I can change collection method without changing replay.
2. As an operator, I want explicit start and stop state, so that I know whether collection is active.
3. As an operator, I want loss counters and queue saturation metrics, so that I can detect incomplete recordings.
4. As a developer, I want consistent source and protocol identity, so that I can find interactions later.
5. As an SRE, I want bounded non-blocking passive capture, so that instrumentation cannot stall workload traffic.
6. As a QE engineer, I want whole-session sampling where possible, so that selected tests preserve related interactions.
7. As a contributor, I want a provider conformance contract, so that new adapters behave consistently.
8. As an operator, I want clean cancellation, so that probes and connections do not leak.
9. As a reviewer, I want deduplication evidence, so that the same exchange is not counted twice.
10. As a developer, I want partial capture diagnostics, so that I can choose a better recording method.

## Implementation Decisions

- Provider capability, start, stop and health contract is independent of protocol codecs. Provider reports observed vs unsupported fields, endpoint identity, direction, source sequence and loss.
- Ingestion stages: bounded ephemeral event queue, frame/stream assembly, decode, policy sanitize, normalize, store. Never persist first and sanitize later.
- Define overload policy per provider: passive capture drops with counters; reliable broker input acknowledges only sanitized durable acceptance when configured. No unbounded queues.
- Use cancellation and maximum session size/duration. Record gaps and truncation; a stopped session is not automatically complete.
- Sampling uses stable session keys when observable; event sampling fallback discloses loss of causal closure.
- Deduplicate only using trustworthy provider event identities or reviewed evidence; preserve ambiguity rather than merging similar unrelated requests.
- Expose provider health through doctor, recording summaries and OTel metrics with bounded cardinality.
- External adapter execution and raw-data access are controlled by SPEC-02; version adapter capability contracts.

- Specify provider lifecycle CREATED → RUNNING → DRAINING → SEALED or ABORTED; single terminal state, repeat stop safe. Assign observation identity at source, event identity after normalization; distinguish delivery retry from duplicate observation.
- Use byte-weighted queue limit rather than only event count. Record source watermark, sequence gaps, ring reserve failures, filter exclusions, redaction rejects and queue drops separately. On missing terminal evidence mark coverage unknown even if counters appear zero.
- Passive proxy and BPF do not block SUT for durability; reliable input mode has explicit backpressure and only acks durable acceptance. Provider-specific retry behavior must not change app acknowledgments.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Provider contract seam with synthetic adapter: start, send events, stop, inspect manifest; verify ordered safe events and health.
- **T02** — Saturate queue under a slow sink; verify configured loss/ack behaviour, bounded memory and incomplete status.
- **T03** — Cancel mid-stream; verify clean termination and no leaked provider resources.
- **T04** — Supply duplicate observed IDs and similar unrelated events; only provable duplicate excluded.
- **T05** — Sample sessions with deterministic seed; verify selection repeatability and explicit partial flags.
- **T06** — Inject decode/redaction failure; confirm no payload leakage and classified failure.
- **T07** — Prior art: OTel collector bounded pipelines and provider conformance; tests via public record lifecycle.

- **T08** — Fill queue past cap with a slow sink: passive path drops and counts; reliable input does not ack uncommitted data.
- **T09** — Stop concurrently, disconnect collector, and expire source authorization; at most one terminal manifest, known gaps remain visible.
- **T10** — Send repeated equal payloads with distinct source identifiers and duplicate delivery of one identifier; preserve separate business events and deduplicate only proven repeat observations.

## Out of Scope

- Kernel hooks, protocol-specific codecs and broker client internals (separate specs).
- Durable queue cluster or exactly-once capture claims.

## Further Notes

M0 validate end-to-end HTTP provider and storage. Provider queue defaults and sampling policy require benchmark review.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
