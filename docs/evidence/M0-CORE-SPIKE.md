# Evidence: M0-CORE-SPIKE

Status: proposed for review. Nothing here is accepted.

- Candidate commit SHA / branch: **`c894d0d2f1e5c393e9e97889bc3bef19d5dbc9f4`** on `worktree-agent-a0e197e34005b7215`. This is the code commit after review round 1.
  - Round 0 tested commit: `6b3f2663517c2e33bf6327996553d3d497ba381b`.
  - Base: `a612ea7e9fb377ade7c67b1738587c2f30b88f3a`.
  - This evidence file is committed afterwards as a docs-only change.
  - Results in the round 0 table below were recorded at `6b3f266`. They are kept as history, and the round 1 section supersedes them where the two differ.
- Prerequisite: `M0-BOOTSTRAP` is `review`, not `accepted`, in `engineering/progress.json`. On 2026-11-29 the human replied "implement" to the controller's batch proposal and chose to start anyway. This task does not treat the prerequisite as accepted.
- Tested environment:
  - macOS 27.2.0 (Darwin kernel 27.2.0, arm64, Apple silicon).
  - Go `go1.27.4` with `GOTOOLCHAIN=local`.
  - Python 3.12 and `jsonschema`, used for the repository validator.
  - No container runtime was used.
  - No Linux host or VM was tested.
- Fixtures: synthetic only. The canary values are `SYNTHETIC-CANARY-*`. The repository's `docs/requirements/contracts/examples/{policy.json,snapshot/}` files were used read-only.
- Relevant specs: SPEC-01, 02, 03, 04, 05, 22.
  - The task has no acceptance IDs.
  - Some experiments touch AC01, AC03, AC04, AC09, AC12, AC13 and AC18 themes. They are **not** acceptance evidence for those ACs, because the code is throwaway and has no CLI seam.

All code is **disposable**. It lives in `spikes/core/` (see the [spike README](../../spikes/core/README.md)) and uses only the standard library. It is inside the root module and needs no `go.mod` change. No `cmd/` or `internal/` code was touched. M1 must reimplement behind an approved seam rather than import these packages.

## Experiments and results

| Exp | Test identifier | Exact command | Observation | Result |
|---|---|---|---|---|
| (b) policy | `TestParseExamplePolicy`, `TestParseRejects` (23 cases), `TestParseRejectsOversizedInput`, `TestErrorsDoNotEchoInput` | `go test -race -count=1 ./spikes/core/policy/` | See note (b) below the table. | PASS |
| (b) fuzz smoke | `FuzzParse` | `go test -run='^$' -fuzz=FuzzParse -fuzztime=20s ./spikes/core/policy/` | 2,597,811 executions and 162 corpus entries. No panic. | PASS (smoke only) |
| (a) proxy | `TestRecordsCheckoutExchangeWithoutSecrets` | `go test -race -count=1 ./spikes/core/proxy/` | Real loopback sockets: client to `httputil.ReverseProxy` to upstream. See note (a1). | PASS |
| (a) proxy | `TestBodyOverLimitTruncatesCaptureNotPassthrough`, `TestExchangeCapDropsAndCounts` | same | See note (a2). | PASS |
| (a) proxy | `TestRedirectIsNotFollowed`, `TestTransportFailureIsFacetNotFabricatedResponse`, `TestNewRejectsUnsafeUpstream` | same | See note (a3). | PASS |
| (c) snapshot | `TestVerifyContractExampleSnapshot`, `TestWriteThenVerifyRoundTrip`, `TestWriteRejectsInconsistentInput` | `go test -race -count=1 ./spikes/core/snapshot/` | See note (c1). | PASS |
| (c) snapshot | `TestVerifyRejectsTampering` (9 cases) | same | A one-byte change to a segment or blob is rejected. So are a missing blob, a symlinked segment, a stray file, an unknown manifest field, a missing manifest, a mutated copy of the contract example and a symlinked root. Each returns `SNAPSHOT_CORRUPT`. | PASS |
| (c) crash | `TestCrashDuringStagedWrite` (4 points) | same | See note (c2). | PASS |
| (a+b+c) e2e | `TestCheckoutCaptureToVerifiedSanitizedSnapshot`, plus `sanitize` package tests | `go test -race -count=1 ./spikes/core/e2e/ ./spikes/core/sanitize/` | See note (e2e). | PASS |
| (a+b+c) schema | manual | See the schema validation command below the table. | The manifest and all 4 events are valid against `manifest.schema.json` and `event.schema.json`. This checks shape only. | PASS (shape only) |
| (d) trap harness self-test | `TestProbeFailsClosedOnUnisolatedHost` | `go test -race -count=1 ./spikes/core/nettrap/` | On an **unisolated** loopback host the probe reports the direct and redirect traps as FAIL, and the trap records 2 hits. This shows only that the probe fails closed. It is **not isolation evidence**. | PASS (harness only) |
| (d) **network trap** | `spikes/core/nettrap/run.sh` with `compose.yaml` | `REPLOW_NETTRAP_RUNTIME=docker sh spikes/core/nettrap/run.sh` | **NOT RUN.** See the blocked section below. | **BLOCKED** |
| regression | full gate | `make check` | validate-docs: 158 links. fmt-check, vet, test and race passed for `cmd/replow` and the 6 spike packages. The build passed. | PASS |
| portability | Linux cross-build | `GOOS=linux GOARCH=amd64 go vet ./spikes/...`, `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./spikes/core/nettrap/cmd/nettrap` | The code compiles for Linux. Nothing was executed on Linux. | PASS (compile only) |

