# Evidence: M0-ADAPTER-SPIKES

Status: proposed for review (not accepted)
Candidate commit SHA / branch: tested commit `74897e3eded6f372ff98debb91577d056282f580` on `worktree-agent-a47d27506718e8752` (base `a612ea7e9fb377ade7c67b1738587c2f30b88f3a`). History: `f997245` first spike code; `05a4504` evidence plus a plan log line; `74897e3` review round 1 spike-code fixes (the tested commit for spike code). A later commit changes only this evidence file and appends a line to `docs/plans/M0-ADAPTER-SPIKES.md`; no spike code changes after the tested commit. Table rows E1-E11 ran at `f997245`; E12 repeats the spike checks at `74897e3`. The spike module is outside `make check` and CI.
Tested environment: macOS 27.2.1 arm64 (Darwin 27.2.0), 11 CPUs, Go 1.27.4 (`.go-version`, `GOTOOLCHAIN=local`), Apple clang 21.0.0, Temporal CLI 1.10.1 (Server 1.32.2), JDK Temurin 25.0.5.1 present but unused. Unprivileged user (euid 501), loopback listeners only, no container runtime used.
Relevant spec / acceptance IDs: SPEC-08, 09, 10, 11, 13, 17, 22. No acceptance IDs are assigned to this task.

