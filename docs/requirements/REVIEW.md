# Replow v3 — implementation readiness review

Scope: original PRD v2 and all 22 spec files, glossary, decision register, traceability, dependency graph and test seams. This is a specification audit and revision, not validation of an existing implementation. Replow remains greenfield. All decisions are proposed until reviewed against the actual repo and M0 feasibility. Follow Matt Pocock's to-spec format; no issue tracker publication or ready-for-agent label has occurred.

## Findings and repairs

| Severity | Finding | Repair / qualification |
|---|---|---|
| Critical | Strict mocks did not specify how to stop SUT bypassing proxy | SPEC-02, 05, 16, 17; concrete internal network and trap tests, fail closed |
| Critical | Outcome precedence and cleanup failure unclear | CONTRACTS; explicit status table, JSON/JUnit, M1 AC23 |
| Critical | Snapshot digest, staged commit and durability unclear | SPEC-03; exact byte digests, immutable commit, verified fixture |
| Critical | Raw input could leak via paths, logs, metadata, unknown codecs | SPEC-02, 04; deny unknown, secret canary coverage expanded |
| High | Broker commit/ack, duplicate messages and delivery observations insufficiently precise | SPEC-03, 09, 10; durable receipt, contiguous offsets, logical identity vs observation |
| High | Temporal native history replay could be confused with fresh activity execution | SPEC-13, 19; sandboxed app runner, separate workflow test and scheduler |
| High | Cloud Run isolation and lifecycle assumptions | SPEC-17; explicit port, IAM/egress, job retry, durable receipt |
| High | BPF syscall/TLS loss and version support unqualified | SPEC-11; return counts, ABI matrix, gap/expiry tests |
| High | Async absence and causal assertions weak | SPEC-07, 12; authoritative bounded windows, correlation provenance |
| High | M1 scope lacked a complete runnable scenario and public contracts | M1-IMPLEMENTATION, CONTRACTS and six core JSON schemas |
| High | M2 adapter schema and M4 HTTP/2 prerequisites hidden | conditional dependency entries in spec-index; avoid whole-spec cycles |
| Medium | Stateful matching, comparison and load scheduling ambiguous | SPEC-06, 15, 18; deterministic match, typed variables, outcome transitions, accounting |
| Medium | MCP, UI and shared deployment insufficient threat cases | SPEC-20, 21; scoped approvals, path/Origin/idempotency tests |
| Medium | Benchmarks and release qualification could be mistaken for evidence | SPEC-22; documented denominator, evidence manifest and not-run flags |

## What is ready to begin and what remains conditional

- M1 tracer bullet: specific proposed contracts and 23 acceptance vectors. Start with A after validating M0 toolchain and proposed test seam. Core JSON examples are intentionally a subset; freeze further public fields as each vertical slice needs them (variables/state, proxy routing, structured errors, policy filters). Do not invent unreviewed semantics or treat the schema examples as the only required behavior. No implementation test yet run.
- M2–M5: implementation decisions tightened, but exact dependency versions, platform matrix, provider compatibility and real integration evidence require M0/Mx spikes. Each slice gets its own contract fixtures and explicit approval before qualifying support.
- M6: additional protocols and managed platforms are scoped extension families, **not complete implement-now protocol specs**. Split into individual specs before coding (streaming gRPC; GraphQL; SSE/WebSocket; PostgreSQL/Redis fixtures and protocol subset; CDC; MySQL/MongoDB; object storage; NATS/RabbitMQ; AWS messaging/workflows/compute; GCP tasks/events/workflows; Azure messaging/compute; Cloudflare Workers; Dapr; contracts/HAR; LLM evaluation). Do not advertise features merely because an adapter interface exists. QUIC and advanced broker transaction simulation remain research. This prevents speculative requirements and scope explosion.
- Open M0 decisions: pinned supported Go/toolchain versions, reference Linux test network and isolation validation, proxy+BPF feasibility, real Kafka/Pub/Sub and Temporal SDK spike, initial BPF kernel/TLS matrix, formal seam approval. For M1 only Go/toolchain and local environment are blocking; other spikes block their respective adapters, not initial proxy.
- Public launch: name/license clearance, actual benchmark and security evidence, support matrix, signed release. No absolute security or complete production fidelity claim.

## External technical verification

Reviewed authoritative documentation during this revision (22 November 2026):

- [Cloud Run container contract](https://docs.cloud.google.com/run/docs/container-contract): single ingress container, port bind, disabled eBPF/privileged mode, ephemeral memory-backed filesystem, CPU lifecycle and worker/jobs distinction. SPEC-17.
- [Pub/Sub emulator](https://docs.cloud.google.com/pubsub/docs/emulator) and [exactly-once delivery](https://docs.cloud.google.com/pubsub/docs/exactly-once-delivery): emulator is not production-equivalent; schema/IAM limitations; exactly-once requires supported pull/region semantics. SPEC-10.
- [franz-go](https://github.com/twmb/franz-go) and [transactions](https://github.com/twmb/franz-go/blob/master/docs/transactions.md): Go Kafka client capability does not qualify a fake broker; real fixture required. SPEC-09.
- [Temporal Go testing](https://docs.temporal.io/develop/go/best-practices/testing-suite) and [Go SDK WorkflowReplayer](https://pkg.go.dev/go.temporal.io/sdk/worker): app-owned registration/replayer and history compatibility, separate execution testing. SPEC-13/19.
- [Linux BPF ring buffer](https://docs.kernel.org/bpf/ringbuf.html): reservation can fail when full, no blocking; scoped loss counters needed. SPEC-11.

## Static validation actually performed

- 22 specs with all seven named template headings (Out of Scope and Further Notes separate); 226 user stories; 224 numbered testing decisions. Not all testing decisions are executable tests; prior art entries are included in the count.
- 21 PRD requirement IDs mapped to valid specs; acyclic hard prerequisite graph; unique per-spec testing IDs; relative Markdown links verified.
- Six JSON schemas validated against Draft 2020-12; nine example objects validate, four negative examples rejected. Synthetic checkout manifest, policy, scenario, segment and blob hashes and lengths checked. Illustrative report is not actual test evidence.
- 23 M1 acceptance vectors mapped to requirements. No Go build, runtime, security or cloud conformance test has been executed. No guarantees of defect-free implementation.