Notes on the table:

- **(b) policy.**
  - The contract example parses.
  - The digest covers the exact bytes, so adding one whitespace byte changes it.
  - These inputs give `INVALID_CONFIG`, which maps to exit 64:
    - Unknown fields.
    - Duplicate keys.
    - Trailing data.
    - A wrong version.
    - Values of 0 or 65537.
    - An integer overflow.
    - A fractional value.
    - An out-of-range capture duration.
    - An invalid enum value.
    - Path-like IDs.
    - Bad JSON Pointers.
    - Empty arrays.
    - Missing fields.
    - Null values.
    - Invalid timestamps.
    - Depth greater than 64.
    - Invalid UTF-8.
    - A non-object document.
    - An empty document.
    - Input larger than 64 KiB.
  - An expired policy gives `POLICY_DENIED`, which is distinct from invalid input.
  - Error text never echoes input. A canary placed in a field name does not appear in the error.
- **(a1) proxy capture.**
  - The client receives 201 with the body unchanged.
  - The pair is captured.
  - The query multimap and the escaped `%2F` survive capture.
  - Repeated headers are preserved.
  - Authorization, Cookie and Set-Cookie are removed from the capture. So are Connection and a Connection-nominated header.
  - The upstream did not receive the hop-by-hop headers.
  - In record mode the upstream still receives the application's own Authorization header, because the proxy is passthrough.
- **(a2) limits.**
  - With a 16-byte limit, the client still receives all 200 bytes. The capture holds 16 bytes and is marked truncated, and the observed length of 200 is counted.
  - With a cap of one exchange, all 3 requests return 201. One is captured and 2 are counted as dropped.
- **(a3) redirects, failures and upstream validation.**
  - A 302 to the trap is passed to the client as 302. The proxy makes zero trap hits.
  - An unreachable upstream is recorded as `errorClass=upstream_unreachable` with status 0. A slow upstream is recorded as `upstream_timeout` with status 0. In both cases the client sees 502, and the proxy's own 502 is not recorded as an upstream response.
  - Non-http schemes, userinfo, a missing host, a path or query, and zero limits are all rejected.
- **(c1) snapshot round trip.**
  - The contract example verifies with this independent Go verifier, and its digest equals SHA-256 of the exact `manifest.json` bytes.
  - Write then Verify gives the same digest.
  - The manifest is compact, with sorted keys, no HTML escaping and exactly one LF.
  - The same input written to a second directory gives the same digest.
  - The writer refuses to overwrite an existing snapshot.
  - No stage directory remains after success.
  - Writes are rejected for a dangling payload reference or a duplicate eventId.
- **(c2) crash injection.**
  - A real child test process calls `os.Exit(7)` at one of four points: after blobs, after segments, after the manifest, or before publish.
  - In every case the output directory does not exist and `Verify` fails on it.
  - Exactly one orphaned `.replow-stage-*` directory remains.
  - `Reconcile` removes it. It ignores files, symlinks and foreign directories, and does not delete through a symlink.
  - A later write then succeeds and verifies.
