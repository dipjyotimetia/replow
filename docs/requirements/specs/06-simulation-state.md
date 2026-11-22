# SPEC-06: Strict mocks, variables and session state

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M1–M2  
**Prerequisites:** SPEC-03, SPEC-02  
**PRD traceability:** SIM-01, SIM-02, SIM-03; §7

## Problem Statement

Static mocks fail when request IDs, sequence and dependency state change. Loose matching can conceal real regressions.

## Solution

Provide explicit semantic matching, scoped variables and bounded stateful response sequences, with strict failure on ambiguity.

## User Stories

1. As a developer, I want strict protocol-aware matching, so that incorrect calls fail immediately.
2. As a tester, I want visible mismatch candidates, so that I can diagnose a failed mock.
3. As a QE engineer, I want typed extraction and substitution, so that new IDs flow across scenario steps.
4. As a tester, I want isolated per-session state, so that parallel tests do not overwrite each other.
5. As a developer, I want ordered responses and retries, so that stateful dependencies behave realistically.
6. As a reviewer, I want explicit ignore rules, so that dynamic field normalization is auditable.
7. As an operator, I want a reset between test runs, so that results are repeatable.
8. As a developer, I want safe permissive exploration, so that unknown calls are clearly unverified.
9. As a tester, I want recorded latency simulation, so that dependency timing can be exercised.
10. As an integrator, I want real fixture backend hooks, so that unsupported simulator semantics can use real services.

## Implementation Decisions

- Protocol adapter defines operation and canonical match fields; match exact or explicit predicates, not implicit fuzzy fallback.
- Strict mode: no match or multiple valid matches produces typed mismatch; never resolve genuine ambiguity by arbitrary order.
- Variables have declared type, source, scope (scenario/session), lifetime and missing-value behaviour; extraction failures are explicit; bounded declarative expressions only.
- Session state records response sequence and transition guards, scoped by run and session key; concurrency semantics and reset defined. Bound memory and TTL.
- Normalize only explicitly reviewed volatile fields; protect domain invariants from ignore rules. Preserve mapping provenance without original sensitive values.
- Permissive mode may select approved safe synthetic response but marks verification incomplete; egress still denied by default.
- Latency and error rules use seeded deterministic schedule with caps; do not claim full dependency implementation.
- Fixture backend lifecycle prepare/reset/verify/cleanup is separate, with isolated credentials and per-run identity.

- Use deterministic exact operation match then all configured predicates; disabled rules excluded, multiple matches are ambiguity even if responses identical. No implicit priority/fuzzy match. Default exact match of sanitized expected JSON, selected headers and query; ignores are explicit reviewed JSON Pointer paths.
- M1 variable subset: scalar string/boolean/number/null with exact typed substitution of complete JSON field, header or query value; JSON Pointer extraction; no template code or regex evaluation. Missing or multiple extraction is failure. Scope run/session, immutable bind unless explicit next transition.
- M1 state transition on matched request committed atomically per session before response write; response write failure is observed separately. Match uses run/session identifier carried via explicit mapping, not source IP. Ordered rules require named states; reset returns initial state. Parallel same-session state transitions serialized, interleaving-sensitive cases declared.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Mock endpoint seam: matching requests return expected response; near misses and equally valid candidates fail with safe diagnostics.
- **T02** — Run two sessions concurrently with distinct IDs; verify extraction, rebinding and sequence independence.
- **T03** — Attempt unbound variable, wrong type and unbounded expression; reject before unsafe side effect.
- **T04** — Repeat reset and retry; observe same deterministic state transitions and latency settings.
- **T05** — Unexpected mock request in permissive mode yields unverified result and no external call.
- **T06** — Use fixture backend with failed prepare; verify no replay and cleanup of owned resources.
- **T07** — Prior art: WireMock stateful scenarios, protocol conformance fixtures; test via client requests and public state summaries.

- **T08** — Two requests race on one single-use mock; exactly one transition consumed; other explicitly mismatches.
- **T09** — Verify JSON null vs missing, number vs string, whole-value substitution escaping, ignored invariant rejection and ambiguous matches.
- **T10** — Cancel response mid-write after transition; report consumed request and incomplete response, not silent rollback.

## Out of Scope

- General-purpose scripting, complete broker/database implementations, automatic inference of arbitrary hidden state.

## Further Notes

Decide limited expression grammar and maximum state cardinality before public schema freeze. Pair with SPEC-07 for the first vertical slice.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
