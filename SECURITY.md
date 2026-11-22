# Security

Pre-implementation project; no supported production release. Do not use with live or sensitive traffic. Do not post vulnerabilities, credentials, customer payloads, internal endpoints or sensitive logs in public issues. Once a repository is established, enable GitHub private vulnerability reporting and publish maintainer-approved reporting contact/routing and support policy before public release. Until then, report privately to the repository owner through an agreed channel. No invented address or response SLA.

Authorization, redaction before persistence, bounded processing, immutable snapshot verification, explicit replay routing, least privilege and independent runtime isolation are mandatory per SPEC-02 and CONTRACTS.md. Privileged eBPF and cloud qualification are separately approved. Never use host secrets for tests.