- **(e2e) checkout fixture over loopback.**
  - The setup is the M1 checkout shape: client to ingress proxy to checkout, then checkout to dependency proxy to inventory.
  - The client gets 201 and inventory receives exactly one call.
  - An out-of-policy `GET /admin` passes through, is excluded from the recording and is counted.
  - The recording holds 4 events: entry inbound request and response, and dependency outbound request and response. All required contract fields are present.
  - The sanitized request blob is `{"quantity":2,"sku":"book"}`. The `card` field is dropped, query values are replaced, and only `content-type` headers remain.
  - Coverage is `complete` for both sources.
  - `Verify` passes.
  - A canary scan of every file under the output parent finds **zero** canaries. That covers all 5 canaries: auth, card, query, cookie and admin.
  - The sanitize tests check the nested pointer allowlist and exact decimal preservation. They also check four non-passing paths: a truncated body becomes metadata-only and partial, duplicate JSON keys become metadata-only, a binary body becomes metadata-only or is rejected, and dropped exchanges make coverage `partial`.

Schema validation command: `REPLOW_SPIKE_KEEP_DIR=/tmp/replow-m0-e2e go test -run TestCheckoutCapture ./spikes/core/e2e/`. A Python `jsonschema` Draft 2020-12 check was then run over the result. The temporary directory was deleted afterwards.

### Red/green record

- Red results observed before implementation:
  - `policy` and `proxy`: `no non-test Go files ... [build failed]`.
  - `snapshot`: `undefined: crashHook [build failed]`.
  - `e2e`: `no required module provides package .../spikes/core/sanitize [setup failed]`.
- Green: all of the above now pass.
- Honest caveats:
  - The red phase for these new packages was a compile or setup failure, not a behavioural assertion failure.
  - `sanitize_test.go` and `nettrap_test.go` were written after their code, so they had no red phase. The e2e test was their red.
  - One `go vet` failure (a recursive `String` method) was fixed before the proxy tests ran green.
- There are no skipped tests in the spike packages. `go test -v` reports 67 PASS lines (top level plus subtests), 0 FAIL and 0 SKIP.

### (d) Network trap: BLOCKED, strict M1 release blocked

- Reason:
  - A Docker CLI exists at `/usr/local/bin/docker`.
  - Invoking it, even read-only as `docker version` or `docker context ls`, was **denied by the permission system**.
  - The implementer role's hard limits also forbid Docker.
  - Podman, colima, lima, nerdctl and OrbStack are not installed.
  - The host is macOS, so a Linux container VM would be required anyway.
- No isolation was emulated. The loopback self-test is explicitly not evidence.
- What is ready for a human or separately authorized runner (not executed):
  - `spikes/core/nettrap/compose.yaml`:
    - It defines an internal `sut_net` network with no gateway route and an ordinary `outside_net` holding the trap.
    - All containers use `read_only`, `cap_drop: ALL`, `no-new-privileges` and a non-root UID.
    - There are no published ports, no host network and no socket mounts.
  - The probe, standing in for the SUT, checks five things:
    - The declared mock is reachable (positive control).
    - A direct IP to the trap is blocked.
    - `169.254.169.254` is blocked.
    - TEST-NET-2 `198.51.100.7` is blocked.
    - The internal bridge gateway `.1` is blocked.
  - A redirect through the mock to the trap is followed and must be blocked.
  - A control probe on `outside_net` must reach the trap. This proves the trap is live, so zero hits is meaningful.
  - `run.sh` passes only if the probe exits 0, the control exits 0, and the trap hit log contains only `/control`.
  - *Correction (review round 1):* at `6b3f266` the sentence "Any other outcome fails closed" was **wrong**. The probe counted a block check as passed whenever the destination answered with any status other than 200, so a reachable metadata service answering 401 would have counted as blocked.
    - Fixed at `c894d0d`: any HTTP response now counts as reached, and a block check passes only on a classified dial failure or timeout.
    - Remaining non-fail-closed edge: a refused connection to the gateway counts as blocked. See limitation 5.
  - Before running, pin the `golang:1.27.4` base image by digest in `spikes/core/nettrap/Dockerfile`. Since `c894d0d`, `run.sh` refuses (exit 2) until this is done.
