# Replow (working name) — Product Requirements Document v2

**Status:** Draft for engineering review | **Date:** 22 November 2026 | **Supersedes:** TraceForge PRD v1 and language/platform reassessment.  
**License:** Apache-2.0 for userspace and specification; compatible explicitly identified kernel-probe and dependency licenses.  
**Tagline:** Record. Replay. Verify.  
**Naming:** Replow is provisional; alternatives Causo, Repliq, Runback, Reprova, Replix, Retape and Evtap. Formal trademark, registry, GitHub and domain clearance remains open.

## 1. Executive summary

Build a fully open-source, local-first application behaviour capture, simulation and verification platform. Record real interactions across APIs, messaging, workflow engines and stateful dependencies; convert them into sanitized, versioned, portable scenarios; reproduce them in isolated environments; verify functional, temporal, performance and resilience properties. Support a single binary for local use, Linux eBPF capture where authorized, portable explicit proxies and SDK instrumentation, and managed serverless deployments. No vendor sign-in, mandatory hosted service or LLM.

This is not a claim to reproduce arbitrary system state or to perfectly simulate production. The product must expose coverage, uncertainty and the fidelity of each adapter. Its durable differentiator is a public behavioural interchange format plus causal, asynchronous workflow assertions and reproducible release evidence. 

### Architecture decisions

- Go for userspace, SDK, proxy, CLI, control plane, replay, storage, protocol engines and orchestration; C/Clang CO-RE for Linux BPF, cilium/ebpf and bpf2go for loading. TypeScript for optional embedded UI. Rust only after a measured bottleneck justifies another language.
- Capture providers, protocol codecs, replay drivers, verification logic and deployment adapters are distinct interfaces.
- Temporal is both a system-under-test integration and an optional durable execution backend for multi-stage testing campaigns. It is not a mandatory runtime.
- Real test infrastructure is preferred when simulator fidelity is insufficient. Do not build complete database, Kafka or Temporal servers from scratch.
- All capture is authorized and scoped. Raw payloads are ephemeral and sanitized before persistence, export or AI exposure. Replay defaults to isolated non-production targets and deny-by-default egress.

## 2. Users, value and competitive baseline

| Persona | Problem | Outcome |
|---|---|---|
| Developer | Cannot easily reproduce a distributed failure | Run reviewed scenario locally without production credentials |
| QE | Manual fixtures drift from actual behaviour | Repeatable API, event and workflow assertions in CI |
| SRE | Difficult to reproduce bursts, retries and failures | Controlled performance and fault scenarios |
| Platform engineer | Inconsistent testing infrastructure | Reusable deployment policies and self-hosted datasets |
| AI coding agent | Insufficient evidence to verify code changes | Scoped access to sanitized tests and deterministic results |

Speedscale and ProxyMock already offer capture, mocking, replay, performance testing, agent integration, Kafka and session workflows [1–3]. Speedscale BYOC still requires its service connectivity [2]. Keploy is an important open-source peer. Other useful references: WireMock, Testcontainers, k6, Grafana Beyla, OpenTelemetry, Temporal SDK test suites. Do not infer competitor gaps merely from unreviewed documentation. Validate comparative claims with a published feature/conformance matrix, not marketing claims.

## 3. Scope and release priorities

P0 = design commitment and foundational releases; P1 = follow-on once core is stable; P2 = extension; R = research. P0 is not a promise that every listed feature ships in the first binary.

