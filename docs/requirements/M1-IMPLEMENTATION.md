# M1 — implementation sequence and executable acceptance definition

This is the first implementation target, not a second PRD. Implement with TDD at the CLI/HTTP boundary using synthetic fixtures. Do not require future adapters or a central control plane. All work below is proposed, not implemented. Use `CONTRACTS.md` as normative; no private file layout mandated. Strict isolation qualification is a release prerequisite, not a reason to delay recording prototypes.

## Canonical fixture: checkout

Three fixture processes on a dedicated test network: client/runner, candidate checkout, inventory dependency. Capture uses two explicit proxy listeners, one before checkout and one before inventory; checkout's inventory URL is configured to dependency proxy. Synthetic entry `POST /checkout` with body `{"sku":"book","quantity":2}` and content type JSON. Checkout calls `POST /reserve` with same fields; inventory returns 200 `{"reservation":"r-test-1","accepted":true}`; checkout returns 201 `{"order":"o-test-1","reservation":"r-test-1"}`. A second candidate version changes status to 500 or quantity to 3. No payment, external API or real credentials. Synthetic Authorization canary must be removed from recording; fixture requires no auth. Source and replay use separate networks or verified reset; replay candidate points to mock, original inventory unreachable. Run observes one dependency call and no unreviewed output reinjection. Strict fixture network denies access to external trap (direct and redirect). All test dependencies pre-fetched, no network to cloud needed.

## Tracer bullet and vertical slices

| Slice | Prerequisite | Work | Observable done |
|---|---|---|---|
| M1-A | M0 approved constraints | CLI, bounded explicit reverse proxy, approved policy, durable writer | AC01–04; one safe capture, inspect validates digests |
| M1-B | A | Strict mock + replay in isolated fixture network; matching, state and report subset | AC05–10; positive, regression and no-match |
| M1-C | B | Failure injection, cancellation, privacy, HTTP edge handling | AC11–18; all non-passing cases classified |
| M1-D | C | HTTPS reverse and forward HTTP proxy; complete local docs and CI | AC19–23; TLS trust, forward capture, quickstart |

M1-A can use in-memory index, no SQL, no actual BPF. Build slice B as one cross-spec increment rather than serially finishing entire mock and replay engines. For developer convenience expose public interfaces in process, test CLI and HTTP first. Add provider contract tests only where no higher seam can exercise fault. Each slice should be independently reviewable; each acceptance vector requires executable test evidence from candidate implementation, not checkmarks in this file.

## Acceptance vectors

| ID | Given / When | Then |
|---|---|---|
| AC01 | Synthetic authorized POST through ingress proxy and graceful stop | Application gets 201; verified snapshot contains request/response and paired ID; no raw token |
| AC02 | Checkout outgoing call observed by dependency proxy | Recorded dependency request/response identified as dependency; correct method, payload, tags |
| AC03 | Invalid or expired capture policy | Exit 64 for invalid input or 2 for unsupported/denied scope; no attachment/connection or payload persistence |
| AC04 | Change one byte in manifest-referenced segment | Inspect nonzero; no replay target contacted |
| AC05 | Reviewed checkout scenario, correct candidate, strict fixture isolation | PASS exit 0; exactly one input and one dependency call; JSON and JUnit agree |
| AC06 | Candidate returns 500 | FAIL exit 1; http.status mismatch |
| AC07 | Candidate sends quantity 3 | Mock mismatch, FAIL exit 1; zero original inventory connections |
| AC08 | Two valid mock rules match | Explicit MOCK_AMBIGUOUS, FAIL; no arbitrary response selection |
| AC09 | Candidate directly contacts blocked trap or redirected external address | Connection blocked; if isolation cannot be verified, no invocation and non-pass |
| AC10 | Two fixture runs | No shared session state; normalized assertion outcomes equal; run IDs distinct |
| AC11 | Capture body truncated or observation gaps | Required assertion INCONCLUSIVE exit 2 unless separately verified required failure; never skip to pass |
| AC12 | Secrets in header, query, path, body, error, trace and staging inputs | Zero known canary values in controlled durable outputs and logs; unknown schema metadata-only or rejection |
| AC13 | Crash during staged write | Only fully valid published manifest visible; no stale stage replay |
| AC14 | Run cancellation with in-flight request | Stop new calls; bounded cleanup; CANCELLED unless infrastructure failure, explicit evidence of uncertain work |
| AC15 | Cleanup fails after assertions pass | INFRA_ERROR exit 3; original assertions retained |
| AC16 | Invalid scenario, unknown assertion or output used as unreviewed entry | Exit 64; zero SUT requests |
| AC17 | Concurrent single-use mock requests | Exactly one state transition and one mismatch; no data race |
| AC18 | JSON with repeated keys, huge compressed body, duplicate query, encoded path or hop-by-hop nominated header | Declared compare/forward semantics preserved; invalid semantic data rejected; truncation visible |
| AC19 | HTTPS proxy using explicit test CA and wrong upstream cert | Valid trust works; wrong cert fails, no insecure fallback |
| AC20 | HTTP forward proxy and opaque CONNECT | Absolute-form forwarding qualified, CONNECT metadata only; no plaintext claim |
| AC21 | Report path unwritable | Exit 3; safe fallback summary; no false success |
| AC22 | Fresh supported host, dependencies pre-fetched, cloud credentials absent | Quickstart local pipeline; measure and document setup time against <10 min target |
| AC23 | Required failure plus gap; cancellation plus failed cleanup; advisory failure only | Outcome precedence matches CONTRACTS.md; JUnit nonpassing count agrees |

## Definition of done

- Tests are runnable from clean checkout with pinned dependencies; examples contain only synthetic data. Record command lines, expected outcomes and evidence location. Use automated test fixture assertions, not manual screenshots.
- Code review confirms API/CLI boundary and security model; relevant schema and compatibility checks pass. Race and parser fuzz smoke tests pass. Strict isolation must be validated in actual supported environment, not mocked alone.
- Every AC mapped to test ID and run evidence. No pending stub advertises supported. Failure results safe and actionable. Benchmark numbers measured, not copied from target. No issue marked complete until criteria for its slice evidenced.
- M0 blocking decisions before M1 coding: choose pinned Go version and Linux test image; verify isolated network capability, policy parsing and minimal proxy/storage spike; approve public contract and fixture. Driver selection, TLS probe matrix and Temporal runner details not M1 blockers. Naming clearance before public release, not before local prototype.
