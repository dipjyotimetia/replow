# SPEC-12: SDK instrumentation, trace correlation and behaviour graph

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M2–M3  
**Prerequisites:** SPEC-04, SPEC-07  
**PRD traceability:** CAP-04, REC-03, REP-02; §§5–7,11

## Problem Statement

Network capture cannot observe application acknowledgements, logical workflows or every causal relationship. Timing alone is insufficient evidence.

## Solution

Provide initial Go SDK hooks and OTLP imports, then reconstruct typed evidence-backed links and session selections without inventing causality.

## User Stories

1. As a developer, I want HTTP and gRPC middleware, so that I can record semantic actions without privileged capture.
2. As a developer, I want Kafka and Pub/Sub hooks, so that I can observe processing and acknowledgement outcomes.
3. As an SRE, I want OTLP trace import, so that existing telemetry can enrich recordings.
4. As a QE engineer, I want trace and message correlation, so that I can select an entire business transaction.
5. As a reviewer, I want confidence and source for each link, so that I can distinguish observation from inference.
6. As a tester, I want session closure selection, so that related interactions are included.
7. As a developer, I want deduplication across proxy and SDK, so that one request is not double-counted.
8. As an operator, I want bounded cardinality and overhead, so that instrumentation is production-conscious.
9. As a security engineer, I want redacted attributes and trace baggage, so that telemetry does not expose secrets.
10. As a tester, I want missing-context diagnostics, so that uncertain relationships cannot pass strict assertions.

## Implementation Decisions

- Start Go HTTP transport/server middleware and grpc-go interceptors; add messaging client hooks preserving existing client semantics, cancellation, retries and errors. No implicit instrumentation exported by default.
- OTLP trace import/linking uses approved trace context, span links and message/workflow IDs; traces alone do not imply complete payloads.
- Represent typed graph edges with source evidence, observed/inferred confidence and clock domain; timestamps alone never prove cross-host causation.
- Correlation precedence explicit trusted IDs/links, reviewed application keys, then heuristic candidates marked inferred. Ambiguous candidates remain distinct.
- Session selection traverses accepted causal edges within depth/time/size limits; report missing/ambiguous dependencies and sampling bias.
- Preserve source event identity; dedup only proven same exchange across providers. Store graph as indexed records, not mandatory graph DB.
- Sanitize trace attributes and baggage; exclude credential-like fields and arbitrary payload. Collect instrumentation errors and loss separately from application errors.
- Version SDK APIs; instrumented language/client matrix disclosed. Later wrappers for Java, Python, Node/.NET only after conformance.

- Use traceparent and span links as correlation evidence, not authentication; trust only from scoped workload/approved propagation, detect forged/colliding IDs. Maintain explicit link provenance, relation type and confidence. Cross-clock wall time is informational; per-source monotonic order only applies within same clock domain.
- SDK wrappers preserve application error identity, contexts, cancellation, message acknowledgment timing, retries and caller-owned lifecycle; eventual recording failure is visible outside app response by default.
- Causal scenario selection distinguishes observed output vs replay input; cycles in observed event graph may represent retries, but explicit execution dependency DAG is acyclic. No automatic promotion of inferred links into required assertions.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Instrumented app seam: requests, broker publish/deliver/ack and correlated trace yield expected typed graph and distinct evidence.
- **T02** — Import out-of-order spans and cross-host skew; no fabricated happens-before link.
- **T03** — Two competing matching IDs or missing context; report ambiguity, strict causal assertion cannot pass.
- **T04** — Capture same request via SDK and proxy; provable duplicates collapse, unrelated same body stays separate.
- **T05** — Verify wrapper preserves errors, return value, deadlines and cancellation; no extra network retry.
- **T06** — Select causal closure with gaps and limits; coverage report reflects excluded events.
- **T07** — Inject token in trace baggage/attributes; verify zero persistence; benchmark middleware overhead.
- **T08** — Prior art: OpenTelemetry semantic conventions and SDK integration tests; use real cross-service sample.

- **T09** — Inject matching trace IDs from two unrelated workloads, clock skew and missing spans; do not merge without trusted evidence.
- **T10** — Compare wrapped/unwrapped application outcomes under timeout, retry and canceled context.
- **T11** — Generate cross-protocol entry/output graph and verify only approved input is reinjected; ambiguous edges remain candidates.

## Out of Scope

- Full observability replacement, automatic business causality from timestamps, mandatory distributed tracing deployment.

## Further Notes

Decide accepted trace propagation and trust policy. M3 cross-protocol checkout example must include an evidence gap test.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