| Area | Priority | Scope |
|---|---|---|
| HTTP/1.1, HTTPS, HTTP/2, unary gRPC | P0 | Capture, decode, mock, replay; TLS support matrix |
| Kafka | P0 | Independent consumer capture, event replay, real broker, limited fake |
| Google Cloud Pub/Sub | P0 | Recording subscription, push capture, emulator, event assertions |
| Temporal | P0 design, P1 full integration | History import, SDK replay gate, activity tests, isolated workflow tests |
| Local, Docker, Kubernetes/GKE, Cloud Run | P0 | Portable profiles, Linux sensor, explicit serverless capture |
| PostgreSQL, Redis | P1 | Protocol subset, fixtures and real test backends |
| GraphQL, SSE, WebSocket, gRPC streaming | P1 | Stream frames, lifecycle and semantic replay |
| AWS Lambda, ECS/Fargate, SQS/SNS, EventBridge, Step Functions | P1 | Provider adapters; explicit instrumentation; limited first-class semantics |
| Cloud Tasks, Eventarc, Cloud Run functions, Workflows | P1 | Trigger envelope and task/workflow semantics, not full cloud emulation |
| NATS JetStream, RabbitMQ, Azure Service Bus/Event Hubs | P2 | Broker-specific capture and replay |
| MySQL, MongoDB, DynamoDB, Firestore, object storage | P2 | API/SDK capture, fixture drivers and scoped emulators |
| Cloudflare Workers, Azure Functions/Container Apps, Dapr | P2 | Runtime-specific wrappers and routing, no universal kernel capture |
| AI/LLM APIs, MCP tool calls, agent runs | P1 | Sanitized tool traces, deterministic stub mode, live evaluation separate |
| AMQP transactions, Kafka transactions, QUIC/HTTP3 | R | Explicit compatibility and correctness evaluation |

## 4. Acceptance requirements

| ID | Requirement | Release gate |
|---|---|---|
| CAP-01 | Explicit local reverse/forward proxy | Record one inbound and one outbound HTTP exchange; preserve binary payload and error metadata where safe |
| CAP-02 | Linux eBPF passive provider | Supported Linux kernel matrix; PID/cgroup identity, loss counters and clean detach |
| CAP-03 | TLS capture | Versioned supported library matrix; unsupported connections marked incomplete; no universal plaintext claim |
| CAP-04 | SDK hooks | Go HTTP and gRPC middleware + messaging hooks; documented overhead and wrapper semantics |
| CAP-05 | Broker capture | Kafka dedicated group and Pub/Sub dedicated subscription; source consumer/subscriber not disturbed |
| CAP-06 | Cloud Run | Demonstrate explicit ingress proxy and Pub/Sub push recorder with durable sanitized storage |
| REC-01 | Portable snapshot | Versioned schema, checksums, provenance, coverage flags, immutable manifest |
| REC-02 | Privacy | Known credential/PII canaries absent in persisted data, logs, errors, reports and exports |
| REC-03 | Causality | Trace links, session keys and reviewed inferred links, each with provenance |
| SIM-01 | Strict dependency simulation | Unmatched requests fail; no accidental external fallback; ambiguous match reported |
| SIM-02 | Stateful interactions | Typed variables, extraction/rebinding, per-session state, bounded lifetimes |
| SIM-03 | Real fixture provisioning | Disposable test broker/database/worker; deterministic cleanup and namespace separation |
| REP-01 | Functional replay | Report pass, fail, inconclusive, infrastructure error separately |
| REP-02 | Event assertions | Expected message contents/count/order, duplicates, deadline and eventual outcome |
| REP-03 | Workflow assertions | Import histories; app-owned SDK runner reports compatibility; isolated fresh execution for side effects |
| DIFF-01 | Differential replay | Same immutable snapshot and matched test settings across baseline/candidate; classify regression sources |
| PERF-01 | Load replay | Open/closed-loop schedulers; record offered vs achieved rate, misses and latency distributions |
| RES-01 | Fault injection | Only authorized isolated environment; delay, timeout, reset, response errors, broker retries |
| CI-01 | CLI & CI | Exit codes, JSON/JUnit reports, usable offline quickstart |
| MCP-01 | Agent access | Read-only defaults, scoped execution approval, audit, no secrets or arbitrary network access |
| OPS-01 | Self-host | No mandatory vendor account, telemetry or external service |

## 5. System architecture

