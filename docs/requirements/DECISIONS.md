# Decision register

v3 proposed decisions, not formally approved ADRs. Cross-spec contracts are the coding baseline pending review. M0 must verify toolchain, isolation and feasibility; later adapter decisions do not block M1.

| Decision | Proposed resolution | Approval / spike |
|---|---|---|
| ADR-01 language | Go + C/CO-RE; Rust only measured need | 01, 11 benchmarks |
| ADR-02 architecture | Modular monolith, privilege-separated sensor | 01, 04 |
| ADR-03 schema | v0.1 exact-byte JSON manifest, NDJSON segments and sanitized blobs; versioned | 03 round trip |
| ADR-04 privacy | Pre-persistence sanitize, fail closed, approved histories only | 02, 13 threat review |
| ADR-05 strict isolation | Profile + checked destination + enforced network boundary | 02, 16, 17 trap tests |
| ADR-06 matching | Explicit predicates, ambiguity fails, typed session vars | 06 |
| ADR-07 storage | Local files first, rebuildable index optional; shared object store, optional DB | 03 crash tests; driver selection open |
| ADR-08 broker fidelity | Real Kafka / PubSub emulator + cloud conformance | 09, 10 |
| ADR-09 Temporal separation | SDK runner vs fresh execution vs optional campaign scheduler | 13, 19 |
| ADR-10 TLS matrix | Qualified probes, no universal decryption | 11 kernel/runtime spike |
| ADR-11 Cloud Run | Explicit proxy/SDK, no eBPF, durable before ack | 17 smoke test |
| ADR-12 external adapters | In-process first, versioned subprocess/gRPC or WASM later | 01, 20 security review |
| ADR-13 result taxonomy | Pass/fail/inconclusive/infra/cancelled | 01, 07 |
| ADR-14 governance | Apache-2.0 userspace, compatible probe licenses, signed releases | 22 license review |
| ADR-15 naming | Replow provisional | trademark/domain/registry checks before launch |

Open: minimum Linux kernel/distributions, exact Go/TLS versions, SQLite driver, capture retention and budgets, SDK runner encoding, registry support, auth provider, cloud costs, benchmark hardware. See individual specs for decision-specific gates.

## Resolved for M1

See CONTRACTS.md: result precedence, exact-byte hashing, default limits, no SQLite requirement, strict network isolation, explicit mock matching, and CLI semantics. The M0 gate approves the public seam and pinned toolchain rather than reopening these choices without evidence.
