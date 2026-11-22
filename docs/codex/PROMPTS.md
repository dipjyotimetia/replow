# Codex milestone prompts

Paste one prompt at a time. For a multi-step implementation, use `/goal` followed by the prompt if your client supports Goals. For bootstrap/review use a normal prompt. Always start from the actual repository root and the current ledger. Review references before granting external access.

Common suffix for every implementation task: use `$replow-implement`, record failing and passing tests and exact commands, run applicable `make check`, provide sanitized evidence file and tested commit, move task to review (not accepted), stop with a blocker rather than weaken the spec.

## M0-BOOTSTRAP

```text
Verify this starter kit in the real repository. Read AGENTS.md, PLANS.md and the v3 index; run make validate-docs and make check with the pinned candidate Go version. Resolve the Go module identity with the owner before adding imports. Inspect GitHub CI, resolve approved immutable action SHAs and dependency locking, establish a branch/review workflow. Do not implement product features or publish anything. Record actual evidence and propose the task for review.
```

## M0-CORE-SPIKE

```text
Perform bounded M0 feasibility experiments for authorized local HTTP proxy, policy parsing, atomic sanitized snapshot publication and strict Linux internal container isolation with direct and redirect trap tests. Use disposable synthetic fixtures. Ask for approval before Docker/privileged changes, and do not substitute mocked isolation evidence. Report feasibility, limitations, exact runtime/image and proposed ADRs; do not implement production features.
```

## M0-ADAPTER-SPIKES

```text
Review the relevant v3 protocol specs and official sources for eBPF/TLS, gRPC, Kafka, Pub/Sub, Cloud Run and Temporal (native history replay vs fresh execution). Document feasibility and later independent qualification; run only approved disposable local experiments. Explicitly mark untested capabilities. Do not deploy or change production code.
```

## M0-GATE

```text
Review M0 evidence and identify unresolved blockers. Propose approval of the public CLI/HTTP testing seam, pinned toolchain, Linux profile and shared contracts. Do not approve on behalf of the owner. Stop before product coding until human acceptance.
```

## M1-A

```text
Complete M1-A only: implement CLI, bounded explicit reverse proxy, approved capture policy, pre-persistence sanitization, immutable snapshot and inspect. Verify AC01–AC04 via failing then passing public CLI/HTTP tests. Preserve original contracts and no secret persistence. Do not implement mock/replay or future adapters.
```

## M1-B

```text
Complete M1-B only with accepted M1-A. Implement strict mock matching, reviewed scenario input, isolated replay, assertions and JSON/JUnit result. Verify AC05–AC10 in canonical checkout fixture, actual direct/redirect trap isolation, and intentional regression. Never label diagnostic proxy as strict. No broker, eBPF or Temporal.
```

## M1-C

```text
Complete M1-C only. Verify AC11–AC18: incomplete evidence, secret canaries, crash during stage, cancellation, cleanup error, invalid scenario, concurrent one-use state and HTTP edge cases. Follow normative result precedence. Run race and parser fuzz smoke checks. Stop if environment cannot prove a required gate.
```

## M1-D

```text
Qualify M1-D against AC19–AC23 and regression AC01–AC18. Deliver explicit HTTPS/forward HTTP and opaque CONNECT semantics, report failure handling, offline quickstart and measured setup, CI and compatibility limitations. No release tag/publish; require human review and acceptance.
```

## REVIEW

```text
Independently review the candidate diff and test evidence against the exact specs, ACs and CONTRACTS.md. Check isolation bypass, unsafe durable data, resource bounds, concurrency, partial capture, status precedence and actual external behaviour. Reproduce relevant safe tests; report findings by severity with file/line, reproducer and applicable IDs. Do not edit production code or approve acceptance.
```

## NEXT

```text
After M1 acceptance, read engineering/tasks.json and make status. Select exactly one human-approved dependency-unblocked task. Write a bounded plan with concrete adapter tests and qualification prerequisites before implementing. Do not broaden scope or change shared contracts in parallel without approval.
```

