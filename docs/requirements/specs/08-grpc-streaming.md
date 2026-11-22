# SPEC-08: gRPC, HTTP/2 and streaming protocols

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M2/M6  
**Prerequisites:** SPEC-04, SPEC-06, SPEC-07  
**PRD traceability:** CAP-04, SIM-01, REP-01; §§3,5,7

## Problem Statement

Binary APIs and multiplexed streams cannot be reliably tested by treating every TCP connection as one HTTP exchange.

## Solution

Provide descriptor-aware unary gRPC first, then independently qualify bidirectional streams and related HTTP streaming protocols.

## User Stories

1. As a developer, I want unary gRPC record and replay, so that I can verify microservices without hand-written mocks.
2. As a tester, I want gRPC status, metadata and trailers, so that I can assert actual RPC outcomes.
3. As a developer, I want descriptor resolution, so that protobuf fields can be compared semantically.
4. As a security engineer, I want field-level protobuf redaction, so that sensitive binary messages are never persisted unreviewed.
5. As an operator, I want stream-aware connection tracking, so that multiplexed requests remain correctly paired.
6. As a tester, I want deadline and cancellation simulation, so that client recovery can be tested.
7. As a developer, I want unknown descriptor diagnostics, so that unsupported operations are not silently decoded.
8. As a QE engineer, I want stream message ordering assertions, so that stream regressions are observable.
9. As a developer, I want GraphQL operation-aware matching, so that queries and variables can be distinguished.
10. As a tester, I want WebSocket and SSE timeline replay later, so that event stream clients can be verified.

## Implementation Decisions

- Use grpc-go, protobuf reflection and an approved descriptor set or authorized reflection; snapshot schema digest and service/method identity. Missing descriptors limit capture to approved metadata or safe bytes by policy.
- Record metadata, status details, trailers, deadline and cancellation; redact binary metadata and status payloads. No live credentials in snapshots.
- For HTTP/2, track stream IDs per connection, direction, frame order and loss. Never pair exchanges using connection alone.
- M2 supports unary gRPC through explicit proxy or interceptors; eBPF HTTP/2 decoding qualified separately. Preserve streaming passthrough or reject unsupported modes transparently.
- Later support client/server/bidirectional streaming with message sequence, half-close, cancellation, flow control and bounded timing. Do not imply arbitrary stream replay determinism.
- GraphQL adapter recognizes operation name, document and variables; schema-derived assertion candidate review required. SSE records event ID/data boundaries; WebSocket records directional messages and close codes.
- Match and normalize with SPEC-06; replay and assertions with SPEC-07; publish support matrix separately for capture, decoding, mocks and replay.

- M2 unary gRPC requires descriptors for semantic matching; qualify status, trailers, deadlines and compression over explicit proxy/interceptor. Use method path and descriptor digest. Opaque byte recording is not a semantic pass; enforce max message and metadata.
- Track connection incarnation and HTTP/2 stream ID, HPACK context and direction; loss of header table context invalidates affected stream decoding until reset. Explicitly distinguish h2c and TLS ALPN.
- M6 streaming spec must declare direction/half-close, cancellation, message-limit, relative schedule, backpressure and open-session termination. GraphQL operation name may be absent or ambiguous, persisted queries require approved lookup; SSE/WebSocket separate framing and reconnect semantics.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Public generated gRPC client → proxy → server: verify unary success/error, trailers, cancellation and descriptor-based comparison.
- **T02** — Run concurrent calls on shared HTTP/2 transport; verify correct association.
- **T03** — Inject secret canaries into protobuf and metadata; verify no persistence.
- **T04** — Missing descriptor, unknown field and incompatible schema yield explicit fidelity status.
- **T05** — Mock wrong method or payload; strict mismatch without network fallback.
- **T06** — Later stream conformance: interleaved messages, half-close, flow control, cancellation, event sequence and bounded capture.
- **T07** — Prior art: grpc-go bufconn and real TCP/TLS integration, protocol interoperability tests; prioritize real client seam.

- **T08** — Interleave unary RPCs on shared HTTP/2 connection; verify no pairing cross-talk, correct trailers and non-OK status. Drop relevant frame/HPACK state and require incomplete decoding.
- **T09** — Replay unary method with missing descriptor, deadline expiry, malformed protobuf and unknown fields; no false semantic match.
- **T10** — Before qualifying streaming, test client half-close, backpressure, cancellation and reconnect boundaries through actual clients.

## Out of Scope

- Universal runtime TLS capture, QUIC/HTTP3, complete GraphQL schema inference.
- Full streaming support in unary release.

## Further Notes

M2 gate: unary compatibility against pinned Go client and at least one other language client. M6 stream support requires separate capability declarations.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
