# Plan: M0-CORE-SPIKE / core and isolation feasibility

- Candidate branch / base commit: `worktree-agent-a0e197e34005b7215` from `a612ea7e9fb377ade7c67b1738587c2f30b88f3a`.
- Accepted prerequisites (ledger): none. `M0-BOOTSTRAP` is still `review`, not `accepted`. On 2026-11-29 the human replied "implement" to the controller's batch proposal and chose to start this task anyway. This plan records that fact. It does not treat the prerequisite as accepted.
- Applicable spec IDs / ACs / test IDs: SPEC-01, 02, 03, 04, 05, 22. The task has no acceptance IDs. The experiments touch the themes of M1 AC01, AC03, AC04, AC09, AC12, AC13 and AC18. They do not provide acceptance evidence for those IDs.
- Proposed public test seam and approval reference: these are spike-only seams and nothing here is approved. (a) Real loopback sockets: client to spike proxy to upstream `httptest` server. (b) The policy parser's public function applied to exact bytes. (c) The snapshot writer and verifier on a real temporary filesystem, with a real child-process crash during staging. (d) Linux internal container network trap.
- Scope and explicit non-goals: all code is disposable and lives under `spikes/core/`, in the root module with the standard library only and no `go.mod` change. No `cmd/` or `internal/` code, no CLI wiring and no production package. This is not the M1 implementation, so M1-A must rewrite rather than import it.
- Threats, permissions, environment and synthetic-data boundary: loopback only and synthetic fixtures only. The canary is a fake bearer value. No sudo, no Docker or other container runtime under this agent role (the implementer role forbids Docker). No external network.

## Vertical slices

1. Policy parsing (`spikes/core/policy`).
   - Red: a test parses `docs/requirements/contracts/examples/policy.json` and a negative table, and fails to compile before the package exists.
   - Green: a strict parser with a size bound, a depth bound of 64, rejection of duplicate keys, unknown keys and trailing data, an exact version check, an expiry check against an injected clock, limit ranges, ID patterns and JSON pointer syntax. The digest is computed over the exact bytes.
2. Bounded explicit reverse proxy (`spikes/core/proxy`).
   - Red: socket tests for the 201 passthrough, the captured pair, the removed Authorization canary, Connection-nominated and hop-by-hop headers, a body over the limit that is truncated in capture while the client still gets the full body, an upstream redirect that is not followed, and an unreachable upstream recorded as a transport error with no fake response.
   - Green: `httputil.ReverseProxy` with a fixed upstream, plus a capture tee bounded by the policy limits.
3. Atomic sanitized snapshot (`spikes/core/snapshot`).
   - Red: round trip and verification, a one-byte mutation rejected, symlink and path escape rejected, a child process killed during staging leaving no visible snapshot, and reconcile removing the stage.
   - Green: deterministic JSON, content-addressed segments and blobs, fsync of files and directories, manifest last, then an atomic directory rename and a parent fsync.
4. End-to-end spike (`spikes/core/e2e_test.go`). Proxy capture, then policy-driven sanitize (JSON pointer allowlist, metadata-only for unknown types), then snapshot write, then verify. Finally scan every file for the canary.
5. Network trap (`spikes/core/nettrap`).
   - BLOCKED for execution: this agent may not run Docker (role limit and permission denial).
   - A harness (compose file, trap and probe programs, run script) is provided for a human or an authorized runner to execute. It is clearly marked NOT RUN and does not count as evidence.

## Verification and stop conditions

- Commands: `go test -count=1 ./spikes/core/...`, `go test -race -count=1 ./spikes/core/...` and `make check`. The environment is macOS arm64 with Go 1.27.4. The OS version and container runtime are recorded in the evidence file.
- ADR or human clarification is needed for anything that changes CONTRACTS.md, schemas or the public seams. Those items go in the evidence file as proposals for M0-GATE.
- Stop on any need for privilege, Docker, external network or production code.
- Completion gate: tests pass, `make check` passes, the evidence file is written and the work is committed. Strict network feasibility is either demonstrated, or the strict M1 release is recorded as blocked.

## Decision and progress log

- 2026-11-29: Docker CLI found at `/usr/local/bin/docker`. Invoking it was denied by the permission system, and the implementer brief forbids Docker. Podman, colima, lima, nerdctl and orb are absent. Experiment (d) is BLOCKED and cannot be run by this agent.
- 2026-11-29: Slices 1–4 are green at `6b3f266`. The harness for slice 5 is written but not run. A `sanitize` package was added to keep the end-to-end test honest, because a body must be sanitized before it is stored. Results are in [the evidence file](../evidence/M0-CORE-SPIKE.md).
- 2026-11-29: Review round 1 (changes-required on `6b3f266`) was handled in the same owned paths. Each code fix got a failing test or a mutation kill first. Fixes are at `c894d0d`. Finding 4 leaves one M0-GATE decision open: whether to add an explicit `rejected` coverage counter.