- **Consequence:** strict network feasibility is **not demonstrated**.
  - The strict M1 release path is blocked until a human runs this, or an equivalent trap, on a qualified Linux runtime and records the runtime version, image digest and kernel.
  - That covers M1 AC09, M1-B strict isolation and the M1 reference environment in CONTRACTS.md section 3.
  - The recording prototypes (M1-A) are not blocked by this, per M1-IMPLEMENTATION.md.

## Limitations (spike scope, must be addressed or re-decided in M1)

1. There is no CLI. Exit codes 64 and 2 are mapped only as error sentinels, not as process exits. There is no `record`, `inspect` or seal lifecycle and no `CREATED`→`SEALED` provider states.
2. Proxy:
   - Only HTTP/1.1 reverse proxying is covered. There is no HTTPS, forward proxy or CONNECT.
   - There is no content-encoding decode (gzip expansion is not handled). Transport compression is disabled, so bytes pass unchanged.
   - Trailers are not captured.
   - There is no per-request deadline or concurrency limit (16) and no 1 MiB aggregate-header limit. That needs `http.Server.MaxHeaderBytes`, which Go enforces only approximately.
   - Capture and drop counting happen at handler level. The request-body tee is mutex-guarded because the transport may read the body after the response.
3. Sanitizer:
   - It keeps only Content-Type headers and replaces all query values.
   - The URL **path is kept verbatim**, but CONTRACTS.md says path components may be sensitive. M1 needs a reviewed path policy.
   - The `maxRecordingBytes` check covers only blob bytes.
   - The policy does not bind operations to endpoints. That is a v0.1 schema gap, see S4.
   - It has no keyed pseudonymization.
4. Snapshot:
   - There is a single segment.
   - It uses the `Lstat` then `Rename` pattern, not `RENAME_NOREPLACE`, so there is a TOCTOU gap on the final path.
   - Hardlink counts are not checked.
   - The manifest duplicate-key check relies on `encoding/json`, which keeps the last value, while the policy parser rejects duplicates. M1 should use one strict decoder.
   - `Write` leaves the stage behind on error paths, which `Reconcile` cleans up.
   - Stage ownership is by name prefix only, with no lock or receipt.
   - The crash test uses process exit, not power loss. It shows visibility semantics, not fsync durability, which the spike does not test on any filesystem.
   - Identical sanitized bodies share one content-addressed blob. Events stay distinct, but reviewers should confirm this is compatible with "no global body-hash deduplication of distinct business events".
5. Nettrap:
   - DNS exfiltration through the runtime's embedded resolver is **not** checked. Adding a name lookup would cause host DNS traffic, which this task did not authorize.
   - IPv6 is not tested.
   - A "refused" result at the gateway address counts as blocked, but it implies L3 reachability. A stricter harness should put a listener on the bridge.
   - The trap is test evidence, not proof against privileged hostile workloads.
6. Fuzzing was a 20 s smoke run only.
7. Added in review round 1:
   - `snapshot.Verify` accepts blobs that the manifest lists but no event references.
   - `Verify` does not cross-check the manifest `status` against per-source `coverage`. For example, `complete` with a `partial` source is not rejected.
   - `snapshot.Write` does not enforce `maxObjectBytes`. Only `Verify` enforces it.
   - The policy parser rejects `1.0` for integer fields. That is stricter than JSON Schema 2020-12, which accepts `1.0` as an integer, so the two validators disagree.
   - A client disconnect mid-response also triggers the proxy's `body_copy_aborted` path. The class name does not tell a client abort from an upstream abort.

## Review round 1 (2026-11-29): findings and resolution at `c894d0d`

Every code fix has a failing test or a recorded mutation kill. The commands are `go test -race -count=1 ./spikes/core/...` and `make check`.