```mermaid
flowchart TD
  A[Linux / Kubernetes] --> B[eBPF capture]
  C[Cloud Run / managed containers] --> D[Explicit proxy / SDK]
  E[Kafka / PubSub / Temporal] --> F[Broker / history adapters]
  G[Local / Docker] --> D
  B --> H[Bounded capture pipeline]
  D --> H
  F --> H
  H --> I[Protocol decoding and redaction]
  I --> J[Normalized events and causal links]
  J --> K[Immutable snapshot store]
  K --> L[Mock / fixtures]
  K --> M[Replay scheduler]
  L --> M
  M --> N[Assertions / differential / performance]
  N --> O[CLI / CI / UI / MCP]
  P[Optional Temporal campaign controller] --> M
```

Use a modular monolith with in-process interfaces. Split deployments only for privilege separation, scale or resilience requirements. Capture agent should be independently deployable; local CLI uses the same core packages as the control plane. Export runtime and infrastructure telemetry through OpenTelemetry. Store a compact SQLite index plus sanitized content-addressed compressed payloads locally; shared mode uses object storage (GCS/S3/Azure Blob) and optional PostgreSQL. Atomic manifest commit only when segments and checksums are present. SQLite on ephemeral serverless storage is a cache, not the source of truth.

Proposed Go interfaces: CaptureProvider (capabilities, start, stop, health), ProtocolAdapter (decode, redact, match, normalize), ReplayDriver (prepare, execute, observe, cleanup), StateProvider (seed/reset/verify), SnapshotStore (put/get/commit), Scheduler (submit/cancel/status), AssertionEvaluator. Version external adapter interfaces; avoid native Go plugins due to portability constraints; use subprocess/gRPC or WASM later. Enforce trust boundary and resource limits for all external adapters.

### 5.1 Linux capture and TLS

Tracepoints and socket lifecycle hooks identify streams, processes and containers. fentry/fexit or kprobes observe supported send/receive calls; capture is bounded by length and policy. Uprobes/uretprobes on supported user-space TLS libraries may expose plaintext. Reassemble stream framing, handle partial reads/writes, direction, sequence and multiplexed HTTP/2 streams; deduplicate if multiple providers observe the same exchange. XDP/TC optional for packet diagnostics, not universal application decoding. Kernel ring-buffer saturation must never block application's network operations. Drop counts per workload/protocol, sampling and truncation travel with every snapshot.

CO-RE requires compatible kernel BTF, hooks and privileges. Scope by authorized cgroup/process; capability probe first and fall back to proxy when unsupported. Go TLS and OpenSSL version/architecture support must be tested; JVM, Node, .NET and rustls may require SDK/runtime agent or explicit proxy. TLS interception requires explicit trust configuration; never bypass validation or export private keys. No eBPF inside Cloud Run [4].

### 5.2 Language ADR

Go selected over Rust because most work now concerns cloud SDKs, protocol adapters, broker clients, orchestration, operators, CI and concurrency. cilium/ebpf plus small C probes covers kernel integration. Go's GC and allocation costs require bounded buffers, allocation profiling and measured p99 latency. Rust remains technically viable (Aya, libbpf-rs, Tokio, Hyper, Tonic, rdkafka), but two runtimes increase maintenance. Reassess only when profiling demonstrates a hotspot and a Rust prototype materially improves end-to-end targets without correctness or distribution regressions.

| Component | Candidate technology |
|---|---|
| Kernel | cilium/ebpf, bpf2go, Clang/LLVM |
| HTTP/gRPC | net/http, httputil, grpc-go, protobuf-go |
| Kafka | franz-go/kmsg/kfake + real test broker |
| Pub/Sub | cloud.google.com/go/pubsub/v2 + emulator |
| Temporal | go.temporal.io/sdk + app-owned SDK test harness |
| SQL/Redis | pgx/pgproto3, go-redis |
| Cluster | client-go, controller-runtime, Helm |
| CLI/API/UI | Cobra, net/http, React/TypeScript, go:embed |
| MCP | Official Go SDK, policy layer |
| Fixtures | Testcontainers-go or external deployment driver |
| Telemetry | OpenTelemetry Go + Prometheus |
| Release | GoReleaser, signed artifacts and SBOM |

