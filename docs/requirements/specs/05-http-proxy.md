# SPEC-05: HTTP/HTTPS recording, virtualization and replay

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M1  
**Prerequisites:** SPEC-04  
**PRD traceability:** CAP-01, SIM-01, REP-01; §§7,13

## Problem Statement

Developers cannot reproduce real API behaviour or dependency failures without maintaining hand-written fixtures.

## Solution

Provide explicit HTTP proxy capture and protocol-aware mock/replay for a local HTTP/1.1 vertical slice, with configured HTTPS trust.

## User Stories

1. As a developer, I want an explicit reverse proxy, so that I can record inbound requests without modifying source.
2. As a developer, I want an explicit outbound proxy, so that I can record dependency exchanges.
3. As a QE engineer, I want method, path, query, headers and response capture, so that fixtures retain relevant semantics.
4. As a developer, I want binary and compressed body handling, so that I can test non-JSON APIs safely.
5. As a developer, I want HTTPS with explicit trust, so that encrypted requests work without disabling validation.
6. As a QE engineer, I want recorded status and network errors, so that negative paths are reproducible.
7. As a developer, I want strict dependency mocks, so that unmatched calls cannot reach production.
8. As a tester, I want structured JSON matching, so that field order does not cause false regressions.
9. As an operator, I want payload and timeout limits, so that slow or oversized streams do not exhaust resources.
10. As a CI engineer, I want HTTP replay evidence, so that failed changes are diagnosable.

## Implementation Decisions

- Use Go net/http and httputil; preserve HTTP semantics including repeated headers, query values, method, status, body and trailers where supported; remove hop-by-hop headers correctly.
- Initial support HTTP/1.1 request/response only; explicitly configured TLS termination or client trust, no key extraction or insecure skip verification.
- CONNECT tunnel without approved plaintext capture is metadata-only; never advertise body completeness for ciphertext.
- Capture both request and response with direction and pairing IDs; preserve cancellation, timeout and truncation separately from application status.
- Decode content encodings within size limits before policy checks; sanitize before storing. Binary unknown to policy must be omitted or approved via schema.
- Mock and replay delegate to shared policy, snapshot, matching and assertion engines; M1 driver may implement thin vertical slice against their stable contracts.
- HTTP target mapping cannot silently fall back to recorded upstream; validate redirects and resolved addresses.
- Use streaming passthrough and bounded capture buffers; do not change application response solely due to passive recording loss.

- M1 supports explicit reverse proxy for SUT ingress and configured reverse proxy per dependency (forward HTTP absolute-form proxy is a separate M1 slice). CONNECT is opaque unless an explicitly trusted interception profile is separately qualified; no MITM auto-installation. HTTPS reverse proxy uses user-supplied test cert/CA and upstream verification.
- Match escaped path exactly by default, parse query as multimap with duplicate value order preserved, canonicalize header names case-insensitively and compare only declared headers. Preserve raw message semantics without persisting raw secret wire data. JSON with duplicate object keys or invalid encoding is not semantically comparable; reject or approved bytes.
- Record timeout/transport failure as facet, not fabricated HTTP response; prohibit automatic non-idempotent retry. Remove credentials and hop-by-hop fields (including Connection-nominated headers). Limit decompressed capture and request durations; passthrough unaffected on passive loss.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Black-box HTTP client → proxy → fixture service: compare request/response semantics, capture and strict replay output.
- **T02** — Record repeated headers, query values, compressed JSON, safe binary, chunked response and timeout; inspect fidelity flags.
- **T03** — TLS with test CA succeeds; invalid certificate fails; opaque CONNECT has no payload.
- **T04** — Replay unmatched request against egress trap; expect explicit mismatch and zero external calls.
- **T05** — Huge or slow body with capture limit: application flow remains correct where possible, snapshot marks truncation.
- **T06** — Replay same sanitized fixture twice; compare public result and normalized body diff.
- **T07** — Prior art: Go httptest, WireMock, HTTP RFC 9110/9112; exercise through sockets, not private parser methods.

- **T08** — Record via ingress and dependency proxy with the M1 fixture; replay only entry POST, mock dependency response, assert exactly one dependency call and zero live dependency traffic.
- **T09** — Verify repeated query keys, encoded slash, duplicate JSON key, Connection-nominated header, gzip expansion and interrupted body cases.
- **T10** — Record upstream TLS name mismatch and timeout; no insecure fallback, preserve safe error class. Test HTTP forward absolute-form requests and CONNECT metadata separately.

## Out of Scope

- Transparent interception on all platforms, HTTP/3, WebSocket/SSE, arbitrary TLS libraries.
- Full HTTP/2 streaming and gRPC (separate spec).

## Further Notes

M1 release gate: combine SPEC-05 with 03, 06 and 07 for local reproducible quickstart. Proxy certificate lifecycle remains explicit user configuration.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
