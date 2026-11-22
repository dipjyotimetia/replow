# M0-BOOTSTRAP review

Reviewed implementation `05ac634` and handoff `8df1531` for SPEC-01 and SPEC-22. The initial commit imports the starter, so the follow-up diff contains only the ledger, progress summary and evidence. This review was performed in the implementation conversation. Independent reviewer sign-off and human acceptance remain pending. No product acceptance IDs apply.

## Findings

- **Medium — Hosted runner qualification is missing.** The task completion condition requires runner verification, but [.github/workflows/ci.yml](../../.github/workflows/ci.yml) has no recorded run on its Ubuntu 24.04 runner. The Linux wheel download covers package availability. A hosted run is still needed to verify action execution, the resolved runner image and Python patch, Go 1.27.4 setup, and the Linux race test. The local repository has no configured remote.
- **Low — Go installation provenance is incomplete.** The exact local version and build metadata match the pin. The [bootstrap evidence](M0-BOOTSTRAP.md) has no checksum for the local installer, and the action SHAs were matched to official tags without separate signature verification. Retain these limitations when deciding whether the evidence meets the project's provenance needs.

## Reproduction and disposition

On Darwin arm64 with Go 1.27.4 and Python 3.12.6, reran `GOCACHE="$PWD/tmp/m0/go-cache" GOMODCACHE="$PWD/tmp/m0/go-mod" GOPROXY=off GOSUMDB=off make check PYTHON=.venv/bin/python`. Specification validation, formatting, vet, unit and race tests, and the build passed. The validator reported 22 specs, six schemas and 153 relative links at the review input revision. `./bin/replow --help` printed scaffold usage and `.venv/bin/python -m pip check` reported no broken requirements. `git diff --check 05ac634 HEAD` passed. `make gate TASK=M0-BOOTSTRAP` rejected the review entry as expected. Hosted CI and product acceptance were outside this local rerun.

Disposition is to keep the task in review pending hosted runner evidence or explicit human resolution of that completion condition.
