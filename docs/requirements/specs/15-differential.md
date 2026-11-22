# SPEC-15: Multi-version differential verification

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M5  
**Prerequisites:** SPEC-07  
**PRD traceability:** DIFF-01; §7

## Problem Statement

Comparing candidate and baseline with different fixtures or timing can produce misleading regressions, and baseline behaviour may itself be wrong.

## Solution

Run isolated comparable scenarios, classify changes and apply reviewed invariants to both versions.

## User Stories

1. As a developer, I want baseline and candidate profiles, so that I can compare builds directly.
2. As a QE engineer, I want the same immutable scenario and fixture digests, so that differences are attributable to versions.
3. As a reviewer, I want semantic response differences, so that irrelevant formatting does not obscure regressions.
4. As a tester, I want dependency and event differences, so that behavioural changes beyond APIs are visible.
5. As a QE engineer, I want state and workflow outcomes, so that hidden side effects are detected.
6. As a reviewer, I want approved change rules, so that intended differences are not silently ignored.
7. As a CI engineer, I want classified release gates, so that regression failure is distinguishable from environment failure.
8. As a developer, I want safe evidence bundles, so that I can reproduce changes without raw secrets.
9. As an SRE, I want comparable latency measurements, so that performance changes can be evaluated.

## Implementation Decisions

- Require same snapshot, assertion policy, seed, fixture version and equivalent isolated dependency profiles; record both target build identities. Reject incompatible comparisons or report inconclusive.
- Run independently with reset state or separate environments; never share mutable mock/session state. Preserve execution order policy and timing metadata.
- Compare protocol semantics, expected events, causal relationships, Temporal outcomes and state invariants when supported. Normalize explicit declared fields only.
- Classify baseline failure, candidate failure, new regression, improvement, expected approved change, missing evidence, infrastructure and performance difference; do not infer baseline correct.
- Gate on reviewed business invariants and regression policy; approved changes are versioned and scoped. No LLM required.
- Report per-side outcomes and diff evidence; aggregate comparable counts only with denominator and exclusions.
- Performance comparisons require matched conditions and repeated trials; label noisy/incomparable measurements and defer load methodology to SPEC-18.
- Export reproducible safe bundle of scenario, profiles without credentials, result metadata and digest references.

- Define comparable run identity as same snapshot/scenario/assertion/fixture digests and seed, equivalent dependency mapping/capability/environment except target build; record deviations explicitly. Baseline and candidate isolated, no shared external mutable services.
- Use per-assertion transition classification table (PASS→FAIL new regression; FAIL→PASS improvement; FAIL→FAIL persistent failure; unavailable evidence incomparable). Absolute required invariants still gate candidate, regardless of baseline. Waivers scoped to exact assertion and expected delta, expiry/reviewer; never waive isolation or evidence gaps.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — CLI diff seam: two fixture application versions with known JSON, event and state regressions; report exact changed assertions and evidence.
- **T02** — Baseline violates invariant; candidate fixes it; report improvement without treating recorded output as golden truth.
- **T03** — Candidate fixture differs or evidence missing; non-passing incomparable/inconclusive classification.
- **T04** — Run baseline/candidate in both execution orders with independent state; observe consistent functional diff.
- **T05** — Approve a scoped expected change; only that difference waived, unrelated failures remain.
- **T06** — Inject infrastructure failure; report distinct from application regression; JUnit/JSON exit contract verified.
- **T07** — Prior art: golden test and integration comparison patterns; compare externally observed results.

- **T08** — Use fixture pairs for all outcome transitions including PASS→INCONCLUSIVE and FAIL→FAIL; assert correct overall candidate gate.
- **T09** — Try expired or overly broad waiver, differing fixture digest and shared state; refuse comparison or mark incomparable.

## Out of Scope

- Automatic baseline promotion, proving semantic equivalence for arbitrary programs, Gating performance from single noisy sample.

## Further Notes

HTTP-only comparison needs only SPEC-07. Workflow, state and load comparison require their respective adapter subsets (SPEC-13, 14, 18); they do not block the initial diff engine. Define comparison policy taxonomy before public reporting schema.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
