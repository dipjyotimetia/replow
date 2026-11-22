# M0-BOOTSTRAP execution plan

The user authorized this task in the current session. Start from the starter archive on the local `m0-bootstrap` branch, which has no base commit. The task has no prerequisites and covers SPEC-01 and SPEC-22. It has no assigned product acceptance IDs.

Use `make check`, the scaffold CLI and the ledger commands as the observable seams. The baseline document check passed, and the baseline toolchain check stopped on `Expected toolchain go1.27, got go1.27.4`. Align the exact pin, verify the immutable upstream action references, and lock all Python validator dependencies. Re-run the checks in a fresh virtual environment and probe the review gate. Validate the complete pack through the existing spec, schema, fixture and traceability checks.

Use only the committed synthetic fixtures, public dependency distribution endpoints and unprivileged local checks. Record actual results and the candidate revision in the evidence ledger. Leave toolchain and repository decisions pending human review. Hosted runner qualification requires a configured repository. Product commands, contract changes, isolation experiments and external writes are outside this task.
