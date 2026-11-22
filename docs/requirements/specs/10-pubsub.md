# SPEC-10: Google Cloud Pub/Sub capture and simulation

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M2  
**Prerequisites:** SPEC-04, SPEC-06, SPEC-07  
**PRD traceability:** CAP-05, CAP-06, REP-02; §§8,10

## Problem Statement

Pub/Sub delivery, acknowledgement and ordering semantics differ from Kafka, and a separate recording subscription cannot prove application processing.

## Solution

Provide independent subscription recording, authenticated push capture, emulator-based local replay and real-cloud conformance where required.

## User Stories

1. As a developer, I want a separate recording subscription, so that I can capture without changing the application subscription.
2. As an operator, I want authenticated push ingestion, so that public event endpoints cannot accept untrusted messages.
3. As a developer, I want ordering keys and attributes, so that I can reproduce routing and correlation.
4. As a QE engineer, I want ack and retry observation when instrumented, so that I can verify subscriber handling.
5. As a tester, I want emulator support, so that local tests do not need cloud credentials.
6. As a tester, I want isolated real project mode, so that IAM and cloud-only delivery guarantees can be tested.
7. As a developer, I want duplicate and deadline-expiry scenarios, so that I can test idempotency.
8. As an operator, I want durable recording before acknowledgement, so that serverless retries do not silently lose accepted events.
9. As a reviewer, I want visible distinction between source IDs and target IDs, so that tests do not assume provider-generated IDs stay constant.
10. As a security engineer, I want least-privilege project and subscription mapping, so that recording cannot mutate source application resources.

## Implementation Decisions

- Use official Pub/Sub Go v2 client. Accept pre-provisioned authorized subscription by default; provisioning is explicit and tracked as owned resource. Never modify app subscription or use its ack IDs.
- Support push and streaming pull recording; verify push OIDC issuer/audience/service identity or platform-enforced equivalent. Reject malformed or oversized envelopes.
- Capture topic/subscription, source message ID, attributes, ordering key, publish/observed time, delivery attempt when exposed; actual app ack/nack/deadline evidence via SDK hooks.
- For reliable ingestion, durably commit sanitized event before ack/2xx; dedupe logical records by project/topic/source message ID and keep observations separately; preserve delivery attempt evidence where observable.
- Use emulator locally; isolated real project for IAM, exactly-once and unsupported emulator features. Exactly-once is not a push guarantee; do not infer it from emulator tests.
- Map project/topic/subscription explicitly; target IDs are newly generated; source IDs retained only as sanitized correlation attributes when approved.
- Simulate retries, DLQ, ordering and negative acknowledgements only within actual backend guarantees. SDK auth uses fresh test identity, not capture credentials.
- Expose push/pull capability, completeness and costs/quotas in provider health.

- M2 uses explicit authorized recording subscription; document new subscription only sees eligible messages under its retention/creation settings. Publish capture is not evidence of app consumption. Separate logical message ID from observation attempt IDs; ack/nack app evidence requires instrumentation.
- For pull, extend lease using supported client behavior while durable acceptance pending, ack only after committed sanitized journal receipt; bounded retry, nack or expiry when acceptance fails. Push verifies identity (platform IAM or explicit OIDC validation) and uses documented acknowledging status; do not claim client can observe ack receipt.
- Emulator suite does not qualify IAM, retention, protobuf schema or exactly-once; real opt-in project tests cover cloud-only guarantees. Preserve ordering key and attributes, map target project/topic/subscription, fresh IDs and ack tokens. No direct publish with source credentials.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Emulator seam: publish message, independent recorder and application subscription both receive; compare metadata and safe payload.
- **T02** — Push endpoint rejects unauthorized identity and malformed envelope; accepts valid test fixture only after durable write.
- **T03** — Crash/retry after commit before acknowledgement; verify duplicate delivery evidence and one logical record where configured.
- **T04** — Replay to mapped project/topic; assert generated ID differs, preserved key/attributes and no source mutations.
- **T05** — Exercise nack/deadline, duplicate, ordering key and DLQ using emulator-supported subset; cloud-only tests separately labeled.
- **T06** — Observe actual app ack via instrumented fixture; uninstrumented required ack assertion is INCONCLUSIVE.
- **T07** — Prior art: Google Pub/Sub emulator, authenticated Cloud Run push examples, cloud smoke tests with explicit budget.

- **T08** — Push same source ID twice due to uncertain ack; retain logical event once, observation attempts independently. Kill before durable receipt and ensure failure/redelivery, after receipt retry idempotently.
- **T09** — Try wrong project, token audience, service identity and forged envelope; reject before persistence.
- **T10** — Mark exactly-once request against emulator/push unsupported; real pull conformance only after explicit enablement, fresh IDs and tested region.

## Out of Scope

- Full Pub/Sub service implementation, blanket exactly-once claims, modification of existing application subscriptions.

## Further Notes

Decide push validation boundary (IAM gateway vs verified JWT), deduplication retention and supported emulator versions. Cloud Run uses SPEC-17.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