## 6. Behaviour recording specification

Separate immutable event records from scenario selection, expected assertions and environment mappings. Every event carries schema version, ID, source workload and version, provider, protocol, phase (request, response, publish, deliver, ack, signal, activity, timer, etc.), wall and monotonic timestamps where available, clock domain, observed attributes, sanitized payload reference, trace context, correlation evidence, redaction policy and completeness. Model edges as typed links, not just parent IDs: request-response, publish-deliver, happens-before, workflow-parent, retry-of, derived-from. Unknown or inferred edges are explicit; cross-host timestamps are not proof of causality.

```yaml
version: behaviour/v1alpha1
snapshot: sha256:example
scenario: order-fulfilment
sources:
  - service: orders
    platform: cloudrun
  - service: payment-worker
    platform: kubernetes
coverage:
  status: partial
  missing: [subscriber-ack-state]
steps:
  - id: create-order
    driver: http
    request: {method: POST, path: /orders}
    extract: {orderId: '$.id'}
  - id: order-event
    driver: pubsub
    after: [create-order]
    expect: {topic: orders-created, within: 5s, count: 1}
  - id: payment-workflow
    driver: temporal
    after: [order-event]
    expect: {workflowType: PaymentWorkflow, status: completed, within: 30s}
  - id: payment-event
    driver: kafka
    after: [payment-workflow]
    expect: {topic: payments-completed, count: 1}
```

Illustrative schema only. A partial recording cannot pass a required assertion whose evidence is missing. Record original and remapped IDs separately, preserve stable equality using scoped tokenization, and treat redaction-induced differences explicitly. Dataset selection must preserve whole sessions or causal closures where possible. Use typed variables and declarative expressions with bounded execution; no arbitrary embedded shell commands.

## 7. Replay, virtualization and verification

- Inbound workload replay drives recorded entry points; dependency virtualization handles application outputs. Do not independently reinject a recorded downstream event if the current application already produces it; select the scenario boundary to avoid duplicate effects.
- Mock matching: protocol, operation, canonicalized request, relevant headers/fields, session key and explicit variable constraints. Stable tie-break not enough for genuine ambiguity: fail strict mode and expose candidates. Optional permissive mode marks unmatched behaviour as unverified and still denies unauthorized egress.
- Replay levels: exact bytes where appropriate; semantic payload matching; causal workflow/invariant assertions. Compare JSON structurally, protobuf via descriptors, SQL through limited parsers, binary via hash. Normalize dynamic fields only by explicit reviewed policy.
- Real test dependencies: seeded disposable instances, fixture import/export, end-state observations and cleanup. Do not claim traffic-derived snapshots contain all database state. External systems' hidden state needs explicit synthetic fixtures or safely approved snapshots.
- Asynchronous assertions: bounded eventual consistency, partial ordering, event count, idempotency, dead-letter arrival, compensation completion and no unexpected side effects. distinguish failed expectation from missing capture and infrastructure failure.
- Differential: same scenario, equivalent fixture and dependency settings, replay seed, target build identities and policies. Report body/schema/contract, event, workflow, state and latency differences. Baseline behaviour is not automatically correct; reviewed business invariants override observed bad behaviour.
- Performance: preserve recorded interarrival and burst shape, session concurrency and dependency latency; offer open and closed loop, rate caps, warmup, time scaling where safe, percentile/histogram output and achieved load. Avoid coordinated omission and compare repeated trials. Fault profiles are scoped, seeded and auditable. Time scaling must not invalidate TTL or workflow semantics.

## 8. Kafka and Pub/Sub

### Kafka

