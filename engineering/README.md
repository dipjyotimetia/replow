# Task queue and evidence ledger

`tasks.json` defines dependencies, task scopes, spec IDs and assigned M1 acceptance IDs. `progress.json` tracks status: pending, in_progress, blocked, review, accepted. A task may enter review after actual evidence; a human must set accepted with approval reference. Do not mark a task accepted with absent or synthetic product evidence. For M1 each assigned AC entry must identify a real passing acceptance test, command, candidate revision and sanitized evidence file. An expected FAIL result inside an acceptance test can be evidence of a passing test.

`make status` reports pending tasks with accepted prerequisites. `make gate TASK=M1-A` verifies ledger structure, evidence links and recorded acceptance; it cannot prove tests really ran or approvals are authentic. Independent reviewers and humans must inspect evidence and rerun applicable tests. If changes invalidate evidence, revert affected task status to review/blocked and invalidate downstream acceptances until requalified. No automated task runner, self-approval or remote issue mutation is included.

## Recording a candidate

1. Use the [plan template](../docs/plans/TEMPLATE.md) to record the approved scope and checks. Run checks against a named source revision.
2. Copy the [evidence template](../docs/evidence/TEMPLATE.md) to a task-specific file. Record the tested commit, toolchain, environment, exact commands, actual results, and skipped or blocked checks. Keep logs sanitized and record any changes made after validation.
3. Link the evidence file and tested commit in the task entry, set status to `review`, and leave `approval_ref` empty. For a bootstrap task without assigned acceptance IDs, leave `acceptance` empty. Confirm that `make status` displays the handoff and `make gate TASK=<task>` rejects the review entry.
4. An independent reviewer checks or reruns the evidence. A human records approval after resolving outstanding acceptance conditions.
