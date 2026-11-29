# M0-BOOTSTRAP evidence

Status is proposed for review. Tested source is `05ac634f656a1c7e78de0e835da871007431e483` on `m0-bootstrap`. The build reported that revision with `vcs.modified=false`. The environment was Darwin 27.2.0 arm64, Go 1.27.4 with CGO enabled, and Python 3.12.6 with pip 24.2 in a fresh virtual environment. No container runtime was used. The validator used the synthetic fixture and its checked digests at the tested revision.

SPEC-01 and SPEC-22 apply to bootstrap. The task has no product acceptance IDs. The checks below establish local build and evidence plumbing. SPEC-01 and SPEC-22 product and release tests remain pending.

| Check | Command | Observed result |
| --- | --- | --- |
| Starter baseline | `make check` | Specification validation passed. The toolchain gate failed with `Expected toolchain go1.27, got go1.27.4`. |
| Clean candidate | `GOCACHE="$PWD/tmp/m0/go-cache" GOMODCACHE="$PWD/tmp/m0/go-mod" GOPROXY=off GOSUMDB=off make check PYTHON=.venv/bin/python` | Passed specification validation, formatting, vet, unit tests, race tests and the trimpath build. An earlier run with the default module cache emitted a sandbox write warning. The command shown used a workspace-local module cache and completed without that warning. |
| Complete specification pack | `make validate-docs PYTHON=.venv/bin/python` (also run by `make check`) | Checked 22 specs, 224 indexed test decisions, 21 PRD mappings and acyclic prerequisites. Checked six schemas, nine valid instances, two rejected invalid instances, fixture hashes and references, 30 tasks, one assignment per AC01–AC23, 151 relative links on the tested commit and five skill manifests. |
| Module and scaffold | `GOTOOLCHAIN=local GOMODCACHE="$PWD/tmp/m0/go-mod" GOPROXY=off go list -m all`, `go version -m ./bin/replow`, `./bin/replow --help` | The module and build path match `github.com/dipjyotimetia/replow`. The module list contains only Replow. The binary reports Go 1.27.4 and prints scaffold usage. |
| Python lock | `python3 -m venv .venv`, `PIP_CONFIG_FILE=/dev/null .venv/bin/python -m pip --isolated install --index-url https://pypi.org/simple --no-cache-dir --require-hashes --only-binary=:all: -r requirements-dev.txt`, `.venv/bin/python -m pip check` | Installed the 18 direct and transitive packages from wheels with verified hashes. No broken requirements. Hashes were taken from each pinned PyPI release. |
| Linux wheel availability | `PIP_CONFIG_FILE=/dev/null .venv/bin/python -m pip --isolated download --index-url https://pypi.org/simple --no-cache-dir --require-hashes --only-binary=:all: --platform manylinux_2_17_x86_64 --python-version 3.12 --implementation cp --abi cp312 -d tmp/m0/linux-wheels -r requirements-dev.txt` | Downloaded 18 hash-verified wheels on the Mac for the proposed Linux x86-64 runner. Linux execution remains pending. |
| Action pin provenance | `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_TERMINAL_PROMPT=0 git -c credential.helper= ls-remote "https://github.com/actions/$repo.git" "refs/tags/$tag" "refs/tags/$tag^{}"` | Official remotes reported checkout v7.0.1 at `3d3c42e5aac5ba805825da76410c181273ba90b1`, setup-go v7.1.0 at `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`, and setup-python v7.1.0 at `6d4fd22b20465ccc0f7354476588e8df7c9ca0e0`. These match the CI pins. The unauthenticated GitHub commit API returned HTTP 403, so signature status was not established. |
| Review handoff | `make status`, `make gate TASK=M0-BOOTSTRAP` | The status lists M0-BOOTSTRAP in review and both dependent spikes waiting. The gate exits nonzero with `M0-BOOTSTRAP: not accepted (review)`. |

## Open decisions

