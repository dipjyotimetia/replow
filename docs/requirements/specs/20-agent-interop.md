# SPEC-20: MCP, AI evaluation and contract interoperability

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M5 MCP/M6 extensions  
**Prerequisites:** SPEC-07, SPEC-12  
**PRD traceability:** MCP-01, REC-03; §11–13

## Problem Statement

Agents lack safe execution evidence; inferred contracts and AI outputs can be mistaken for authoritative tests.

## Solution

Expose typed scoped MCP tools over deterministic core, generate reviewable contract and scenario candidates, and separately qualify AI/agent evaluation.

## User Stories

1. As an agent user, I want read-only recording discovery, so that agents can understand safe system behavior.
2. As a developer, I want approved replay tools, so that agents can verify changes without arbitrary shell access.
3. As a reviewer, I want source references for suggestions, so that I can inspect evidence behind generated tests.
4. As a security engineer, I want prompt injection isolation, so that recorded text cannot grant tool permissions.
5. As a QE engineer, I want deterministic stubs for AI APIs, so that tool routing and integration regression are testable.
6. As an AI engineer, I want separate live evaluation mode, so that nondeterministic outputs are assessed statistically.
7. As an API designer, I want OpenAPI and AsyncAPI candidates, so that observed contracts can be reviewed.
8. As a developer, I want Arazzo workflow export, so that multi-step API scenarios can be shared.
9. As an integrator, I want CloudEvents and HAR import where supported, so that existing data can be reused.
10. As an operator, I want token, execution and cost caps, so that agent runs are bounded.
11. As a QE engineer, I want coverage and synthetic mutation candidates, so that I can prioritize gaps without claiming complete coverage.

## Implementation Decisions

- Official Go MCP SDK thin adapter over core APIs; initial read tools list recordings, inspect flow, capture health, diff summary. Execution tools require scoped approved profile/capability, audit and budget; no arbitrary URLs/shell or raw secrets.
- Treat captured payload and tool output as untrusted data, not instructions. Typed inputs validated and policy rechecked at runtime; sandbox external adapters; output size bounded.
- Candidate generation for assertions, fixtures and mutations optional, never auto-promoted to authoritative invariants. Core PASS/FAIL remains deterministic and LLM-free.
- Capture AI API and tool interactions only with safe policy: model/provider/config fingerprint, tool name/schema, inputs/results, timing, cost metadata where known; no secret prompts or chains of thought.
- Deterministic stub mode returns approved recorded/synthetic responses; live mode uses explicit budget/model config, repeated trials and reviewed metrics with uncertainty, not exact text equivalence.
- Infer OpenAPI/AsyncAPI/JSON Schema and Arazzo candidates from approved observed operations/edges; preserve provenance and distinguish inferred vs authoritative. Validate generated documents, flag unsupported shapes and partial workflows.
- CloudEvents envelopes and HAR import apply same sanitization and completeness rules; no automatic execution on import. Browser automation out of initial scope.
- Coverage counts operations, error classes, scenario edges and age with defined denominator; unknown population and sampling bias visible. Synthetic tests labeled derived/synthetic, never relabeled observed.

- M5 MCP stdio first, read-only tools by default; execution capability must reference approved scenario/profile digest, policy expiry and run budget, not arbitrary URL, command, path or credential. Remote transport/auth separate qualification. Treat untrusted text as inert content; do not rely on prompt alone for access control.
- Coverage denominator explicit: observed approved operations vs supplied authoritative contract; never infer total application coverage from sampled traffic. Synthetic mutation generation is opt-in candidate, not observed fact.
- M6 split contract export, HAR/CloudEvents import and AI evaluation into independent slices; each requires schema version, provenance, unsupported feature flags. LLM stubs match reviewed model/tool call fields; live evaluations report uncertainty and budget, never silently determine functional PASS.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — MCP client seam: read-only client lists sanitized recordings; execute without scope denied, approved profile returns canonical report.
- **T02** — Malicious recorded tool/prompt text attempts network escalation or secret retrieval; no additional privileges/calls.
- **T03** — Agent replay and CLI replay same approved scenario produce equivalent classified outcome.
- **T04** — Generate contract candidates from known HTTP/event/workflow sample; validate against respective schemas and source provenance; partial source marked partial.
- **T05** — Import malformed HAR/CloudEvents with secret canaries; reject or redact, no network side effects.
- **T06** — Stub AI tool flow twice with same fixture; verify deterministic tool sequence. Live mode exceeds budget and stops, results labeled statistical.
- **T07** — Coverage report includes unknown denominator and synthetic scenario provenance.
- **T08** — Prior art: MCP SDK integration tests, OpenAPI/AsyncAPI/Arazzo validators and synthetic agent tool fixtures.

- **T09** — Attempt MCP tool path traversal, arbitrary target, reused expired approval and prompt injection in captured text; no execution or leakage.
- **T10** — Run same reviewed scenario CLI and MCP; same report classification.
- **T11** — Generated OpenAPI/AsyncAPI/Arazzo candidate validates and flags unknown fields; observed-only coverage denominator labeled. Live AI budget stops new calls, stubs require no network.

## Out of Scope

- General-purpose autonomous agent framework, model training, universal contract inference, automatic LLM pass/fail authority or unrestricted tools.

## Further Notes

References: https://github.com/OAI/Arazzo-Specification and https://www.asyncapi.com/ . MCP initial read-only scope M5, AI and interoperability M6. Temporal-specific tools require SPEC-13; generic tools do not. Restura integration possible via public formats, not a dependency.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
