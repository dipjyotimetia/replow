---
name: replow-security
description: Threat-model or test Replow privacy, authorization, sandbox and replay isolation boundaries.
---

# replow-security

Read SPEC-02 and relevant protocol/deployment specs plus CONTRACTS.md. Map raw input -> bounded decoding -> sanitization -> persistence -> evidence. Check headers, paths, body, errors, metadata, staging, crash paths and export for synthetic canary leaks. Validate explicit destination mapping, DNS/redirect/broker discovery checks, TLS, policy expiry, no fallback and isolation beneath SUT. Use only approved synthetic endpoints and isolated environment; do not access real secrets or run privileged commands without approval. Report missing proof as blocked/non-pass. No silent bypass or scope changes.