- Go 1.27.4 matches the module, exact local pin and official release history. Formal toolchain approval and separate verification of the local installation's download checksum are pending. [Go release history](https://go.dev/doc/devel/release#go1.27.4)
- The local repository is initialized and the module path is confirmed in the build. No remote is configured [correction 2026-11-29: stale; see "Round 2 corrections" below]. Confirm the hosting namespace and working name before publication. Name clearance remains open.
- The workflow uses the hosted Ubuntu 24.04 label, read-only repository permissions, checkout without persisted credentials, and an unprivileged scaffold job. The runner image and Python 3.12 patch can roll. A hosted run and its image/version evidence remain pending, along with branch protection settings. [GitHub Ubuntu 24.04 runner inventory](https://github.com/actions/runner-images/blob/main/images/ubuntu/Ubuntu2404-Readme.md)
- Independent reviewer and human approval are pending. M0-CORE-SPIKE and M0-ADAPTER-SPIKES become eligible once bootstrap is accepted. Isolation, adapter feasibility and product acceptance remain downstream.

## Follow-up 2026-11-29: hosted CI workflow YAML syntax fix

Scope: `.github/workflows/ci.yml` only. Base was `393c68b`. The fix is in the commit that adds this section (see the handoff report for the tested commit). Environment: Darwin 27.2.0 arm64, system Python 3.12.6 with PyYAML 6.0.2 (installed system-wide, not in the hash-locked `requirements-dev.txt`, so it is not a project dependency), Go 1.27.4. `actionlint` is not installed locally, so it was not run, and nothing was installed. No network and no container runtime were used.

Problem: every hosted run of the workflow failed in 0s with 0 jobs. GitHub annotated it as "Invalid workflow file: .github/workflows/ci.yml#L29 - You have an error in your yaml syntax on line 29". This was the open Medium finding "no hosted runner evidence" in `M0-BOOTSTRAP-REVIEW.md`. The earlier local checks never parsed the workflow as YAML, so they could not catch it.

| Step | Command | Observed result |
| --- | --- | --- |
| Red | `python3 -c "import yaml,sys; yaml.safe_load(open('.github/workflows/ci.yml'))"` | `yaml.scanner.ScannerError: mapping values are not allowed here  in ".github/workflows/ci.yml", line 29, column 71`. Line 29 is the unquoted `run: python -m pip install --require-hashes --only-binary=:all: -r requirements-dev.txt`. |
| Fix | Wrapped that one `run:` value in double quotes. The command text is unchanged. | One-line diff in `.github/workflows/ci.yml`. |
| Green | `yaml.safe_load` on the file, then assert the `run` strings of `jobs.check.steps` equal the three intended commands | Parsed. The run strings were `python -m pip install --require-hashes --only-binary=:all: -r requirements-dev.txt`, `make check PYTHON=python` and `./bin/replow --help`. The assertion passed. |
| Regression | `make check` | Passed: specification validation, vet, unit tests, race tests and the trimpath build. |

Limitations:

- Hosted-runner execution is still PENDING. It needs the human to push and GitHub to run the workflow, and the agent cannot push. Until a hosted run is observed, a parse-clean file does not show that the workflow succeeds, and the review finding stays open. After that run, record the run URL, the runner image and Python versions, and the result.
- PyYAML parsing is a proxy for GitHub's parser, not proof of workflow validity. GitHub Actions schema checks, such as `actionlint`, were not run because the tool is absent.
- In this worktree, which lives under `.claude/`, `make check` printed `Relative Markdown links checked: 0`. `scripts/validate.py` skips any path with a `.claude` component, so the link check did nothing here. The 151 links in the earlier evidence were checked in the main checkout. This is an artifact of the worktree location, not a regression, and it is a pre-existing script quirk. `scripts/` is outside this slice's ownership.
- No ledger or acceptance status changed. M0-BOOTSTRAP remains in review and is not accepted.

## Round 2 corrections 2026-11-29 (independent review requested changes)

Corrections to claims above. Earlier results are kept as written.

- **Remote.** "No remote is configured" is stale. `origin` is now `git@github.com:dipjyotimetia/replow.git`. Namespace and name clearance decisions are still open.
- **The CI half of the original evidence was never valid.** At `05ac634`, `.github/workflows/ci.yml` did not parse as YAML, because an unquoted `run:` value contained `:all: `. Every hosted run of that workflow failed in 0s with 0 jobs. The CI workflow evidence in this file for the original revision, such as the hosted runner, the Linux wheel installation and the "workflow uses..." decision text, describes a file that never ran. The Linux wheel download above proves only wheel availability. The syntax fix is in the follow-up section above and has been tested only by a local parse. A hosted run of the fixed workflow is still PENDING a human push.
- **Link check was vacuous in nested checkouts.** The "151 relative links" figure and the later "0 links" printout came from `scripts/validate.py` testing the absolute path parts for `.claude`. Any checkout under `.claude/worktrees/` skipped every file and still printed success. Fixed in this round: the check now tests paths relative to the repository root, skips `.git`, `.venv` and only the `.claude/worktrees` subtree, and fails if zero links were checked.
  - Red: before the fix, `python3 scripts/validate.py` in this worktree printed `Relative Markdown links checked: 0` and exited 0.
  - Green: after the fix it prints `Relative Markdown links checked: 157; 5 skill manifests checked`, with no broken links. The independent reviewer's reimplementation also found 157. The count now includes committed `.claude/**/*.md` files.
  - Nested path: a copy of this tree placed under `<tmp>/.claude/worktrees/x/` also reported 157 links and exit 0.
  - Zero-count guard: a temporary copy with every Markdown `](` link opener neutralised exited 1 with `ValueError: no relative Markdown links were checked; link check did not run`. That harness was a throwaway script. Nothing was added to the repository.
- **Environment for the local checks in this follow-up and round 2.** `make check` ran with system Python 3.12.6 (`PYTHON` default `python3`) and jsonschema 4.23.0. It did NOT use the hash-locked virtual environment. The hash-locked `requirements-dev.txt` install is evidenced only by the earlier virtual-environment run, which has since been deleted, and by the pending hosted CI. `make check` after the fix: specification validation (22 specs, 157 links, 5 skill manifests), vet, unit tests, race tests and the build all passed. The final `make check` on the committed tree printed 158 links, one more than the 157 above because the appended review note adds one link to the bootstrap evidence.
- **Still pending.** Hosted runner execution, Linux race test, resolved runner image and Python versions, independent acceptance and human approval. Status remains `review`.