Prerequisite note: `M0-BOOTSTRAP` is `review` in `engineering/progress.json`, not `accepted`. The human explicitly chose to proceed (replied "implement" to the controller's batch proposal, 2026-11-29). This does not change any acceptance state, and nothing here sets or implies `accepted`.

## How to read this document

Every statement is tagged. **[EXP]** = observed by an experiment in this task, with the command shown. **[DOC]** = from specs in this repo (SPEC/CONTRACTS). **[KNOW]** = from the author's general knowledge of the protocol or library, not verified here and not verifiable offline (no third-party module is in the local module cache and fetching would need external network access). **UNTESTED** = nothing was run; the final column says what qualification needs. This is feasibility only. No adapter capability is claimed, and spike code is disposable exploration, not acceptance evidence.

## Commands and results (E1-E11 at f997245, E12 at the tested commit 74897e3)

| ID | Test identifier | Exact command | Actual observation and result | Artifact / log reference |
|---|---|---|---|---|
| E1 | `grpc` red | `cd spikes/adapters && go test ./grpc/` before implementation | build failed: `undefined: StartBackend`, `StartProxy`, `NewClient`, `Unary`, `EchoUnary`, `Req` (red) | session log, `/tmp` only |
| E2 | `grpc` green | `go test -race -count=1 -v ./...` | 8 tests PASS (unary, non-OK trailers-only, deadline header, concurrent pairing by stream ID, cancellation RST_STREAM, bidi pass-through, frame bounds, cold-start observation) | below |
| E3 | `pubsubpush` red | `go test ./pubsubpush/` before implementation | build failed: `undefined: FileStore`, `NewFileStore`, `Verifier`, `Handler`, `Receipt` (red) | session log |
| E4 | `pubsubpush` green | same as E2 | 5 tests PASS (valid push durable ack; 15 rejection cases write zero files; store failure not acked; duplicates; crash after receipt) | below |
| E5 | `cloudrun` red/green | `go test ./cloudrun/` (red: `undefined: Recorder`, `ConfigFromEnv`, `NewIngress`), then green | 5 tests PASS | below |
| E6 | race/stability | `go test -race -count=20 ./...` (during development) | all packages ok (cloudrun 2.4 s, grpc 11.5 s, pubsubpush 30.8 s) | session log |
| E7 | mutation sanity | removed the audience check in `oidc.go`, reran | `TestRejectedBeforePersistence` failed ("wrong audience: code=204 ... 2 files persisted"); file restored | session log |
| E8 | Temporal probe | `spikes/adapters/temporal/probe.sh` | exit 0; loopback-only listener `127.0.0.1:<port>`; namespace created; workflow started on unique queue; history JSON exported; owned workflow terminated; no server process left | section 6 |
| E9 | eBPF host probe | `spikes/adapters/ebpf/probe.sh` | host is Darwin arm64, no BTF, Apple clang has no BPF backend (`unable to create target: ... "bpf"`), spike packages cross-compile for linux/amd64 and linux/arm64 | section 5 |
| E10 | repo gate | `make check` at worktree root | passed: validate-docs, fmt-check, vet, test, race, build (root module only: `./cmd/replow`; the nested spike module is not covered by it) | session log |
| E11 | formatting/vet of spikes | `cd spikes/adapters && gofmt -l . ; go vet ./...` | no output, clean | session log |
| E12 | round 1 rerun at `74897e3` | `cd spikes/adapters && gofmt -l . ; go vet ./... && go test -race -count=1 ./...`; then `go test -race -count=10 ./grpc ./cloudrun`; then root `make check` | gofmt/vet clean; cloudrun, grpc, pubsubpush ok; grpc and cloudrun ok for 10 consecutive runs; `make check` passed | session log |

Final green run (`cd spikes/adapters && go test -race -count=1 -v ./...`, filtered):

```
--- PASS: TestIngressForwardsRecordsSanitizedAndKeepsHTTP2
--- PASS: TestEgressBypassingIngressIsUnobserved
--- PASS: TestRecorderFailureIsAGapNotAnOutage
--- PASS: TestStartupOrderingReturns503UntilAppReady
--- PASS: TestConfigRejectsInvalid
ok  replow.invalid/spikes/adapters/cloudrun
--- PASS: TestUnaryThroughProxyKeepsTrailersAndRecords
--- PASS: TestNonOKStatusIsTrailersOnlyAndRecorded
--- PASS: TestDeadlineHeaderPropagatesThroughProxy      (backend saw grpc-timeout 2999m for a 3 s context)
--- PASS: TestConcurrentCallsShareOneConnectionAndPairByStreamID
--- PASS: TestCancellationVisibleAsRSTStreamAndBackendContext
--- PASS: TestBidiStreamThroughProxyOrderHalfCloseAndTrailers
--- PASS: TestFrameReaderBounds
--- PASS: TestObservationColdStartBurstConnections      (8 cold concurrent calls opened 6 TCP connections this run, 8 in an earlier run)
ok  replow.invalid/spikes/adapters/grpc
--- PASS: TestValidPushIsAckedOnlyAfterDurableSanitizedReceipt
--- PASS: TestRejectedBeforePersistence
--- PASS: TestStoreFailureIsNotAckedAndRetrySucceeds
--- PASS: TestDuplicateDeliveryOneLogicalManyObservations
--- PASS: TestCrashAfterDurableReceiptBeforeAckRedeliversWithoutDoubleRecord
ok  replow.invalid/spikes/adapters/pubsubpush
```

## Incident recorded for the controller (credentials)

The first run of the Temporal probe used the Temporal CLI with the user's normal environment. The CLI failed its health check with `oauth2: "invalid_grant" "Unknown or invalid refresh token."` against a purely local dev server. This indicates the CLI picked up an ambient profile on this machine and attempted an OAuth refresh, which is an outbound authenticated request I did not intend and did not authorize. I did not read, print or copy any config or token, and the attempt failed (the token is invalid). The server was killed immediately. The probe was then changed to run every CLI call under `env -i` with a throwaway `HOME`, which passes no ambient profile, and was rerun successfully. The human may want to review or remove that stale CLI login. It is also a design input: any Replow component that shells out to or embeds a Temporal client must isolate CLI profile and environment (see ADR proposal P6). A second probe defect (a backgrounded shell function leaving a server running) was found and fixed; the final probe leaves no process (`pgrep` empty).

## Not run, by constraint

Docker (binary exists on the host; task hard limit forbids it, so it was not invoked), any cloud/Google/AWS/Azure endpoint, credentials, privileged or eBPF loading, Linux VM, fetching third-party Go modules or Kafka/Pub/Sub emulator distributions (external network), third-party language clients.

## Per-adapter feasibility

### 1. gRPC, HTTP/2 and streaming (SPEC-08)

Approach [DOC]: descriptor-aware unary first through an explicit proxy or interceptors (M2); stream support later (M6); HTTP/2 stream-ID/HPACK tracking per connection incarnation; opaque bytes are not a semantic pass.

Verified by experiment [EXP], stdlib only, on loopback h2c with a hand-written server and client (not grpc-go):
- `net/http` with `Protocols.UnencryptedHTTP2` carries gRPC wire framing (5-byte prefix) in both directions, including `grpc-status` and custom trailers, and trailers-only error responses. A client sees them identical through `httputil.ReverseProxy` (T01-class observation for the framing layer only).
- `Te: trailers`, `Content-Type: application/grpc` and `grpc-timeout` (value `2999m` for a 3 s deadline) reach the backend through the stock ReverseProxy.
- The recording proxy can see trailers only after body EOF, so the recorder must wrap the response body (done in the spike). The upstream leg of the proxy was HTTP/2 (`ProtoMajor == 2`).
- Bidirectional echo passes through the proxy interleaved (reply received before the next send), half-close arrives as EOF at the backend, and trailers (`grpc-status`, a message count) arrive after. Setting `FlushInterval` to 0 instead of -1 also passed, so the test does not prove -1 is required (Go flushes unknown-length responses itself).
- `net/http` does not expose HTTP/2 stream IDs or HPACK state. A TCP frame tee (9-byte frame headers parsed by hand) saw N distinct odd stream IDs on one connection and showed completion order reversed relative to stream order, so pairing by connection order would mis-pair (SPEC-08 T02/T08 concern). Header block contents are opaque without an HPACK decoder, which stdlib does not export.
- A client cancel is visible on the wire as `RST_STREAM` with error code 8 (CANCEL) from the client, and the backend handler context is cancelled.
- Bounded decode: a length prefix larger than the configured maximum is rejected from the 5-byte prefix alone, truncated bodies yield `ErrUnexpectedEOF`, flag byte >1 is rejected, a compressed flag is surfaced rather than decoded.
- Finding: a cold Go h2c client does not share one connection for a concurrent first burst (6 to 8 connections for 8 calls, varying run to run). Any "same HTTP/2 connection" test or capture design must establish the connection first and treat connection incarnation as a recorded identity.

Key risks: HPACK decode requires an HPACK implementation and the complete header history of a connection, which is why eBPF-side HTTP/2 decoding is hard (attach after connection start means undecodable streams: mark incomplete). Streaming replay determinism and flow-control modelling are large. Proxies that terminate and re-originate HTTP/2 change stream IDs and frame boundaries, so "stream ID" evidence is leg-specific.
Dependencies/toolchain candidates [KNOW, versions not verified, pin at gate]: `google.golang.org/grpc` (reflection, status, bufconn), `google.golang.org/protobuf` (dynamicpb, descriptorpb, protoreflect), `golang.org/x/net/http2` and `hpack` for frame/HPACK, `github.com/jhump/protoreflect` is optional and should be avoided if descriptor sets via protobuf-go suffice. Stdlib-first: framing, status/trailer handling and ReverseProxy need nothing else.
Spec mapping: T01 partial (framing/trailers only, no generated client), T02/T08 partial (pairing by stream ID shown at frame level, no HPACK loss test), T09 unprobed except bounded decode, T10 partial (half-close/cancel via a hand-written client), T03/T04/T05/T06/T07 not run.
UNTESTED: grpc-go client/server interop and a second-language client (M2 gate), descriptor resolution and field-level redaction, compression and `grpc-encoding`, HPACK context loss behaviour, TLS with ALPN `h2`, flow control/backpressure, GraphQL/SSE/WebSocket. Qualification needs: pinned grpc-go modules (network fetch approval), a second-language client, descriptor set fixtures.

### 2. Kafka (SPEC-09)

No experiment was run. Reason: no Kafka broker, `kfake` or franz-go is available offline, and an in-house fake written by the same author would only prove self-consistency.
Approach [DOC]: dedicated recording consumer group (never the app group), explicit start policy, auto-commit off, per-partition contiguous durable commit after sanitized receipt, `franz-go` + `kmsg`, `kfake` for fast fault subset, real disposable Kafka for acceptance, broker-native capture primary, wire proxy only after a discovery/security spike.
Key risks [DOC/KNOW]: advertised-listener rewriting (a client connects to whatever the broker advertises, so a recorder must validate every discovered address under policy, SPEC-09 T07/T10); exactly-once and transaction claims must not come from `kfake`; commit-after-durable-receipt crash recovery (T09) needs a real broker to be meaningful; schema registry auth and Avro/Protobuf resolution depend on SPEC-14; retention gaps and rebalance handling.
Candidates [KNOW, unverified here]: `github.com/twmb/franz-go` (`pkg/kgo`, `pkg/kmsg`, `pkg/kfake`); a real broker in KRaft mode.
Runtime options for the real-broker tier without Docker [KNOW]: Apache Kafka distribution tarball run natively on JDK (JDK 25 is installed here; whether that Kafka release supports it is unknown), or a Linux VM, or Testcontainers (needs a container runtime and human approval). All need a download or runtime that this task could not use.
Spec mapping: all of T01-T11 UNTESTED. Qualification needs: pinned franz-go and Kafka version, an approved runtime, synthetic topics, ACL-bearing fixture for T11.

### 3. Pub/Sub (SPEC-10)

Approach [DOC]: pre-provisioned recording subscription, pull and push recording, durable sanitized receipt before ack/2xx, logical vs observation identity, emulator for local and an opt-in real project for IAM/exactly-once.

Verified by experiment [EXP], stdlib only, locally generated RSA keys, no Google endpoints:
- A push receiver can authenticate before reading the body, with a pinned algorithm (RS256), key lookup by `kid`, and checks on issuer, exact audience, `email_verified`, allowed service-account identity and `exp`/`nbf` with 30 s leeway. All of these were rejected with no file persisted: missing token, wrong audience, wrong issuer, wrong identity (403), unverified email (403), expired, `alg=none`, HS256 keyed with the public key (algorithm confusion), forged signature with a valid `kid`, unknown `kid`, malformed JSON, unknown envelope field, wrong subscription/project (403), missing message ID, oversize body (413). A dropped audience check made the test fail (E7).
- A durable receipt (tmp file, fsync, atomic link/rename, directory fsync) is written before 204. A failing store yields 500 so the broker would redeliver, and a retry succeeds. After a simulated crash between the durable receipt and the response, the sender sees a transport error, the receipt exists, and redelivery yields 204 with one logical record and two observations (SPEC-10 T08 shape, T03 shape).
- Caveat: `OrderingKey` and `PublishTime` are persisted verbatim in the receipt and are not sanitized. A capture policy must govern which source metadata (ordering key, publish time, attributes) may be persisted. Attributes are not stored by the spike.
- The persisted receipt holds IDs, a payload SHA-256 and length, never payload bytes. A canary in the payload and its base64 form were absent from every file.

Key risks: the real push envelope and token claim shape were written from general knowledge [KNOW] and are not checked against Google's current documentation or a real push, so strict "unknown field" rejection may be too strict; JWKS fetch, cache and key rotation, clock skew policy and `aud` as string vs array are untested; with Cloud Run/IAM-authenticated push the platform may enforce identity before the handler (open question in SPEC-10); non-2xx acting as nack, retry backoff and dead-letter behaviour are provider semantics [KNOW] and untested; the emulator is documented in SPEC-10 as unable to qualify IAM, retention, schema or exactly-once.
Candidates [KNOW, unverified]: `cloud.google.com/go/pubsub/v2`, `google.golang.org/api/idtoken` (or direct JWKS), Pub/Sub emulator (from the Cloud SDK, or a container image).
Spec mapping: T02 and T09 partial (local key material only), T08 partial, T03 partial; T01, T04, T05, T06, T07, T10 UNTESTED. Qualification needs: emulator runtime (gcloud or container, not available here), `pubsub/v2` module, and for IAM/OIDC a real test project with budget and explicit approval.

### 4. Cloud Run and managed platforms (SPEC-17)

Approach [DOC]: no eBPF; ingress proxy container owns `$PORT`, app on another localhost port, explicit egress only, sanitized object-store commit (GCS first) before ack, finite replay as Jobs, workers for pull/Kafka.

Verified by experiment [EXP] on loopback, local plumbing only:
- A proxy bound to `$PORT` forwards to an app on a different loopback port; configuration is rejected if `PORT` is missing/non-numeric, the app port equals `$PORT`, or the app address is non-loopback.
- HTTP/2 prior knowledge (h2c) is preserved end to end (the app saw `ProtoMajor == 2`) and the app received `Authorization` unchanged (SUT traffic is not modified).
- The recorded entry (in memory only, nothing durable) contains method, path with the query dropped, status, content type and body length/SHA-256. A canary in the query, credential headers and body is absent. The path and content type are stored as received and are NOT sanitized (path components may be sensitive per CONTRACTS section 3); no path canary test exists.
- App egress that bypasses the ingress is not observed: the dependency was called and no entry appeared (SPEC-17 T01 shape). Round 1 removed an earlier `EgressObserved` coverage flag because it was never set from configuration and its assertion was tautological. There is no egress proxy in the spike, so no coverage statement about egress is made or tested.
- A recorder failure produces a counted gap (`Complete()` false) while app traffic continues (passive recording is best effort, SPEC-17 note). The ingress returns 503 until the app listens (startup ordering shape).

Also UNTESTED: partial or aborted exchanges. The ingress records status 200 for a response truncated mid-body, and `grpc/proxy.go` records nothing for a gRPC stream cancelled or reset before body EOF; neither yields a gap count. The spikes have no partial/aborted-exchange gap accounting.

Not verified: anything about Cloud Run itself (container contract, multi-container startup ordering/probes, CPU allocation, concurrency, request deadlines, GCS commit, Jobs retry semantics, metadata/IAM egress, VPC controls). The spike does not enforce strict isolation and must not be read as isolation evidence (CONTRACTS section 3).
Candidates [KNOW, unverified]: `cloud.google.com/go/storage` (conditional create with generation preconditions), Cloud Run multi-container services, Cloud Run Jobs.
Spec mapping: T01 and T06 partial shape only, T08 plumbing only; T02, T03, T04, T05, T07, T09, T10 UNTESTED. Qualification needs an opt-in separate test project, budget and cleanup receipts, explicit human approval and credentials; none were used.

### 5. eBPF and TLS (SPEC-11)

Approach [DOC]: Go userspace plus cilium/ebpf and bpf2go with small CO-RE C probes, one qualified Linux x86_64 kernel with BTF and one OpenSSL build at M0, Go TLS uprobes experimental, bounded ring buffer with loss counters, scope/expiry enforced in the sensor, no TLS key extraction, M0 must not block M1.

Verified by experiment [EXP] (`ebpf/probe.sh`, read-only):
```
uname: Darwin 27.2.0 arm64        BTF at /sys/kernel/btf/vmlinux: absent
clang: Apple clang 21.0.0         clang BPF backend: NOT available
clang -target bpf -O2 -c (trivial C): FAILED: unable to create target: 'No available targets are compatible with triple "bpf"'
llc, bpftool, pahole: none
GOOS=linux GOARCH=amd64 go build ./... ok     GOOS=linux GOARCH=arm64 go build ./... ok
```
So the only facts established are: this macOS host cannot compile or load BPF; Go userspace for a Linux sensor cross-compiles from here with stdlib. A dev macOS host is not a qualification host. The HTTP/2 spike shows what a sensor can and cannot recover from bytes: frame boundaries and stream IDs from a stream that includes the connection preface, but not headers without HPACK state (section 1).
Key risks [DOC/KNOW]: kernel and BTF availability, privileges (CAP_BPF/CAP_PERFMON plus others, narrower than privileged containers is a goal), attach points (fentry/kprobe fallbacks), PID reuse and cgroup scoping, ring-buffer loss, io_uring/sendfile paths, TLS library/ABI variance (uprobes on OpenSSL and Go), partial reads and gap accounting, clean detach on crash, HTTP/2 decoding after mid-connection attach. Cloud Run is out of scope for eBPF.
Candidates [KNOW, unverified]: `github.com/cilium/ebpf` with `bpf2go`, clang/LLVM with BPF target, libbpf headers, `bpftool`, a Linux VM (x86_64) with BTF kernel for the matrix.
Spec mapping: T01-T11 UNTESTED. Qualification needs: a Linux x86_64 environment with BTF, a BPF-capable clang, and an explicit human authorization to load programs in a VM (privileged), plus pinned cilium/ebpf, fixture OpenSSL build and Go TLS fixture.

### 6. Temporal (SPEC-13)

Approach [DOC]: two separate modes. Mode A native SDK history replay through an app-owned Go runner with versioned JSON over stdin/stdout, no network and no activities; Mode B fresh isolated execution with unique namespace/task queue and mocked activities; clear result taxonomy (`TEMPORAL_NONDETERMINISM`, INCONCLUSIVE for missing registration/codec).

Verified by experiment [EXP] (`temporal/probe.sh`, CLI 1.10.1, run with empty environment and throwaway HOME):
```
server healthy on loopback (127.0.0.1:65368), in-memory store
listening sockets owned by server pid: 127.0.0.1:65368 (only)
namespace created: spike-ns-<pid>            (default, temporal-system, spike-ns listed)
started workflow on unique task queue spike-tq-<pid> (no worker polling)
history export: 2 events: 1 WORKFLOW_EXECUTION_STARTED, 2 WORKFLOW_TASK_SCHEDULED
payload metadata encoding json/plain; data = base64 of the cleartext input (the canary string appears in clear when decoded)
task-queue describe: workflow backlog 1 on our queue, no pollers
terminated spike-wf-<pid> (owned workflow cleaned up)
```
Conclusions limited to the CLI/dev server: an unprivileged, loopback-only, in-memory dev server starts in a few seconds; namespaces and unique task queues give the isolation primitives Mode B needs; exported history JSON preserves event IDs and types and carries raw payload bytes (cleartext JSON here), so history must be sanitized or restricted before any store, which restates that a redacted projection is not a replayable fixture. A server-less isolation of the *runner* (network off, activities trapped) is a separate sandbox question and was not tested.
Key risks: SDK replay needs the application's workflow code and data converter in a Go runner; deterministic incompatibility vs missing codec classification; workflow code can do direct I/O so the runner sandbox must be real (no mock can certify it); history retention policy and payload codecs (encrypted payloads); SDK/server version matrix; time skipping is SDK-test-only.
Candidates [KNOW, unverified]: `go.temporal.io/sdk` (`worker.WorkflowReplayer`, `testsuite`), Temporal dev server (`temporal server start-dev`, used here at 1.10.1/Server 1.32.2), JSON protocol on stdin/stdout as in SPEC-13.
Spec mapping: T01, T02, T03, T04, T06, T09, T10, T11 UNTESTED (no SDK offline). T05 shape partially exercised (server up, unique queue) but no candidate worker ran. M0 gate item "prove SDK replay on synthetic fixture and fresh execution against dev server" is therefore NOT done by this task. Qualification needs: `go.temporal.io/sdk` fetched and pinned (network approval) and a synthetic workflow fixture.

### 7. Conformance and release program (SPEC-22)

Findings [DOC + what the spikes imply]:
- The spikes ran fully offline and from stdlib only, so they are compatible with the default-CI rule (no cloud, no paid services, pre-fetched dependencies). Real third-party adapters will break that unless modules are pre-fetched and vendored or cached (open ADR P1).
- Each adapter row in the support matrix needs separate capture / decode / sanitize / mock / replay / assert states and an evidence class. Proposed initial state from this task, all not-run or experimental, never qualified: gRPC unary framing (experiment only), Pub/Sub push auth (experiment, local keys only), Cloud Run ingress shape (experiment, local only), Temporal (probe only), Kafka (not run), eBPF/TLS (not run, host unsupported).
- SPEC-22 T08 evidence fields (commit, toolchain, fixture digest, platform, test IDs, outcome, logs reference, timestamp) are matched by this document except fixture digests (the spikes use inline synthetic data) and per-test log references (logs were not stored; only filtered output is reproduced above). That is a limitation for M0-GATE, which would need a reproducible evidence capture format.
- Benchmarks and soak targets were not attempted (no pinned host, SPEC-22 note). No numbers here are performance claims.

## Proposed ADRs / open questions for M0-GATE (proposals only; nothing decided)

- P1 Dependency acquisition: the repo says stdlib first, but grpc-go, franz-go, Pub/Sub v2, the Temporal SDK and cilium/ebpf are required for real adapters. Propose a decision on fetching from the module proxy under explicit approval, `go.sum` pinning, and vendor or cache for offline CI.
- P2 Real-broker runtime (relates to ADR-08): which runtime provides real Kafka and the Pub/Sub emulator without making Docker mandatory (native JDK Kafka, Linux VM, or container runtime with approval) and who approves the downloads.
- P3 gRPC capture seam: propose using `httputil.ReverseProxy`/interceptors for M2 unary capture (observed sufficient for framing/trailers/deadline) and `x/net/http2` frame plus HPACK handling only where stream-ID evidence is required (eBPF, M4+). Record that stream IDs are leg-specific.
- P4 Push validation boundary (open in SPEC-10 notes): verified in-app JWT vs platform IAM. The spike shows stdlib verification is cheap but needs JWKS handling, so the gateway option may reduce risk.
- P5 Linux BPF qualification environment: VM image, kernel version with BTF, x86_64, BPF-capable toolchain, and the human privilege authorization process (SPEC-11 M0 criteria cannot be met on this host).
- P6 Temporal client/CLI isolation: Replow must run Temporal tooling with an explicit empty profile/environment and never pick up ambient CLI logins (see incident). Plus the existing open ADRs: runner protocol, approved history retention, SDK matrix.
- P7 Cloud test project and budget for opt-in Cloud Run/Pub/Sub tests (SPEC-17/22), with explicit cleanup receipts.
- P8 Evidence capture format: store per-test log references and fixture digests for spike runs so M0-GATE can re-verify.

## Limitations

- All spikes are hand-written against stdlib and written by one author: they check assumptions, not interoperability with real implementations. The hand-written gRPC server and client are not grpc-go; the Pub/Sub envelope and JWT shape come from general knowledge, not from fetched documentation.
- Timing-dependent tests remain: 5 ms request spacing to fix stream-ID allocation order (`grpc_test.go` concurrent test), `time.Sleep` polling loops, a 5 ms pause in `freePort` users, and the fixed handler delays. Round 1 removed the 150 ms cancellation sleep and the 20 ms post-response sleep in the Cloud Run test (now condition waits). They passed 20 consecutive `-race` runs at `f997245` and 10 at `74897e3`, but could be flaky on slow hosts.
- `freePort` in `cloudrun/ingress_test.go` closes the listener before reuse (TOCTOU: another process could take the port in between).
- `grpc/wire.go` `RecvWithin` leaves its reader goroutine running after a timeout (test helper only, not fixed). Round 1 fixed `t.Cleanup` being registered from the tee accept goroutine (connections are now tracked and closed in one cleanup).
- Temporal probe no-egress is UNVERIFIED: only the server's listening sockets were observed (loopback only, via `lsof`); outbound connections were not monitored, so the probe does not prove the server or CLI made no external connections (besides the incident above).
- The spike module `spikes/adapters` is outside `make check` and outside CI (nested module); spike checks were run only by hand as shown, so nothing prevents silent breakage.
- These results must be revalidated if any spike code or toolchain changes.

Independent review reference: none yet
Human approval reference (human only): none
Residual risks / next task: Kafka, Pub/Sub emulator, Temporal SDK replay and eBPF remain UNTESTED pending approvals in P1, P2, P5, P7. Next eligible task is controller's choice; M0-GATE depends on this plus M0-BOOTSTRAP acceptance.
