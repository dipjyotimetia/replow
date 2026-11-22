# SPEC-21: Self-hosted API, dashboard and shared operation

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M4 store/M5 UI  
**Prerequisites:** SPEC-03, SPEC-07, SPEC-16, SPEC-17  
**PRD traceability:** OPS-01, CI-01; §§5,10,12–13

## Problem Statement

Teams need shared inspection and replay evidence without copying recordings manually or depending on a SaaS control plane.

## Solution

Provide an optional self-hosted API and embedded web UI for approved datasets, runs, coverage, comparisons and policy-aware operations.

## User Stories

1. As a developer, I want local inspect UI, so that I can explore captured flows visually.
2. As a reviewer, I want causal graph and completeness views, so that I can see evidence gaps.
3. As a QE engineer, I want scenario and run history, so that I can investigate regressions.
4. As an operator, I want shared object-store configuration, so that multiple runners can use authorized snapshots.
5. As a security engineer, I want role-scoped API access, so that users cannot read or mutate unrelated data.
6. As an operator, I want audit and retention controls, so that dataset operations are accountable.
7. As a developer, I want export safe reproducibility bundles, so that I can reproduce failures locally.
8. As a platform engineer, I want health and metrics endpoints, so that I can monitor collectors and runners.
9. As an accessibility user, I want keyboard-accessible interface, so that I can use the main workflows without a mouse.
10. As an operator, I want offline and self-hosted mode, so that no telemetry or vendor account is mandatory.

## Implementation Decisions

- Local UI embedded via Go and served on loopback by default; optional shared API with explicitly configured auth/TLS and scoped roles. Same core contracts as CLI/MCP, no duplicate implementation.
- REST operations for capability, snapshot summary, safe event pagination, scenario validation, run submit/status/cancel, report and export/delete with authorization. Version public API and bound queries.
- UI views: capture health, recording inventory, causal evidence, scenario validation, run outcomes, diff and load reports. Highlight partial/inconclusive and provenance; no raw secret viewer.
- Shared storage uses immutable object manifests and optional PostgreSQL metadata when multi-writer query needs justify it; local SQLite not shared over network filesystem. Tenant or project-scoped keys and authorization.
- Audit access and mutations, enforce retention and export policy; no analytics beacon by default. CSRF/session security for browser, safe rendering of untrusted payloads and strict content policy.
- Use OTel/Prometheus safe metrics with bounded cardinality, readiness/liveness and storage health; no sensitive payload attributes.
- Support cancellation and pagination; UI never implies action succeeded before API confirmation. Surface infrastructure and cleanup errors.
- Operator can deploy minimal API without UI; local CLI remains usable independently.

- Local UI binds loopback, random per-session token for state-changing operations, Origin/Host checks against DNS rebinding; no automatic public binding. Shared deployment requires configured identity, TLS and project roles, authorization on every object lookup and export.
- API versioned run lifecycle (submit/idempotency key, status, cancel, report) with stable safe errors and pagination cursor bound to query/project; duplicate submit with conflicting body rejects. Use server-generated opaque resource IDs, never path exposure.
- Shared store architecture may ship independently from UI: object manifests authoritative, metadata index rebuildable; multi-writer local SQLite not used across instances. Render payload as text; no raw HTML or inline remote resource fetching.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Browser/API seam: inspect safe recording, filter/paginate, submit approved run, cancel, see result; CLI and API agree on outcomes.
- **T02** — Cross-role/project access and guessed object IDs denied; no leaked data via error, search or export.
- **T03** — Render malicious HTML/script in captured payload as inert text; CSRF attempt fails.
- **T04** — Simulate object-store failure and incomplete manifest; UI displays unavailable state, no false success.
- **T05** — Check keyboard focus, labels and accessible status on primary tasks; large recording paginated within declared limits.
- **T06** — Start local UI with internet denied and inspect fixture; no external telemetry.
- **T07** — Prior art: Go HTTP integration, browser accessibility and role-based API tests; API is preferred automated seam, UI tests for critical flows.

- **T08** — Send cross-project object ID, pagination cursor reuse, CSRF and DNS-rebinding Host/Origin; all denied and audit safe.
- **T09** — Repeat submit with same key/body and conflicting body; one run vs conflict.
- **T10** — Disable object index and reconstruct from authorized manifests, compare inventory/report; UI does not report false completion during outage.

## Out of Scope

- Mandatory SaaS service, multi-region federation, enterprise SSO implementation from scratch, full observability dashboard replacement.

## Further Notes

Use embedded React/TypeScript only after CLI flows stable. ADR: auth provider, multitenancy model and API versioning before shared rollout.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
