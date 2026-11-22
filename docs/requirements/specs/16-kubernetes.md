# SPEC-16: Kubernetes and GKE capture and isolated test deployment

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M4  
**Prerequisites:** SPEC-02, SPEC-07, SPEC-11  
**PRD traceability:** CAP-02, SIM-03, OPS-01; §10

## Problem Statement

Platform teams need scoped, repeatable capture and replay across workloads without granting broad collector privileges.

## Solution

Deploy a separate scoped node sensor and optional operator with explicit workload selection, policy expiry, test namespace provisioning and evidence.

## User Stories

1. As a platform engineer, I want Helm-based deployment, so that installation is repeatable.
2. As a workload owner, I want namespace and label-scoped capture, so that unrelated workloads remain private.
3. As an operator, I want minimal sensor privileges, so that control plane runs without host access.
4. As a QE engineer, I want declarative recording and replay jobs, so that tests fit Kubernetes operations.
5. As a security engineer, I want admission validation, so that dangerous resource requests are rejected.
6. As a developer, I want isolated mock services, so that dependency routing is controlled.
7. As an operator, I want status and finalizers, so that resources have visible lifecycle and cleanup.
8. As an SRE, I want node compatibility and loss metrics, so that unsupported workers are identifiable.
9. As a platform engineer, I want CNI-aware egress enforcement, so that replay cannot escape isolation.
10. As an operator, I want bounded CPU and storage quotas, so that test runs do not destabilize cluster.

## Implementation Decisions

- Helm installs sensor DaemonSet separately from API/operator. Sensor needs qualified host capabilities and local filtering; control plane runs least-privileged.
- Propose CapturePolicy, Recording, ReplayRun, MockService CRDs with namespace ownership, selector, authorized scope, policy digest, deadline, resource budgets, status conditions and immutable result refs.
- Reconcile idempotently; use observed generation and finalizers for owned cleanup, avoid deleting user workloads. Admission validates policy before capture/run.
- Use Kubernetes Jobs for finite replay, disposable namespace/labels for fixtures, explicit service mapping and credentials.
- NetworkPolicy only trusted if CNI enforces it; verify with trap test plus identity and DNS restrictions. Otherwise refuse strict mode.
- Node doctor reports kernel/TLS compatibility and capabilities; unsupported node selection produces partial or rejected capture, not silent success.
- Use object store for shared sanitized recording data and optional metadata DB; authenticate sensor-to-collector. Backpressure and disconnect behaviour SPEC-04.
- Support basic kind/minikube integration and qualified GKE node types; restricted/serverless nodes use proxy/SDK, not privileged sensor assumptions.

- Use namespaced CRDs with immutable policy/run refs, resource ownership UID and observedGeneration. Capture admission checks explicit namespace authorization; node sensor rechecks workload identity and policy deadline locally.
- Qualify node permissions with real clusters; GKE managed/restricted variants not presumed BPF-capable. Require enforced network isolation below workload (including direct IP/DNS/metadata) before strict Job; reject hostNetwork, privileged SUT or host mounts.
- Finalizers bounded with visible cleanup pending/error; never silently remove ownership evidence or delete unowned objects. Reconcile jobs by deterministic run UID, not display name.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Cluster API seam: apply capture policy selecting one of two workloads; only authorized events appear in recording.
- **T02** — Apply invalid cross-namespace selector/over-budget request; admission denies.
- **T03** — Run isolated replay Job and mock service; observe report, resource status and zero egress trap connections.
- **T04** — Restart operator during reconciliation; no duplicate jobs or unsafe cleanup; status converges.
- **T05** — Delete owned run; finalizer cleans only owned resources and reports failure if blocked.
- **T06** — Verify unsupported kernel/node and absent CNI enforcement produce non-passing strict readiness.
- **T07** — Prior art: controller-runtime envtest for API contracts plus actual kind/GKE integration for networking and eBPF; use cluster-visible behavior.

- **T08** — Try forged namespace labels, workload rescheduling/PID reuse, missing CNI enforcement and hostNetwork SUT; no unsafe capture or strict run.
- **T09** — Delete/recreate same resource name with new UID during cleanup; preserve unrelated resource. Restart controller and verify one owned run job.

## Out of Scope

- Mandatory service mesh, universal Kubernetes node support, production fault injection, cross-cluster federation.

## Further Notes

M0 validate permission and deployment feasibility; M4 qualify exact node/kernel/CNI matrix. CRD group/domain remains provisional.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
