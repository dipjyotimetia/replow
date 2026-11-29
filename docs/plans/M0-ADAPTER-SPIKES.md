# Plan: M0-ADAPTER-SPIKES — later adapter feasibility

- Candidate branch / base commit: `worktree-agent-a47d27506718e8752` / `a612ea7e9fb377ade7c67b1738587c2f30b88f3a`
- Accepted prerequisites (ledger): none. `M0-BOOTSTRAP` is `review`, not `accepted`. The human explicitly chose to start anyway (reply "implement" to the controller's batch proposal, 2026-11-29). This plan and the evidence record that fact; nothing in this task changes any acceptance state.
- Applicable spec IDs / ACs / test IDs: SPEC-08, 09, 10, 11, 13, 17, 22. No acceptance IDs are assigned. Spec test IDs (for example SPEC-08 T02, SPEC-10 T08) are cited only to say which question an experiment informs; none is claimed as passed.
- Proposed public test seam and approval reference: loopback HTTP/2 (h2c) with real clients, servers and a TCP frame tee; approval = the controller dispatch above. No new public product interface is created, so no ADR is needed. Proposed ADRs are listed in the evidence for M0-GATE, proposals only.
- Scope and explicit non-goals: a feasibility summary per adapter (eBPF/TLS, gRPC, Kafka, Pub/Sub, Cloud Run, Temporal) with a quality-release (SPEC-22) view of what a support matrix entry would need. Disposable spikes under `spikes/adapters/`. Non-goals: product code, capability claims, qualification, cloud, Docker, privileged or eBPF loading, credentials, new root dependencies, edits to the ledger, contracts or requirements.
- Threats, permissions, environment and synthetic-data boundary: macOS arm64 host, Go 1.27.4 (pinned by `.go-version`), unprivileged, loopback listeners only, stdlib only (no module is in the local module cache for grpc-go, franz-go, Temporal SDK, Pub/Sub client or cilium/ebpf, and fetching them would need external network access, which this task forbids). Keys for the OIDC spike are generated in memory per test and never written to disk. All payloads and canaries are synthetic. A Docker binary exists on the host and was deliberately not invoked.

## Vertical slices

Nested module `spikes/adapters` (own `go.mod`, stdlib only) so the root module, `make check` package lists and root `go.mod` are untouched. Spike tests are run separately with `go test -race`.

1. gRPC and HTTP/2 (SPEC-08). Questions: does stdlib h2c plus a reverse proxy carry gRPC trailers, `te: trailers`, `grpc-timeout`, non-OK trailers-only responses and half-closed bidirectional streams; can concurrent calls on one connection be paired by stream ID from a frame-level tee; what does a tee see on cancellation (RST_STREAM); what is observable without HPACK.
   - Red: write `grpc/grpc_test.go` against an undefined package API and capture the compile failure.
   - Green: implement framing, test server, recording proxy and frame tee until tests pass.
   - Refactor: remove duplication, rerun with `-race -count=3`.
2. Pub/Sub push receiver (SPEC-10 T02/T08/T09, SPEC-17 T03/T10 questions). Questions: can OIDC bearer verification (issuer, audience, service identity, expiry, algorithm allowlist) be done with stdlib crypto against a locally generated key set; can a handler enforce "durable receipt before 2xx" and dedupe a logical message ID across redelivery while keeping observations separate. Real Google JWKS and Cloud Run IAM stay UNTESTED.
   - Red: tests for forged envelope, wrong audience, wrong identity, expired token, `alg=none`, receipt failure (must not 2xx), duplicate delivery; capture failure.
   - Green: minimal handler, verifier and file receipt store with fsync.
3. Cloud Run ingress sidecar shape (SPEC-17 T01/T06/T08 questions). Questions: does an ingress proxy on `$PORT` with the app on a different loopback port work with h2c end to end and record a sanitized entry; is app egress that bypasses the proxy visibly unobserved. This is plumbing only; it says nothing about Cloud Run itself.
4. Probes recorded as scripts with their real output (no pass/fail claim): Temporal CLI dev server on loopback (namespace, unique task queue, history export shape; no SDK is available offline so SDK replay is UNTESTED) and the eBPF toolchain/host probe (Apple clang has no BPF target; host is not Linux; loading is out of bounds).
5. Documentation-only analysis, clearly labelled as not verified by experiment: Kafka, Pub/Sub emulator/real, eBPF/TLS, Temporal SDK, Cloud Run, SPEC-22 matrix implications, candidate dependencies and open questions or proposed ADRs for M0-GATE.

## Verification and stop conditions

- Commands: `cd spikes/adapters && go vet ./... && go test -race -count=1 ./...`; `gofmt -l spikes/adapters`; `make check` at the worktree root; the two probe scripts.
- Stop and report on: a spec or contract conflict, need for privilege, Docker, cloud, credentials or external network access. Any experiment needing those is recorded UNTESTED with what qualification would require.
- What needs an ADR or human clarification: Kafka/Pub/Sub runtime for real-broker qualification without Docker (Kafka tarball needs download; emulator needs gcloud or Docker), Go module fetching policy for M0-GATE pinning, Linux VM for BPF. All listed as proposals in the evidence.
- Completion gate / handoff: evidence file with per-adapter summary, green spike tests with `-race`, `make check` green, commit on the worktree branch, controller applies the ledger patch. Spike code is exploration, not product code and not acceptance evidence.

## Decision and progress log

- 2026-11-29: plan written. Discovery: no third-party Go modules cached locally; `temporal` CLI 1.10.1 present; Apple clang lacks the BPF target; Docker binary present but not used (task hard limit).
- 2026-11-29 (slices done): gRPC, Pub/Sub push and Cloud Run spikes written test-first (red = undefined symbols, green = passing under `-race`), probes run. Discoveries: stdlib h2c client opens several connections for a cold concurrent burst (test now warms up first); ReverseProxy flushes unknown-length responses without `FlushInterval`; Temporal CLI picked up an ambient OAuth profile on the first probe run and tried a token refresh (stopped, probe now runs with `env -i` and a throwaway HOME, reported in evidence); the first probe left a server running because of a backgrounded shell function (fixed). Kafka, Pub/Sub emulator, Temporal SDK and eBPF stay UNTESTED (no offline modules, Docker forbidden, host is macOS). Evidence: `docs/evidence/M0-ADAPTER-SPIKES.md`.
- 2026-11-29 (review round 1): fixed spike-code accuracy findings (removed the tautological `EgressObserved` flag, replaced two sleeps with condition waits, tee cleanup) at `74897e3`; evidence reworded for in-memory/unsanitized path, missing partial-exchange gap accounting, ordering/path metadata, flakiness risks, unverified Temporal egress, spike module outside `make check`. `temporal/probe.sh` not rerun, per instruction.
