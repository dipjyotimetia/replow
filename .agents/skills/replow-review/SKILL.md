---
name: replow-review
description: Conduct independent architecture, correctness and security review of a candidate Replow change without editing it.
---

# replow-review

Inspect base-to-candidate diff and relevant contract/spec/ACs. Review actual test logs and candidate commit; rerun safe applicable tests. Review observable behaviour, missing evidence, race/cancellation, security and isolation. Sort findings by critical/high/medium/low with source references and reproducible scenarios. Note checked and skipped tests. Require fixes or explicit human scope resolution. Never change production code or mark accepted; give review disposition and residual risks.
