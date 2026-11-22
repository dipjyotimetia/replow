# PRD traceability and milestone gates

All 21 PRD acceptance IDs are mapped below; mapping means planned coverage, not implemented or passed. SPEC-22 applies across all release gates.

| PRD requirement | Owning / supporting specs |
|---|---|
| CAP-01 | [04](specs/04-capture-pipeline.md), [05](specs/05-http-proxy.md) |
| CAP-02 | [11](specs/11-ebpf-tls.md), [16](specs/16-kubernetes.md) |
| CAP-03 | [05](specs/05-http-proxy.md), [11](specs/11-ebpf-tls.md) |
| CAP-04 | [08](specs/08-grpc-streaming.md), [12](specs/12-sdk-otel-causality.md) |
| CAP-05 | [09](specs/09-kafka.md), [10](specs/10-pubsub.md) |
| CAP-06 | [10](specs/10-pubsub.md), [17](specs/17-cloud-platforms.md) |
| REC-01 | [03](specs/03-recording-store.md), [04](specs/04-capture-pipeline.md) |
| REC-02 | [02](specs/02-security-policy.md), [03](specs/03-recording-store.md) |
| REC-03 | [12](specs/12-sdk-otel-causality.md) |
| SIM-01 | [02](specs/02-security-policy.md), [05](specs/05-http-proxy.md), [06](specs/06-simulation-state.md) |
| SIM-02 | [06](specs/06-simulation-state.md), [14](specs/14-schema-state.md) |
| SIM-03 | [06](specs/06-simulation-state.md), [14](specs/14-schema-state.md), [16](specs/16-kubernetes.md) |
| REP-01 | [05](specs/05-http-proxy.md), [07](specs/07-replay-assertions.md), [08](specs/08-grpc-streaming.md) |
| REP-02 | [07](specs/07-replay-assertions.md), [09](specs/09-kafka.md), [10](specs/10-pubsub.md), [12](specs/12-sdk-otel-causality.md), [13](specs/13-temporal-sut.md), [14](specs/14-schema-state.md) |
| REP-03 | [13](specs/13-temporal-sut.md) |
| DIFF-01 | [15](specs/15-differential.md) |
| PERF-01 | [18](specs/18-load-resilience.md), [19](specs/19-temporal-campaigns.md), [22](specs/22-quality-release.md) |
| RES-01 | [18](specs/18-load-resilience.md) |
| CI-01 | [01](specs/01-foundation.md), [07](specs/07-replay-assertions.md), [21](specs/21-control-plane-ui.md), [22](specs/22-quality-release.md) |
| MCP-01 | [02](specs/02-security-policy.md), [20](specs/20-agent-interop.md) |
| OPS-01 | [01](specs/01-foundation.md), [02](specs/02-security-policy.md), [16](specs/16-kubernetes.md), [17](specs/17-cloud-platforms.md), [19](specs/19-temporal-campaigns.md), [21](specs/21-control-plane-ui.md), [22](specs/22-quality-release.md) |

## Release gates

| Milestone | Required observable gate |
|---|---|
| M0 | Document proxy, Linux BPF, Cloud Run, Kafka/Pub/Sub and Temporal feasibility; mark unsupported findings. |
| M1 | Offline local HTTP capture → sanitized snapshot → strict mock → replay → JSON/JUnit; failed and incomplete fixtures nonzero; zero canary leaks/unauthorized connections in test suite. |
| M2 | Unary gRPC, Kafka and Pub/Sub example, isolated topics/subscriptions, schema resolver subset, minimal Cloud Run smoke. |
| M3 | Causal cross-protocol scenario, native Temporal incompatibility caught without activity execution, fresh isolated workflow and assertions. |
| M4 | Qualified Linux/TLS matrix, Kubernetes isolation, durable cloud recording, capture loss and security conformance. |
| M5 | Comparable differential outcomes, bounded load/faults, optional durable campaign recovery, scoped MCP, self-hosted UI/API. |
| M6 | Publish advanced protocol and cloud adapter conformance, state/CDC, contract candidates and AI evaluation limits; prioritize by adoption. |

## Secondary scope mapping

PRD §§3,11: streaming/GraphQL/SSE/WebSocket → 08; schema registry, DB/CDC/object state/config fingerprints → 14; additional brokers/cloud platforms → 09/10/17 as extension contracts (individual detailed adapter specs required before implementation); time/identity → 03/06/12; trace links → 12; coverage, synthetic cases, HAR, contracts, AI → 20; observability and UI → 21; license/governance/benchmark → 22. QUIC and advanced Kafka/AMQP transactions remain research.

## M1 executable acceptance mapping (proposed tests)

These IDs refer to [M1-IMPLEMENTATION.md](M1-IMPLEMENTATION.md). Traceability is planning coverage, not implementation evidence.

| Requirement | Acceptance IDs |
|---|---|
| CAP-01 | AC01, AC02, AC18, AC20 |
| CAP-03 (explicit TLS only) | AC19, AC20 |
| REC-01 | AC01, AC04, AC13 |
| REC-02 | AC03, AC12 |
| SIM-01 | AC05, AC07–09 |
| SIM-02 | AC10, AC17 (M1 subset) |
| REP-01 | AC05–08, AC11, AC14–16, AC23 |
| CI-01 | AC05, AC21–23 |
| OPS-01 | AC03, AC09, AC14–15, AC22 |

Other acceptance requirements are gated in their original milestones and are not considered satisfied in M1. M6 extension families require separate adapter slices and conformance before implementation; see REVIEW.md.
