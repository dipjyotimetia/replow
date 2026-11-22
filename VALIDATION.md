# Packaging validation — 22 November 2026

Scope: repository starter, not implementation qualification. The original v3 specification files (47) are preserved byte-for-byte. No tasks are accepted, no real infrastructure is deployed, and no product acceptance tests have been run.

| Check | Observed result |
|---|---|
| v3 source file comparison | 47/47 identical |
| Spec template / IDs | 22 specifications and 224 indexed testing decisions checked |
| Dependencies / PRD mappings | Acyclic hard prerequisites; 21 requirement mappings checked |
| Contract schemas | 6 Draft 2020-12 schemas valid; 9 synthetic instance objects valid; 2 invalid instances rejected |
| Snapshot example | Manifest, policy, segment and blob digests, sizes and event references verified |
| Task queue | 30 tasks; acyclic ordered dependencies; AC01–AC23 assigned once; all pending |
| Gate negative checks | M1-A pending rejected; fabricated acceptance missing prerequisites rejected; acceptance without evidence rejected |
| Relative Markdown links and skills | Relative targets and 5 skill manifests validated |
| CI and issue form YAML | Parsed locally; GitHub Actions execution not performed |
| Go format, vet, unit tests, race tests and build | Passed on Go 1.23.2 linux/amd64 in a temporary copy with only the version pin changed; 2 bootstrap test functions; help returns 0 and unsupported record returns 64 |
| Exact proposed Go 1.27.4 version | Not installed in packaging environment. Correctly rejected by `make toolchain` when available version was 1.23.2. Validate original pinned kit on actual M0 developer/CI environment. |

Run `make validate-docs`, `make status`, and (after installing the exact toolchain and development dependencies) `make check` to reproduce applicable scaffold checks. `make gate TASK=M1-A` is expected to return nonzero at initialization. The temporary Go compatibility test did not alter the delivered pin. Latest supported patch selection was checked against [Go release history](https://go.dev/doc/devel/release) (Go 1.27.4 listed 10 November 2026); M0 still records the actual chosen toolchain and qualified Linux runtime.

No claim is made about capture fidelity, replay safety, product performance, isolation, protocol compatibility or release readiness. CI action major tags and transitive development dependencies are bootstrap choices to review/lock in M0. The queue validates structural evidence links, not authenticity or current applicability; humans independently review and rerun tests. Naming, module identity, ADR approval, exact toolchain, actual GitHub CI execution and isolation qualification remain M0 work.