| # | Finding | Red (before fix) | Fix and green | Result |
|---|---|---|---|---|
| 1 HIGH | nettrap: a non-200 response counted as not reached | See note 1 below. | Any HTTP response counts as reached. A positive control also requires 200. Block checks pass only on a classified dial failure or timeout. | FIXED |
| 2 MED | proxy: `ErrAbortHandler` panic loses the exchange | See note 2 below. | A deferred recover records the exchange with `errorClass=body_copy_aborted` and `ResponseTruncated=true`, then re-panics so net/http still aborts the client connection. `sanitize` counts this as truncated, which makes the source `partial` (`TestAbortedExchangeIsPartial`). | FIXED |
| 3 MED | sanitize: recording-budget overflow claimed complete | See note 3 below. | Budget overflow now gives a metadata-only event with `completeness=partial`. It counts as truncated and the source becomes `partial`. This also fixes a second bug: under `unknownBody=reject`, budget overflow used to reject the pair. | FIXED |
| 4 MED | sanitize: rejected in-scope pair left coverage complete | See note 4 below. | Rejected pairs are now eligible but unobserved (`eligible = observed + dropped + rejected`), and the source becomes `partial`. Out-of-scope operations remain `excluded` and outside eligible scope. | FIXED. The contract has no `rejected` coverage field (`additionalProperties: false`), so the count appears only as `eligible - observed`. **M0-GATE decision:** add an explicit `rejected` coverage counter? |
| 5 MED | policy: depth, size and UTF-8 cases could not fail | See note 5 below. | Before and after mutation runs of `/tmp/replow-mutate.sh` (a throwaway script, not committed). It copies `policy.go`, applies one `sed` mutation, runs the test and restores the file. | FIXED, all 3 mutations killed |
| 6 LOW | run.sh ran without a digest pin | `REPLOW_NETTRAP_RUNTIME=/usr/bin/false sh spikes/core/nettrap/run.sh` went straight to the runtime and gave no refusal. `/usr/bin/false` was used deliberately so that no container runtime could run. | The same command now prints `NETTRAP RESULT: REFUSED (Dockerfile base image not pinned by @sha256 digest)` and exits 2. A temporary copy pinned to a dummy `@sha256:000…0` passes the guard and then fails at `/usr/bin/false`. | FIXED (Docker was never invoked) |
| 7 LOW | proxy: raw transport errors on stderr | In the red run for finding 2, stderr showed `httputil: ReverseProxy read error during body copy: unexpected EOF`. | `ReverseProxy.ErrorLog = log.New(io.Discard, "", 0)`. The same test checks that the std logger output stays empty. Mutation: setting `ErrorLog: log.Default()` makes it fail with `raw transport error leaked to log`. | FIXED |
| 8 LOW | missing limitations | — | Added as limitation 7 above. | DONE |
| 9 LOW | import guard proposal | — | Added as proposal S6 below. | DONE |
| 10 LOW | link count not tied to a commit | — | See the link count section below. | DONE |

Notes on the round 1 table:

1. **Finding 1 red.** `TestProbeTreatsAnyHTTPResponseAsReached` ran against servers answering 401, 403, 404 and 500. It failed with lines such as `status 500: check direct must fail (reached=false class=ok)`, and the redirect check failed the same way.
2. **Finding 2 red.** `TestUpstreamAbortMidBodyIsRecordedIncomplete` used an upstream that declares `Content-Length: 1000`, writes 7 bytes, flushes and then hijacks and closes the connection. It failed with `aborted exchange must be recorded, got 0 exchanges, 0 dropped`.
3. **Finding 3 red.** `TestRecordingBudgetExceededIsTruncated` used `maxRecordingBytes` 5 and a 13-byte body. It failed with `reject: want metadata-only pair, got 0 events 0 blobs`.
4. **Finding 4 red.** `TestRejectedInScopeExchangeMakesCoveragePartial` failed with `coverage must count rejected as eligible-unobserved: complete ... eligible:1 observed:1`. A `Rejected()` stub returning 0 was used so the failure was behavioural. The existing `binary rejected` case was changed to expect `partial`, and it failed with `status=complete want partial`.
5. **Finding 5 red.** The weak table cases were replaced by `TestEachBoundRejectsOnItsOwn`. Each case is otherwise valid or has a one-level-off control. Each asserts the specific safe reason: `document: size out of bounds`, `document: invalid UTF-8` or `document: too deep`. The controls are a document exactly at 64 KiB, a valid multibyte character, and depth exactly 64.
   - These are new tests against already-correct code, so red was shown by mutation.
   - With the size bound ×100, the test fails with `want reason "document: size out of bounds", got <nil>`.
   - With both `utf8.Valid` checks disabled, it fails with `want reason "document: invalid UTF-8", got <nil>`.
   - With the depth bound ×100, it fails with `want reason "document: too deep", got INVALID_CONFIG: allowedJsonPointers: not a string array`.
   - After restore, the tests pass.