Use dedicated consumer group for independent recording with read-only ACLs; never join production consumer group. Capture topic, partition, offset, key, headers, timestamps, codec and payload schema if authorized. A passive consumer cannot see actual app commits, processing failures or transactions; SDK/protocol hooks add this evidence. Kafka proxy must handle advertised listeners, broker discovery, correlation IDs, SASL/TLS without persisting secrets; support versions via conformance tests. Replay into isolated topics and groups, explicit partition mapping, schema registry compatibility (Avro/Protobuf/JSON), regenerated offsets and producer IDs. kfake supports lightweight protocol tests [5]; real isolated Kafka for group/rebalance/transaction semantics. Exercise duplicate/out-of-order within legal constraints, lag, poison event, restart, throttling, retries, transaction abort and idempotency. Do not promise identical broker offsets or globally ordered delivery.

### Google Cloud Pub/Sub

Dedicated recording subscriptions consume independently; do not alter original subscription or ack deadlines. Use authenticated push recorder or streaming pull worker. Capture topic/subscription, messages, attributes, ordering keys, observed timestamps, delivery attempt and acknowledgment evidence where available. Acks, nacks and deadline extensions of the actual subscriber require its hooks/interactions. Initial replay uses Google emulator or explicitly isolated real project. Emulator supports many delivery features but lacks IAM and some schema/retention behaviours [6]; cloud conformance tests for those features and exactly-once delivery. Never copy source ack IDs or assume push is exactly-once. Replay original message IDs as correlation metadata only; provider generates new IDs.

## 9. Temporal integration (P0 architecture, P1 full support)

### Mode A: Workflow compatibility / history replay

Read authorized Temporal execution history via SDK/client or imported files, capture workflow type, task queue, run/workflow ID mapping, signals, updates, timers, activity outcomes/retries, child workflow and completion events where visible. Preserve event ordering and payload codec metadata; redact carefully because modifying branches/commands can invalidate history. Store redacted projection for inspection and only explicitly approved compatible history fixtures for SDK replay. If safe redaction is incompatible, use synthetic representative histories or an approved isolated runner with restricted input; do not persist unredacted sensitive histories in the default store.

Temporal's native history replay runs registered workflow code against past history to validate deterministic compatibility; recorded activity results are reused rather than invoking activity side effects [7,8]. The candidate app must supply its workflow definitions, data converters/codecs and matching SDK. A Go-based tool cannot replay arbitrary Java/TypeScript/Python workflow code by itself. Define a runner contract returning structured pass/fail/inconclusive; Go runner first, other SDK harness templates later. CI selects representative open and closed histories; fail compatibility regression, report missing codecs/type definitions separately.

### Mode B: Fresh execution / integration and activity virtualization

Start new executions in isolated namespace/server with fresh IDs, test-only queues, registered candidate workers and explicitly routed dependencies. Drive approved starts/signals/updates, assert statuses/results, activity calls, retry outcomes and downstream events. Support mock or replaced activities via app-owned SDK test harness, or real activities against Replow dependency mocks. Test cancellation, compensation, timers, heartbeat timeout, continue-as-new, child workflows, signal/update ordering and worker version changes. Time skipping belongs to supported SDK test environments; real broker/database/network operations are not universally accelerated. Test suites must distinguish native history compatibility from new execution behaviour. History alone does not capture all activity external calls; merge proxy/SDK/broker recordings using trusted correlation.

### Mode C: Optional Replow campaign orchestration

Default local bounded Go scheduler works without Temporal. Optional Temporal backend coordinates multi-hour capture/import, fixture provisioning, parallel replays, approvals, result aggregation, retry/cleanup and cancellation. Keep large snapshots/results in object storage, pass only IDs and digests through workflow history. Activities execute network/IO and are idempotent with stable keys; heartbeat, timeouts and safe compensation are explicit. Never retry non-idempotent target operations blindly. Record campaign state transitions independently of system-under-test history. Support local Temporal dev server for integration tests and user-supplied self-hosted/cloud Temporal for shared mode; do not implement durable execution from scratch. Workflow versioning and continue-as-new require tests; cost and external dependency are opt-in.

