# SPEC-17: Cloud Run and managed cloud platform adapters

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M0 spike/M2/M4; extensions M6  
**Prerequisites:** SPEC-02, SPEC-05, SPEC-07, SPEC-10  
**PRD traceability:** CAP-06, OPS-01; §10

## Problem Statement

Serverless workloads have no host kernel access, are autoscaled and may lose ephemeral state. Kubernetes capture assumptions do not apply.

## Solution

Provide explicit portable proxy/SDK/broker capture and deploy finite replay jobs with durable storage and IAM-controlled isolation.

## User Stories

1. As a cloud developer, I want an ingress proxy sidecar profile, so that I can record Cloud Run without kernel access.
2. As a developer, I want explicit egress endpoints, so that I know which dependencies are captured.
3. As an operator, I want durable sanitized cloud storage, so that instance termination does not corrupt committed recordings.
4. As a platform engineer, I want authenticated Pub/Sub push recorder, so that events can be captured independently.
5. As a QE engineer, I want Cloud Run Job replay, so that finite tests run without permanent workers.
6. As an operator, I want continuous worker mode for Kafka/pull, so that long-lived consumers have suitable compute.
7. As a security engineer, I want distinct service identities, so that capture and replay credentials remain separate.
8. As a developer, I want a low-cost profile without GKE/database, so that deployment stays simple.
9. As an SRE, I want cold start and CPU allocation visibility, so that incomplete background work is not hidden.
10. As a cloud developer, I want extension adapters for AWS/Azure/Cloudflare, so that the same scenario can be reused across environments.

## Implementation Decisions

- No eBPF inside Cloud Run. Ingress proxy container owns configured service port; app sidecar uses localhost. Egress routing only via explicit SDK/endpoint/proxy configuration; no transparent interception claim.
- Support sanitized object store commits (GCS first) before acknowledgement where reliability required; local disk is temporary/cache only. Commit retry idempotent, bounded batches, shutdown flush best-effort.
- Cloud Run service for capture API/mock/push; Jobs for finite replay; suitable persistent worker deployment for continuous Kafka and streaming pull. Account for CPU allocation, idle scale-down, autoscaling and concurrency.
- Use workload/service account identities and fresh test credentials; enforce project, service, region and endpoint profiles. Validate push IAM and audience routing per SPEC-10. No public unprotected ingestion.
- Low-cost reference deployment: Cloud Run + GCS + IAM; optional DB/control plane, no GKE or long-running server mandatory.
- Deployment profiles identify provider capabilities, budget, timeouts, fixture prerequisites and cleanup ownership. Terraform/Helm examples optional; no hard dependency in binary.
- M6 adapters: Lambda/ECS/Fargate, SQS/SNS/EventBridge/Step Functions; Cloud Tasks/Eventarc/Workflows/functions; Azure Functions/Container Apps/Service Bus/Event Hubs; Cloudflare Workers fetch/events; Dapr. Each publishes semantic support and isolation limits; no universal emulator.
- Cloud runtime adapters reuse same recording and replay contracts; provider-specific IDs mapped and observed, never blindly replayed.

- Cloud Run ingress proxy binds 0.0.0.0:$PORT and app listens on different localhost port; configure startup probe/order, request deadline and HTTP/2 end-to-end when gRPC is qualified. No eBPF or privileged container. Memory-backed filesystem is not durable.
- Push durable receipt committed before acknowledgment; passive HTTP recording remains best effort and gaps reported. Cloud Run Jobs exit nonzero on non-pass; job retry default zero for non-idempotent replay; idempotent report publication. Continuous pull/Kafka use explicitly provisioned worker compute, not request-idle service.
- Strict replay requires validated VPC/egress controls, scoped IAM service identities and explicit test-project allowlists; if SUT can bypass mapping or reach production, disallow strict claim. Do not claim billing alerts enforce absolute spend cap; bound owned operations and resource lifetime.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Cloud Run smoke seam: deploy proxy/app multi-container revision; authorized HTTP request produces sanitized durable snapshot; direct app egress not routed is marked unobserved.
- **T02** — Terminate instance after committed batch; inspect recording from new instance, validate digest and retry preservation.
- **T03** — Authenticated Pub/Sub push and unauthorized push cases; response success only after durable acceptance.
- **T04** — Run finite Job with isolated target, collect result from durable store; cancel and clean owned resources.
- **T05** — Test wrong IAM/project/URL mapping and budget cap; no unauthorized call or resource creation.
- **T06** — Verify low-cost profile uses only declared resources and no mandatory GKE/Postgres; verify doctor reports eBPF unavailable.
- **T07** — Prior art: Cloud Run multi-container and container contract, Jobs, Pub/Sub push; real cloud tests opt-in with separate test project and budget.

- **T08** — Smoke deploy ingress/app sidecars, restart instance and read committed evidence from GCS; no local cache reliance; verify unsupported eBPF.
- **T09** — Run Job with non-idempotent trap and failure; no automatic retry; report persists. Direct egress trap and metadata/production IAM tests gate strict mode.
- **T10** — Terminate push handler before/after receipt publication; verify retry semantics and dedup.

## Out of Scope

- Transparent serverless kernel capture, full cloud service emulation, guarantee against all cold starts or background interruptions.
- Deploying cloud resources without explicit configured credentials/approval.

## Further Notes

Reference: https://docs.cloud.google.com/run/docs/container-contract . M0 confirm proxy and push feasibility. M2 minimal Cloud Run deployment; M4 durable shared storage and operational qualification.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
