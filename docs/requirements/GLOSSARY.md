# Domain glossary

| Term | Meaning |
|---|---|
| Capture provider | Authorized source of observed events; not synonymous with protocol adapter. |
| Protocol adapter | Decode, sanitize, match and normalize protocol-specific semantics. |
| Behaviour event | Immutable observed phase with identity, evidence, timestamp domain and completeness. |
| Causal link | Typed relationship with provenance and confidence, not a timestamp guess. |
| Recording / snapshot | Immutable sanitized event dataset and verified manifest; snapshot identified by digest. |
| Scenario | Reviewed selection of entry points, expectations, variables and boundaries over recording. |
| Environment profile | Test-only target mappings, backend configuration and credential references. |
| Capture policy | Authorized scope, expiry, redaction and resource bounds. |
| Replay driver | Prepares, executes, observes and cleans a selected protocol/platform interaction. |
| State provider | Explicit fixture seed/reset/verify lifecycle for hidden state. |
| Strict mock | No ambiguous or unmatched dependency fallback; unauthorized egress prohibited. |
| Coverage | Observed support/gaps, not proof of full application coverage. |
| Inconclusive | Required evidence missing or incompatible; never pass. |
| Infra error | Environment/runner problem, not an application regression. |
| Native history replay | Temporal SDK checks workflow code against history without executing recorded activities. |
| Fresh execution | New isolated workflow run with real/mocked activity dependencies. |
| Campaign | A bounded multi-stage run of scenarios; optionally coordinated using Temporal. |
| Synthetic scenario | Derived or deliberately authored fixture; distinct from observed behavior. |
| Conformance | Tested capability for explicitly qualified versions/backend; not universal compatibility. |
