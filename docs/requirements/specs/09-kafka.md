# SPEC-09: Kafka recording, event replay and broker virtualization

**Status:** Revised v3 — proposed implementation baseline (not implemented)  
**Milestone:** M2  
**Prerequisites:** SPEC-04, SPEC-06, SPEC-07  
**PRD traceability:** CAP-05, REP-02, SIM-03; §8

## Problem Statement

Kafka applications cannot be validated by HTTP mocking alone; independent recordings miss consumer-group and transaction behaviour.

## Solution

Provide dedicated capture consumers, event replay into isolated topics, limited fake broker tests and real-broker conformance.

## User Stories

1. As a developer, I want a dedicated recording group, so that I can record messages without stealing application deliveries.
2. As a QE engineer, I want topic, key, partition and header preservation, so that I can reproduce relevant message routing.
3. As a developer, I want schema registry support, so that I can interpret Avro and Protobuf messages.
4. As an operator, I want capture lag and health, so that I know if the snapshot has gaps.
5. As a tester, I want isolated replay topics and groups, so that test messages never reach production.
6. As a QE engineer, I want ordering and count assertions, so that event regressions become visible.
7. As a developer, I want duplicate and poison event tests, so that idempotency and DLQ behavior can be verified.
8. As a tester, I want lightweight simulated broker, so that local feedback is quick.
9. As a tester, I want real Kafka fixture mode, so that group and transaction semantics can be validated.
10. As an operator, I want safe SASL/TLS and broker discovery, so that credentials and external hosts remain protected.
11. As a reviewer, I want explicit distinction between observed messages and application commits, so that false coverage claims are prevented.

## Implementation Decisions

- Use franz-go for consumer/producer and kmsg for supported codecs. Dedicated group with approved read ACLs; never reuse source app group or alter its offsets.
- Capture topic, partition, source offset, key/value, safe headers, event timestamp, schema reference and source record identity. Capture lag and observed ranges; offsets are references, not replay identities.
- Application commit, rebalance and processing outcome require instrumentation/protocol evidence; independent subscription cannot infer them.
- Map topics, cluster, groups and partitions explicitly to test environment. Preserve per-partition/key ordering as configured; target allocates offsets. Validate discovered broker addresses and TLS/SASL credentials under SPEC-02.
- Resolve approved schemas through SPEC-14; secret field redaction before persistence; unknown format metadata-only/reject unless explicitly safe.
- Use kfake for published subset and fault responses; real isolated Kafka via fixture lifecycle for consumer groups, transactional semantics and version conformance.
- Fault scenarios include duplicate, poison message, partition delay, throttle, restart and transaction abort only where backend supports them; legal broker semantics respected.
- Record sanitized durable acceptance before committing recorder offsets in M2 reliable mode; recover idempotently using source identity within configured capture scope.

- Require explicit start policy `earliest`, `latest` or bounded source offsets; record assigned partitions and start/end observed offsets, isolation level and retention gaps. Never mutate source group; disable auto-commit for reliable capture, commit highest contiguous durably accepted offset per partition and generation; stop on rebalance or safely finalize ownership.
- Use stable source cluster/topic identity + partition/offset for dedup, but preserve separately observed delivery evidence. Replay maps key, safe headers, partition policy; target assigns offsets and timestamps per selected backend policy. Reject incompatible partition mapping rather than silently lose order.
- For M2 default real disposable Kafka for acceptance and kfake optional fast fault tests; no promise of transactions/exactly-once or proxy capture unless separately qualified. Schema resolver for schema-dependent payloads is an explicit milestone dependency.

## Testing Decisions

Tests assert observable outcomes at the stated seam rather than private functions, call counts or internal layouts. Proposed prior art is listed below; no Replow implementation or test suite has been supplied. Use synthetic fixtures and pinned dependency versions.

- **T01** — Real broker seam: publish keyed events; app dedicated group still receives all; recorder independently stores sanitized expected events.
- **T02** — Replay to isolated topic; compare ordering/key/header/payload and confirm original production trap topic gets zero records.
- **T03** — Restart recorder after durable append before commit; verify deduplication or explicit duplicate evidence, not silent loss.
- **T04** — Schema mismatch and unknown codec yield classified incomplete result; canaries absent.
- **T05** — Run kfake supported subset and real broker conformance; report limitations distinctly.
- **T06** — Inject duplicates and poison messages; observe consumer idempotency and DLQ through actual app events.
- **T07** — Simulate advertised listener outside policy; no connection occurs.
- **T08** — Prior art: franz-go testing/kfake and Testcontainers real Kafka; pin broker/client versions.

- **T09** — Crash after persisting offset N+1 with N pending; verify no commit skips N. Restart, observe dedup and no source group changes.
- **T10** — Run two partitions with same key and repeated payloads, explicit mapping; preserve per-partition order, distinguish fresh offsets. Reject missing mapping or outside advertised broker.
- **T11** — Exercise real Kafka producer/consumer with known ACLs; compare source group offsets before/after recorder, verify no production publish.

## Out of Scope

- Full Kafka broker reimplementation, identical source offsets, global order, transaction equivalence in fake backend.
- Universal transparent Kafka proxy interception in M2.

## Further Notes

ADR: supported Kafka versions, compression and schema registry authentication. M2 broker-native capture is primary; wire proxy advanced only after discovery/security spike.

**Review gate:** Confirm the public testing seam and applicable milestone slice before publishing to the project tracker. Cross-cutting contracts in [CONTRACTS.md](../CONTRACTS.md) take precedence over ambiguous earlier wording; [M1-IMPLEMENTATION.md](../M1-IMPLEMENTATION.md) defines the initial vertical slices. No implementation or conformance evidence is implied by this document.
