# SPEC-18: Performance and resilience testing

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M5  
**Prerequisites:** SPEC-07, SPEC-15  
**PRD traceability:** PERF-01, RES-01; §7

## Problem Statement

Functional replay cannot reveal realistic burst load, queue lag or behavior under dependency failures. Uncontrolled load and timing changes can be unsafe.

## Solution

Offer bounded load profiles and seeded faults against isolated targets with accurate offered/achieved workload and outcome reporting.

## User Stories

1. As an SRE, I want recorded interarrival schedules, so that I can reproduce traffic shape.
2. As a performance engineer, I want open-loop and closed-loop modes, so that I can distinguish arrival pressure from concurrency.
3. As an operator, I want hard rate, concurrency and duration caps, so that load cannot exceed approved limits.
4. As a tester, I want dependency delays and error injection, so that retry and circuit breaker behavior can be verified.
5. As a QE engineer, I want broker duplicate and timeout faults, so that event-driven resilience can be tested.
6. As an SRE, I want offered vs achieved throughput, so that scheduler saturation is visible.
7. As a reviewer, I want latency histograms and deadline misses, so that tail performance is not hidden.
8. As a tester, I want seeded fault profiles, so that failures can be reproduced.
9. As an operator, I want immediate cancellation, so that unsafe test load stops quickly.
10. As an engineer, I want repeat trials and workload provenance, so that performance comparisons are meaningful.

## Implementation Decisions

- Open-loop schedules arrivals independently of completion and records missed/queued arrivals; closed-loop limits active sessions and records achieved rate. No unbounded catch-up burst.
- Profile carries warmup, duration, seed, rate, concurrency, payload size, recorded or synthetic shape and time scaling. Validate TTL/timer-sensitive semantics before scaling.
- Measure scheduling delay, service latency, throughput, errors and deadline misses; avoid coordinated omission by accounting for offered schedule. Histograms and percentiles include sample count and scope.
- Fault rules target approved mock or isolated dependency with type, scope, start/duration, probability/seed, maximum effect and expected assertions. Delay, timeout, reset, status errors and broker-specific failures where supported.
- Enforce independent safety caps below scheduler and egress policy SPEC-02; never target production. Cancel stops new work, drains or cancels bounded in-flight operations.
- Record load-generator resource saturation separately; invalid measurement marked inconclusive. Compare repeated trials under matched config; no claim of production equivalence.
- Use existing load-tool integration (e.g. k6) as optional export/backend where fidelity supported; no need to recreate full general load ecosystem.
- Faults and synthetic mutations labeled separately from observed behavior; preserve deterministic seeds and safe evidence.

- Define arrival schedule as absolute monotonic offsets, seed and iteration IDs. Offered = scheduled arrivals; account started, missed, queued-not-started and canceled; completed/error/in-flight are subsets of started. Report service latency and scheduled-to-completion latency separately. Bounded queue, no unbounded catch-up.
- Fault selection derived from seed + stable event/iteration ID; cap duration and count, never arbitrary host-wide fault. Separate observed failure from synthetic injection. Record actual applied fault and outcome.
- Before load gate, calibrate generator on no-op target; identify scheduler saturation and clock resolution. Compare matched conditions, sample size and multiple trials; no percentile from insufficient data without label.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Public load CLI seam: controlled target with known latency and capacity; report offered/achieved counts, misses, errors and histogram.
- **T02** — Overload target and generator separately; distinguish application saturation from scheduler constraint, no unchecked catch-up.
- **T03** — Run seeded delay/reset faults twice and compare applied fault identities and expected client outcomes.
- **T04** — Set time scaling incompatible with scenario deadline; reject or explicitly mark incomparable.
- **T05** — Cancel under load, enforce caps and observe zero post-cancellation new requests.
- **T06** — Attempt unauthorized target and dependency fault; no traffic to trap.
- **T07** — Prior art: k6 arrival-rate model, latency histogram/benchmark tools, repeatable fault proxy fixtures.

- **T08** — Inject scheduler stall and target stall separately; verify accounting totals, offered vs achieved, both latency distributions and inconclusive overloaded generator.
- **T09** — Cancel under bounded in-flight work; no new starts after cancellation accepted, all started work accounted.
- **T10** — Trigger fault cap and unauthorized fault; no additional injected effects or trap connection.

## Out of Scope

- Internet-scale distributed load service in initial release, production chaos, universal time scaling, accurate results without calibrated generator.

## Further Notes

Benchmark methodology and engineering thresholds in SPEC-22; load runner uses shared assertion/profile contracts.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