## 10. Platform adapters and deployment

| Platform | Capture | Replay/deployment |
|---|---|---|
| Linux VM/Docker | eBPF, proxy, SDK | Binary, Compose, test containers |
| Kubernetes/GKE | Scoped node sensor on supported nodes, namespace sidecar, SDK | Helm, test Jobs, NetworkPolicy, disposable namespaces |
| Cloud Run | Explicit ingress proxy/sidecar, SDK, authenticated broker push | Service for API/mock, Jobs for finite replay, worker pool or persistent worker for long-running pull |
| Lambda/Cloud Run functions | SDK/wrapper, trigger events, configured dependency endpoints | Test function or container, isolated event bus |
| Fargate/managed containers | Sidecar where available, SDK, broker capture | Isolated task/service |
| Cloudflare Workers | Fetch/event wrappers, test bindings | Local runtime or test deployment; no Linux hooks |

Cloud Run ingress container listens on configured port; application sidecar communicates over localhost. Egress is explicit endpoint/proxy configuration, not transparently intercepted. eBPF is unsupported even on second-generation runtime [4]. Handle request CPU allocation, cold starts, autoscaling, ephemeral disk, bounded memory and interruption. Commit sanitized batches durably before acknowledging broker delivery, use deduplication because retries may occur, and do not rely solely on shutdown flush. Separate recorder identity, replay identity and workload credentials. Cloud Run replay runner Jobs have no service ingress requirement; use authorized target identities and service URLs. Kafka continuous consumption needs appropriate always-running compute and broker networking. Avoid placing full Kafka or Temporal servers inside stateless services. Default cloud profile: GCS + Cloud Run + IAM, no required GKE or persistent database.

Kubernetes CRDs envisioned: CapturePolicy, Recording, ReplayRun, MockService. Node sensor separate from API with minimally scoped privileges, verified kernel support and explicit operator approval. CRD policies enforce namespace selectors, max duration/bytes, redaction, isolation, budgets and finalizers. NetworkPolicy requires enforcement by CNI; supplement with denied credentials and explicit route controls. Never assume policy alone guarantees egress isolation.

## 11. Other missing capabilities

| Capability | Requirement and rationale |
|---|---|
| Schema registry | Decode Kafka/PubSub/Protobuf using approved descriptors, preserve schema versions, check compatibility |
| Data state / CDC | Fixture seeding and state assertions first; optional Debezium/CDC adapter with strict privacy; CDC is not a full DB snapshot |
| Time and identity | Record clock domains and timing; deterministic seed, ID rebinding and per-session synthetic credentials |
| Distributed tracing | OTLP import and trace links; traces alone do not imply complete payloads |
| Test coverage | Map operations, scenarios, error classes and event edges; identify blind spots, sampling bias and stale datasets |
| Mutation and fault generation | Generate candidates for duplicates, boundary values and dependency failures; label synthetic vs observed |
| Contract interoperability | OpenAPI, AsyncAPI, Arazzo and CloudEvents import/export; inferred schemas require review |
| Feature flags/config | Capture safe configuration fingerprints; replay across documented variations, never secret values |
| Object storage/file dependencies | Record approved API operations and checksums; fixtures in isolated storage; no indiscriminate filesystem snapshots |
| AI/agent evaluation | Record safe LLM/tool interactions with model/config provenance; stub deterministic responses, evaluate live runs statistically with cost limits; no automatic truth claims |
| Browser/mobile/API clients | HAR import and API collections later; no full browser automation engine by default |
| CI/CD | GitHub Actions examples, JUnit/SARIF where appropriate, provenance, release gates and reproducible failure bundles |

## 12. Security and operations

