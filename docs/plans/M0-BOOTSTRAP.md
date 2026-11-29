# M0-BOOTSTRAP execution plan

The user authorized this task in the current session. Start from the starter archive on the local `m0-bootstrap` branch, which has no base commit. The task has no prerequisites and covers SPEC-01 and SPEC-22. It has no assigned product acceptance IDs.

Use `make check`, the scaffold CLI and the ledger commands as the observable seams. The baseline document check passed, and the baseline toolchain check stopped on `Expected toolchain go1.27, got go1.27.4`. Align the exact pin, verify the immutable upstream action references, and lock all Python validator dependencies. Re-run the checks in a fresh virtual environment and probe the review gate. Validate the complete pack through the existing spec, schema, fixture and traceability checks.

Use only the committed synthetic fixtures, public dependency distribution endpoints and unprivileged local checks. Record actual results and the candidate revision in the evidence ledger. Leave toolchain and repository decisions pending human review. Hosted runner qualification requires a configured repository. Product commands, contract changes, isolation experiments and external writes are outside this task.

## Follow-up slice 2026-11-29: hosted CI workflow YAML fix

Human-approved in chat. GitHub rejected `.github/workflows/ci.yml` at line 29 ("error in your yaml syntax"), so every hosted run failed with zero jobs. Cause: the unquoted `run:` scalar contains `:all: `, which YAML reads as a mapping indicator. Seam: a real YAML parser (PyYAML) over the workflow file, plus an assertion on the parsed `jobs.check.steps[*].run` strings. Red: parse fails at line 29. Green: double-quote that one scalar with the command text unchanged. Action pins, permissions, runner label, triggers and other steps stay untouched. Regression: `make check`. Stop if the fix needs changes outside the owned files, repository settings or action pins.

## Round 2 slice 2026-11-29: review-requested changes

Owner-approved wider scope after an independent review. Slice 1: make the Markdown link check in `scripts/validate.py` test paths relative to the repository root, skip `.git`, `.venv` and only `.claude/worktrees`, and fail when zero links are checked. Red: 0 links printed in this worktree. Green: 157 links, plus a throwaway-harness proof that the guard fires. Slice 2: dated corrections for the stale "no remote" claim and the invalid CI evidence, and a dated note in the review file. Regression: `make check`. Out of scope: a `ci.yml` parse check in `make check`, settings and licence changes.
