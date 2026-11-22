# SPEC-02: Capture authorization, redaction and safe execution

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0–M1; continuous  
**Prerequisites:** SPEC-01  
**PRD traceability:** REC-02, SIM-01, MCP-01, OPS-01; §12

## Problem Statement

Recording and replay can expose credentials or personal data and inadvertently trigger production side effects. A good test must not weaken production boundaries.

## Solution

Enforce explicit authorization, bounded capture, pre-persistence sanitization and fail-closed replay policy across every provider and driver.

## User Stories

1. As a workload owner, I want capture scoped to approved services and time windows, so that unrelated workloads are not inspected.
2. As a security engineer, I want secrets removed before persistence, so that recordings can be safely reviewed.
3. As a QE engineer, I want consistent pseudonyms for related IDs, so that correlation still works after masking.
4. As an operator, I want automatic expiry and data quotas, so that recording cannot continue indefinitely.
5. As a developer, I want explicit test destination mappings, so that production endpoints are never replayed accidentally.
6. As a security engineer, I want redirect and DNS checks, so that allowlists cannot be bypassed through indirection.
7. As a platform engineer, I want separate capture and replay identities, so that privileges stay minimal.
8. As a reviewer, I want audit records without raw payload, so that actions remain accountable.
9. As a dataset owner, I want retention and cascading deletion, so that data is not kept indefinitely.
10. As an agent user, I want read-only access by default, so that an agent cannot launch arbitrary network operations.
11. As an operator, I want safe handling of unknown encrypted data, so that unparseable secrets are not stored.

## Implementation Decisions

- Require approved scope (workload, direction, operation/topic, duration, volume); deny by default. Expiry enforced at source. No global unfiltered capture.
- Sanitize decoded fields, headers, cookies, tokens, IDs and configured PII before durable storage, logs, errors, telemetry or external adapter exposure. Raw buffers transient and bounded; unknown content metadata-only or reject.
- Use scoped keyed pseudonymization where equality matters; never export the key or reverse map. Preserve type and schema validity or mark unusable.
- Separate immutable policy version/digest from user profiles. Narrowing is permitted; overrides cannot widen authorization.
- Strict replay requires isolated mapped endpoints, fresh credentials, DNS/IP checks, redirect revalidation, broker discovery validation and enforcement below the application when feasible; deny when enforcement cannot be demonstrated.
- Reject link-local metadata endpoints by default. Apply project, namespace, topic and account checks; restrict egress for fixture and external adapter processes.
- Use bounded duration, bytes, concurrency, request and spend limits; log only safe identifiers and reason codes. Audit capture, import, export, replay, policy changes and deletion.
- Support encryption in transit and backend encryption at rest; in shared mode roles separate recorder, reviewer, runner and operator. Local single-user mode uses OS permissions.
- Retention applies to segments, indexes, reports and derived exports under tool control; external exported copies cannot be recalled. Document backup retention and shared blob reachability.

- Treat URL path/query, host names, Kafka keys, metadata, error strings, trace baggage, file names and IDs as potentially sensitive. Default deny unknown body types, default strip authorization/cookie/proxy-auth and sensitive query values; require explicit field allowlist for recorded payloads. No raw retries/spools, dumps or debug logs.
- For M1 strict replay require an isolated network namespace or Docker internal network with no published ports to the SUT, no host networking, privileged container or host socket mounts; provision fixtures and verify both direct and redirected trap traffic. On macOS run strict fixtures in a Linux VM/container network; a native proxy can record but cannot by itself certify application egress. Explicitly trusted runtime and privileged host remain outside the threat model.
- Resolve destination once per connection, enforce address/family and TLS server name, recheck redirects and DNS changes; reject IPv4-mapped IPv6 and alternate encodings of forbidden addresses. Do not forward captured auth; inject fresh credentials only to the mapped destination.
- Capture authorization is separate from import, inspect, replay and export. Untrusted imports must be staged in RAM or approved protected ingress, validated and sanitized before visible publication. Deletion is logical immediately; physical reclaim after leases expire and reference scan, with bounded retention.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Public record/export seam: inject secret canaries into request, response, binary, malformed error and headers; scan all controlled durable outputs and logs for zero canaries.
- **T02** — Attempt capture outside authorized PID/topic/time budget; verify no payload in output and visible scope rejection.
- **T03** — Attempt replay with production host, redirect, DNS rebinding fixture, metadata address and Kafka advertised listener outside allowlist; verify zero connections to trap endpoint.
- **T04** — Run with unknown codec; verify metadata-only/incomplete or rejection rather than raw payload persistence.
- **T05** — Use repeated sensitive ID in request/event and verify equality preserved within scope without reversible values.
- **T06** — Expire policy during load; verify capture stops and audit entry exists; cancel a run and assert no further calls after terminal state.
- **T07** — Delete snapshot with shared and unshared segments; verify logical deletion, unreferenced cleanup and surviving authorized snapshot integrity.
- **T08** — Prior art: synthetic secret scanning, network trap services, OWASP SSRF prevention; test all new adapters against shared policy suite.

- **T09** — Send canaries in path/query, multipart filename, binary metadata, error and trace baggage; scan snapshots, reports, metrics, stdout/stderr and staging outputs.
- **T10** — Launch a deliberately misconfigured candidate which bypasses the proxy and contacts an external trap directly: strict environment must block the connection or refuse the run before invocation.
- **T11** — Force DNS rebinding, IPv6 mapped address, redirected credential forwarding and expired authorization; verify no forbidden connection or secret in diagnostics.

## Out of Scope

- Universal PII detection guarantee, production fault injection, compliance certification.
- Automatic recall of user-exported data; TLS trust bypass.

## Further Notes

Threat model must be reviewed before any production capture. Retention default and shared-mode identity provider remain ADRs. No later adapter may bypass this contract.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
