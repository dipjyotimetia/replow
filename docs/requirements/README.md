# Replow — engineering spec pack

Working name only. Greenfield planning baseline, 22 November 2026. v3 reviewed implementation baseline, not implemented or formally approved.

## How to use

Read the original [PRD v2](PRD-v2.md) and [domain glossary](GLOSSARY.md). Use the dependency index below to implement one vertical slice at a time. Each spec follows Matt Pocock’s [to-spec skill](https://github.com/mattpocock/skills/blob/main/skills/engineering/to-spec/SKILL.md), retrieved from GitHub (blob `3f52599ae2a4347aee5a07432c2707518e691a7f`). Adaptations: multiple local Markdown specs instead of publishing issues; no existing codebase or issue tracker supplied; testing seams and proposed decisions await review. Do not use `ready-for-agent` until seams and scope are approved and tracker setup is complete. Run `/setup-matt-pocock-skills` in the intended project to establish issue-tracker and triage conventions.

## Start here — v3 review

Read [REVIEW.md](REVIEW.md), [CONTRACTS.md](CONTRACTS.md) and [M1-IMPLEMENTATION.md](M1-IMPLEMENTATION.md) before coding. The [contract schemas and synthetic fixture](contracts/README.md) are validated examples of the proposed M1 core, not product tests. Cross-spec contracts resolve ambiguous v2 decisions. The original PRD is retained unchanged for provenance.

## Specification index

| Spec | Milestone | Hard prerequisites | Scope |
|---|---|---|---|
| [SPEC-01](specs/01-foundation.md) | M0–M1 | — | Core architecture, CLI and capability discovery |
| [SPEC-02](specs/02-security-policy.md) | M0–M1; continuous | 01 | Capture authorization, redaction and safe execution |
| [SPEC-03](specs/03-recording-store.md) | M1 | 01, 02 | Portable behaviour recording and snapshot storage |
| [SPEC-04](specs/04-capture-pipeline.md) | M0–M1 | 01, 02, 03 | Capture providers and normalized ingestion |
| [SPEC-05](specs/05-http-proxy.md) | M1 | 04 | HTTP/HTTPS recording, virtualization and replay |
| [SPEC-06](specs/06-simulation-state.md) | M1–M2 | 03, 02 | Strict mocks, variables and session state |
| [SPEC-07](specs/07-replay-assertions.md) | M1–M3 | 03, 06, 02 | Scenario replay, assertions and CI reports |
| [SPEC-08](specs/08-grpc-streaming.md) | M2/M6 | 04, 06, 07 | gRPC, HTTP/2 and streaming protocols |
| [SPEC-09](specs/09-kafka.md) | M2 | 04, 06, 07 | Kafka recording, event replay and broker virtualization |
| [SPEC-10](specs/10-pubsub.md) | M2 | 04, 06, 07 | Google Cloud Pub/Sub capture and simulation |
| [SPEC-11](specs/11-ebpf-tls.md) | M0 spike/M4 qualification | 04, 05 | Linux eBPF capture and TLS compatibility |
| [SPEC-12](specs/12-sdk-otel-causality.md) | M2–M3 | 04, 07 | SDK instrumentation, trace correlation and behaviour graph |
| [SPEC-13](specs/13-temporal-sut.md) | M0 spike/M3 | 07, 12 | Temporal workflow compatibility and fresh execution testing |
| [SPEC-14](specs/14-schema-state.md) | M2 schema/M6 state | 03, 06, 07 | Schema registry, database fixtures, CDC and storage dependencies |
| [SPEC-15](specs/15-differential.md) | M5 | 07 | Multi-version differential verification |
| [SPEC-16](specs/16-kubernetes.md) | M4 | 02, 07, 11 | Kubernetes and GKE capture and isolated test deployment |
| [SPEC-17](specs/17-cloud-platforms.md) | M0 spike/M2/M4; extensions M6 | 02, 05, 07, 10 | Cloud Run and managed cloud platform adapters |
| [SPEC-18](specs/18-load-resilience.md) | M5 | 07, 15 | Performance and resilience testing |
| [SPEC-19](specs/19-temporal-campaigns.md) | M5 | 07 | Optional durable campaign orchestration |
| [SPEC-20](specs/20-agent-interop.md) | M5 MCP/M6 extensions | 07, 12 | MCP, AI evaluation and contract interoperability |
| [SPEC-21](specs/21-control-plane-ui.md) | M4 store/M5 UI | 03, 07, 16, 17 | Self-hosted API, dashboard and shared operation |
| [SPEC-22](specs/22-quality-release.md) | M0–M6 continuous | — | Conformance, performance gates and open-source release |

## Implementation order and parallelism

M0 spikes are disposable feasibility investigations, allowed before full prerequisite specs. The dependency list governs production-quality implementation, not exploratory spikes. M1 local alpha is the first shippable vertical slice: foundation → policy → recording → capture → HTTP, with mock and replay developed together. Implement SPEC-06 and 07 synchronous subsets before integrating SPEC-05 release gate. M2 can run unary gRPC, Kafka and Pub/Sub streams of work in parallel once core contracts stabilize; schema resolver subset of SPEC-14 supports these adapters without waiting for full state fixtures. Schema-dependent broker tests depend on the M2 schema subset of SPEC-14; plain JSON fixtures do not. HTTP/2 eBPF qualification depends on SPEC-08 HTTP/2 decoding. Cloud Run minimal smoke profile can ship at M2; shared durable deployment qualification at M4. M3 adds causal SDK instrumentation and Temporal SUT. M4 qualifies Linux probes, Kubernetes and cloud operations. M5 introduces differential, load, optional Temporal campaigns, MCP and dashboard; M6 broadens protocol and cloud support. SPEC-22 is continuous: apply relevant gates as each slice ships. No promise of dates or all features in MVP.

## First implementation slices (M1)

| Slice | Relevant specs | Observable completion |
|---|---|---|
| A — Offline walking skeleton | 01, 02, 03, 04, 05 | CLI records a single synthetic HTTP request/response through explicit proxy; manifest is inspectable and sanitized. |
| B — Strict local reproduction | 05, 06, 07 | Run a recorded request against a candidate with one isolated dependency mock; unmatched calls fail and cannot escape allowed network. |
| C — Failure evidence | 02, 03, 04, 06, 07 | Redaction canary, truncated capture, ambiguous mock and cancellation all produce correct non-passing outcomes and reports. |
| D — Release evidence | 22, 01, 07 | Fresh-machine quickstart, JUnit/JSON, offline dependency checks and published compatibility limits. |

M1 does not require a Kubernetes operator, eBPF production qualification, Temporal service, database virtualization, web dashboard or AI. Each slice should be a small independently reviewable change, using the public CLI/HTTP seam first. Use failing acceptance tests, implement the smallest behavior that passes, then refactor without changing behavior. Do not write tests that require private module layouts.

The dependency graph below shows production prerequisites, not sequencing of individual PRs. Each spec can be split further into small end-to-end increments.

```mermaid
flowchart TD
  S1["01: foundation"]
  S2["02: security-policy"]
  S3["03: recording-store"]
  S4["04: capture-pipeline"]
  S5["05: http-proxy"]
  S6["06: simulation-state"]
  S7["07: replay-assertions"]
  S8["08: grpc-streaming"]
  S9["09: kafka"]
  S10["10: pubsub"]
  S11["11: ebpf-tls"]
  S12["12: sdk-otel-causality"]
  S13["13: temporal-sut"]
  S14["14: schema-state"]
  S15["15: differential"]
  S16["16: kubernetes"]
  S17["17: cloud-platforms"]
  S18["18: load-resilience"]
  S19["19: temporal-campaigns"]
  S20["20: agent-interop"]
  S21["21: control-plane-ui"]
  S22["22: quality-release"]
  S1 --> S2
  S1 --> S3
  S2 --> S3
  S1 --> S4
  S2 --> S4
  S3 --> S4
  S4 --> S5
  S3 --> S6
  S2 --> S6
  S3 --> S7
  S6 --> S7
  S2 --> S7
  S4 --> S8
  S6 --> S8
  S7 --> S8
  S4 --> S9
  S6 --> S9
  S7 --> S9
  S4 --> S10
  S6 --> S10
  S7 --> S10
  S4 --> S11
  S5 --> S11
  S4 --> S12
  S7 --> S12
  S7 --> S13
  S12 --> S13
  S3 --> S14
  S6 --> S14
  S7 --> S14
  S7 --> S15
  S2 --> S16
  S7 --> S16
  S11 --> S16
  S2 --> S17
  S5 --> S17
  S7 --> S17
  S10 --> S17
  S7 --> S18
  S15 --> S18
  S7 --> S19
  S7 --> S20
  S12 --> S20
  S3 --> S21
  S7 --> S21
  S16 --> S21
  S17 --> S21
```

See [traceability and release gates](TRACEABILITY.md) and [decision register](DECISIONS.md).
