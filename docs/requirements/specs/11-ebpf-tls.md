# SPEC-11: Linux eBPF capture and TLS compatibility

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0 spike/M4 qualification  
**Prerequisites:** SPEC-04, SPEC-05  
**PRD traceability:** CAP-02, CAP-03; §5.1

## Problem Statement

Developers want passive capture without application changes, but kernel and TLS support varies and incomplete capture is dangerous when treated as truth.

## Solution

Build a scoped Linux sensor with Go userspace and small CO-RE C probes, clear compatibility reporting, bounded stream reconstruction and explicit TLS fallbacks.

## User Stories

1. As an operator, I want kernel and privilege discovery, so that I know whether capture is supported.
2. As a workload owner, I want PID and cgroup scoping, so that other processes are not recorded.
3. As a developer, I want inbound and outbound socket observation, so that dependencies can be reconstructed.
4. As an SRE, I want non-blocking event export, so that capture does not stall application traffic.
5. As an operator, I want drop and truncation counters, so that replay evidence can be qualified.
6. As a developer, I want supported TLS plaintext boundaries, so that encrypted APIs can be recorded when allowed.
7. As a security engineer, I want no TLS key extraction, so that capture does not undermine transport security.
8. As an operator, I want clean probe detach, so that the host is not left instrumented.
9. As a developer, I want proxy/SDK fallback, so that unsupported runtimes remain usable.
10. As a tester, I want stream reconstruction and multiplexing support declarations, so that partial bytes are not mistaken for complete requests.

## Implementation Decisions

- Use cilium/ebpf + bpf2go with C/Clang CO-RE objects; kernel BTF, supported hooks, privileges and architecture checked in doctor. Avoid requiring blanket privileged containers where narrower capabilities work.
- Use socket lifecycle tracepoints plus fentry/fexit or kprobe fallback as qualified; identify workload by cgroup, process identity and connection lifetime, handle PID reuse.
- Bound byte copy and ring buffer. Passive overload drops with counters; never block application calls. Raw bytes ephemeral and policy-limited before durable sinks.
- Uprobes/uretprobes at approved OpenSSL/Go TLS boundaries only for qualified versions/architectures; avoid universal plaintext claim. JVM/.NET/rustls etc use qualified instrumentation or explicit proxy.
- Reassemble partial reads/writes and directions; record gaps, truncation and encryption uncertainty. HTTP/2 stream parsing delegated to SPEC-08; no inferred complete exchange from packet presence alone.
- Scope and expiry enforced at sensor; privilege-separated deployable agent with authenticated collector. Filter traffic before copy where feasible; scrub raw error paths.
- Detach probes and release resources on stop; verify policy expiration even if collector disconnected. XDP/TC packet diagnostics optional research, not MVP requirement.
- Publish kernel/distribution/runtime/TLS matrix with exact tested versions and test evidence; fallback must not silently degrade assertions.

- M0 qualify one Linux x86_64 kernel with BTF and one tested OpenSSL build; M4 expand via evidence, not guessed support. Record actual supported kernel, C compiler, BPF object build, arch, hook, runtime/library fingerprint, privileges and limitations. Go TLS uprobes are experimental until ABI/return correlation tested.
- Record successful return-byte counts rather than attempted buffer sizes; bound per-call copies and handle vectored I/O, partial results, reused file descriptors, PID namespace and container/process restart; unsupported I/O paths explicitly incomplete (including io_uring/sendfile until qualified).
- Ring reservation failure increments scoped counters; heartbeat and sequence gap detect missing tails; never infer silence as loss-free. No raw BPF pin/map exposure to untrusted processes. Detach only owned links and clear owned sensitive maps on exit; enforce expiry in sensor even without collector.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Highest seam: authorized Linux fixture app + actual sensor + snapshot inspection; compare known HTTP request/response bytes and identity.
- **T02** — Two cgroups and PID reuse fixture; only approved workload recorded.
- **T03** — Saturate ring buffer; verify loss metrics, bounded resources, application remains responsive and recording partial.
- **T04** — Supported OpenSSL and Go TLS fixtures; plaintext redacted correctly; unsupported TLS yields metadata/incomplete.
- **T05** — No BTF/permissions or unsupported kernel fixture; doctor explains and no partial probes left attached.
- **T06** — Kill collector, expire policy, detach sensor; verify capture stops and resources cleaned.
- **T07** — Benchmark capture off/on with fixed workload; publish overhead and fidelity against SPEC-22.
- **T08** — Prior art: cilium/ebpf, Grafana Beyla, kernel BPF selftests; VM matrix plus real protocol fixtures.

- **T09** — Run plain HTTP with partial writes, FD/PID reuse, concurrent processes, unsupported I/O and forced ring overflow; compare authorized application fixture counts and loss flags.
- **T10** — Run TLS with exact qualified library and another unqualified build; only qualified plaintext is decoded, opaque data never exposed as complete.
- **T11** — Kill sensor/collector independently and wait for expiry; check no lingering owned attachments and incomplete capture state.

## Out of Scope

- eBPF on Cloud Run or arbitrary non-Linux hosts, all TLS versions, universal encrypted traffic decryption, full packet-sniffer product.

## Further Notes

M0 only feasibility; do not block M1 on eBPF. M4 release gate requires supported kernel/TLS list, privilege threat review and reproducible benchmark.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