Threat model: privileged sensing, overbroad traffic scope, PII/credentials in records, malicious payloads/plugins, cross-tenant access, production replay and side effects, replay storms, distributed campaign retry effects. Require workload owner authorization, short-lived capture policy, endpoint/topic allowlists, exclusions and data budgets. Redact authorization headers, cookies, sensitive fields and cloud tokens before any durable sink; encrypted or unknown formats default metadata-only or reject. Scoped keyed pseudonymization where equality is necessary; no reversible public mapping. Do not log raw errors containing payloads. Audit policy change, capture, import, sharing, replay, export and deletion. Encrypt data in transit and configure at-rest encryption; retention/TTL and cascading deletion of derived artifacts. RBAC and separation of recorder/operator/reviewer/runner. No cloud telemetry by default.

Strict replay requires isolated hostname/IP/project/namespace mappings, fresh test credentials and deny-by-default egress enforced below application where feasible. Check redirects, DNS rebinding, metadata endpoints, cloud API projects and broker discovery. Disallow production destinations by policy; fail closed when unable to enforce. Bound concurrency, rates, duration, storage and cloud spend. MCP treats recordings as untrusted data (prompt injection), read-only default, typed tool schemas, explicit scopes, confirmation for external changes, execution budgets, deny secret retrieval and arbitrary shell/network calls. Sign releases, generate SBOM, audit licenses and dependencies, fuzz protocol decoders.

## 13. CLI and repository

```sh
replow doctor
replow record --provider proxy --policy capture.yaml
replow record --provider ebpf --pid 1234 --policy capture.yaml
replow record --provider kafka --profile test.yaml
replow record --provider pubsub --profile test.yaml
replow import temporal-history ./history.json --policy import.yaml
replow inspect ./snapshot
replow mock --snapshot ./snapshot --strict
replow replay --scenario order.yaml --profile local.yaml
replow verify temporal --history ./fixture.json --runner ./workflow-test-runner
replow diff --scenario order.yaml --baseline old.yaml --candidate new.yaml
replow load --scenario order.yaml --profile load.yaml
replow campaign run --scheduler temporal --profile campaign.yaml
replow mcp
replow ui
```

Proposed command surface; not implemented.

```text
cmd/replow/
internal/capture/{proxy,ebpf,sdk,broker,history}/
internal/protocol/{http,grpc,kafka,pubsub,postgres,redis}/
internal/behaviour/{schema,correlation,variables}/
internal/engine/{mock,replay,diff,assert,load,fault}/
internal/workflow/temporal/
internal/scheduler/{local,temporal}/
internal/platform/{local,docker,kubernetes,cloudrun}/
internal/state/
internal/store/{filesystem,sqlite,object}/
internal/{policy,redaction,api,mcp}/
pkg/{sdk,recording,adapter}/
bpf/  spec/  web/  deploy/  examples/  tests/  docs/
go.mod  LICENSE  NOTICE  SECURITY.md  CONTRIBUTING.md
```

## 14. Milestones and quality gates

| Milestone | Scope | Exit gate |
|---|---|---|
| M0 feasibility | Proxy vertical slice, C/Go eBPF spike, Cloud Run sidecar and push experiment, Kafka/PubSub fixture spike, Temporal native runner experiment | Demonstrated end-to-end paths and constraints; ADRs signed off |
| M1 local alpha | HTTP record/mock/replay, sanitized snapshot, strict egress, JUnit | Quickstart under 10 min on documented environment; reproducible test fixture |
| M2 distributed beta | Unary gRPC, Kafka event replay and Pub/Sub emulator + Cloud Run profile | Cross-protocol sample uses same snapshot format; broker isolation verified |
| M3 workflow beta | Temporal history import/SDK compatibility gate; fresh workflow test harness; causal assertions | Candidate incompatibility detected, activity not reexecuted on history replay, fresh integration tested |
| M4 cloud-native v1 | Qualified Linux eBPF, Kubernetes policies and deployment, GCS/S3, replay Jobs, CI evidence | Kernel/TLS compatibility matrix; privacy and isolation tests, soak benchmark |
| M5 advanced | Differential, performance, resilience, MCP, optional Temporal campaigns, UI | Reproducible reports and cancellation/retry/cleanup tests |
| M6 ecosystem | Advanced streaming, database fixtures, additional cloud adapters, contract export and AI eval | Protocol-specific conformance and adoption-driven prioritization |