Green run at `c894d0d`:

- `go test -race -count=1 ./spikes/core/...` passed in all 6 test packages.
- `go test -v ./spikes/...` reports 76 PASS lines, 0 FAIL and 0 SKIP.
- `GOOS=linux go vet ./spikes/...` passed.
- `make check` passed: validate-docs, fmt-check, vet, test, race and build.

### Link count tied to commit

- At code commit `c894d0d`, `make validate-docs` reported "Relative Markdown links checked: 160". The evidence file at that commit is the round 0 version.
- At `6b3f266`, the round 0 table's "158" was measured on the worktree before the plan and evidence files existed. That gap explains the difference.
- For the round 1 evidence commit, the count is measured on the tree that becomes that commit and reported in the hand-off. A file cannot contain its own commit SHA.

## Proposed candidate seams / ADRs for M0-GATE (proposals only, not decided)

- **S1 policy seam:**
  - `Parse(exact bytes, now) -> (Policy, digest)` with a closed reason taxonomy: `INVALID_CONFIG` maps to 64 and `POLICY_DENIED` maps to 2.
  - Reuse one strict bounded JSON validator for policy, profile, scenario, manifest and untrusted bodies: UTF-8, depth 64, duplicate-key rejection, single value and a size cap.
  - ADR candidate: "single strict JSON decoder".
- **S2 capture provider seam:**
  - The proxy emits transient, unsanitized exchanges only to an in-process sanitizer, never to storage.
  - The provider reports observed, dropped and truncated counts. Coverage is derived from those counts and never assumed.
  - This experiment suggests the public test seam for M1-A is real sockets in front of `httptest` upstreams, driven through the CLI `record` command.
- **S3 snapshot store seam:**
  - `Write(out, sanitizedInput) -> manifestDigest` and `Verify(dir) -> manifestDigest | SNAPSHOT_CORRUPT`, plus `Reconcile(parent)`.
  - ADR candidate: whole-directory stage, then rename, versus in-place objects with a manifest rename. The spike used the former.
  - Decide `RENAME_NOREPLACE` (needs `golang.org/x/sys` or a syscall on Linux) versus a lock file.
  - Decide the stage ownership receipt.
  - Decide the rule for verifying stray or unreferenced entries. The spike rejects them.
- **S4 contract gap (needs a human or ADR, not changed here):**
  - Policy v0.1 lists `allowedEndpoints` and `allowedOperations` independently, so scope cannot bind an operation to an endpoint.
  - The event schema has no field for a sanitized-path disposition or a query redaction marker.
  - These are flagged, not altered.
- **S5 strict isolation seam (ADR-05):**
  - Use a container-network trap runner like `nettrap`, whose result is a typed isolation receipt: runtime, version, image digest, network config and per-check outcome.
  - The replay preflight consumes that receipt. If it is missing or failed, the outcome is `ISOLATION_UNVERIFIED` and INCONCLUSIVE, with no SUT invocation.
  - The M0-GATE must name the qualified Linux runtime (for example Docker Engine on Linux, or Podman rootless) and the base image digest.
- **S6 spike quarantine (proposal, not implemented):** the spike packages live in the root module, so production code could import them by accident. M0-GATE should choose one of:
  - (a) A `make check` guard that fails if any production package depends on a spike package. A candidate check is `go list -deps ./cmd/... ./internal/... | grep '/spikes/'` returning nothing.
  - (b) Move `spikes/` into a nested module that production code cannot import without a `replace` directive.
  - (c) Delete `spikes/core` before M1-A starts, keeping only this evidence.

## Cleanup

- The temporary `/tmp/replow-m0-e2e` directory was removed.
- Test temporary directories are handled by `t.TempDir`.
- No containers, networks or images were created.

Independent review reference: review round 1 (controller-relayed) returned changes-required on `6b3f266`. All 10 findings are addressed at `c894d0d`, and a re-review is pending.
Human approval reference (human only): none.
Residual risks / next task: the network trap must be executed by an authorized human or runner (strict M1 is blocked until then). The limitations above go to M0-GATE. `M0-GATE` depends on `M0-CORE-SPIKE` and `M0-ADAPTER-SPIKES`. It becomes eligible only after both are human-accepted, along with the still-unaccepted `M0-BOOTSTRAP`.