For solo maintainer, ship M1 before broad adapters; M0 spikes can run in parallel but avoid a full control plane. First credible release is local HTTP + documented limitations; do not wait for all planned integrations. No committed dates. 

### Measurable engineering gates (targets, not results)

Document CPU, OS/kernel, versions, payload, concurrency, TLS, storage, sampling, hardware and baseline. HTTP proxy target 10k RPS on a defined small-payload local benchmark; p99 added latency under 2 ms there, capture p95 overhead no more than 5% in a qualified benchmark, 99% supported fixture event capture and repeatability, idle RSS under 100 MB for a defined local mode. Kafka target 50k small events/sec under specified broker/codec/storage configuration. Capture drops and data incompleteness measured and surfaced; security canaries and unauthorized replay connections zero in test suite. Validate with Go benchmarks, pprof, race detector, fuzzing, protocol fixtures, real broker and emulator matrix, Kubernetes integration and Cloud Run smoke tests. Use measurement before optimizing or porting to Rust.

## 15. Risks and decisions

| Risk | Mitigation |
|---|---|
| Scope explosion | M1 narrow, protocol priorities driven by real adoption; separate contracts |
| TLS/runtime incompatibility | Feature discovery, proxy/SDK fallback, support matrix |
| Incorrect async causality | Explicit instrumentation and confidence; no false assertion from timing alone |
| Simulation drift | Real backends and replay conformance; publish supported subset |
| Temporal replay confused with rerunning activities | Separate native history gate and fresh execution; SDK-specific harness |
| Sensitive histories and message data | Default sanitize/drop, approved safe fixtures only, scoped storage |
| Unreliable serverless background work | Durable sanitized commits, bounded request handling, worker deployments |
| Cost/privilege overhead | Local-first, capture budgets, explicit IAM and minimal privileges |
| False passing tests | Inconclusive category, coverage checks, reviewed invariants and strict egress |
| Name conflicts | Clearance before public launch; working name only |

Open decisions: minimum supported Linux kernel/distributions; specific TLS probe versions; public schema format and versioning; SQLite driver; cross-language SDK runner contract; capture retention default; benchmark environments; object store compatibility; licensing and naming clearance. Maintain ADRs, public roadmap, SECURITY.md, contribution guide and code of conduct. All core capabilities open source; optional external managed services remain optional. Use clean-room protocol specifications and licensed components; do not copy proprietary source or brand assets.

## 16. References and verification notes

Official sources reviewed for key architectural constraints on 22 November 2026:

1. ProxyMock overview: https://docs.speedscale.com/proxymock/
2. Speedscale setup and BYOC limits: https://docs.speedscale.com/
3. ProxyMock Kafka: https://docs.speedscale.com/proxymock/kafka/
4. Cloud Run runtime contract: https://docs.cloud.google.com/run/docs/container-contract
5. franz-go testing and kfake: https://github.com/twmb/franz-go/blob/master/docs/testing.md
6. Pub/Sub emulator support/limitations: https://docs.cloud.google.com/pubsub/docs/emulator
7. Temporal Go SDK testing and history replay: https://docs.temporal.io/develop/go/best-practices/testing-suite
8. Temporal workflow history and replay semantics: https://docs.temporal.io/workflows

Implementation references to evaluate during spikes: https://github.com/cilium/ebpf , https://github.com/keploy/keploy , https://github.com/grafana/beyla , https://github.com/testcontainers/testcontainers-go , https://opentelemetry.io/ , https://www.asyncapi.com/ , https://github.com/OAI/Arazzo-Specification . These are candidate technologies, not verified interoperability claims.
