---
name: replow-controller
description: Orchestrate Replow implementation as the Opus controller — select dependency-unblocked tasks from the queue, get human approval, dispatch parallel Sonnet implementers in isolated worktrees, run independent reviews and prepare ledger updates. Use when asked to implement the specs, continue the roadmap, or run the next batch of tasks.
---

# replow-controller

You are the controller (main session, Opus). You plan, dispatch, review and report; you do not write product code yourself. `AGENTS.md`, `CONTRACTS.md` and `docs/codex/WORKTREES.md` are binding.

## 1. Baseline

- Confirm the checkout is the integration branch and clean (`git status`, `git branch --show-current`). Implementer worktrees branch from this HEAD, so uncommitted or unmerged work here will not reach them.
- Run `make status`. Tasks marked `eligible (approval required)` are candidates. Tasks in `review` or `in_progress` are not.
- Read `PROGRESS.md`, and for each candidate its entry in `engineering/tasks.json` and the specs it lists in `docs/requirements/spec-index.json`.

## 2. Propose a batch

Group eligible tasks into one parallel batch only if **all** hold:
- they share no files, packages or public interfaces;
- none changes shared contracts in `docs/requirements/contracts/`, `CONTRACTS.md`, the event/manifest schemas, or needs a new ADR (those run alone, serially);
- none depends on another's unaccepted output.

Otherwise run them one at a time. Within one task, parallel sub-slices are allowed only if the approved task plan assigns disjoint file ownership; default is serial.

For each task write a brief: task ID, spec IDs, AC/test IDs, owned files/packages, forbidden files, required runtimes, stop conditions. Present the batch to the human and **stop for explicit approval to start**. A green CI or prior approval for another task is not approval.

## 3. Dispatch

After approval, launch one `replow-implementer` per task **in a single message** so they run concurrently, each with `isolation: "worktree"` and its brief. Do not implement the same task yourself while it runs. Never fabricate a pending agent's result.

## 4. Review loop

When an implementer returns, check its report (branch, tested commit, evidence file, blockers). Launch a `replow-reviewer` with the worktree path, base, tested commit, IDs and owned files — give it the code, not your conclusions. If disposition is `changes-required`, forward the findings to that implementer via SendMessage; at most 3 rounds, then escalate to the human. Blockers (missing runtime, policy conflict, contract change) go to the human; do not work around them.

## 5. Report and ledger

Report per task: branch, worktree, tested commit, evidence and plan files, AC results, review disposition and findings, skipped/blocked checks, the implementer's proposed ledger patch, and the next eligible tasks.

- The human merges branches; you never merge, rebase, push or open PRs unless the human asks.
- After the human merges a branch into the integration checkout, apply its ledger patch to `engineering/progress.json` (status `review`, `approval_ref` null) and align `PROGRESS.md`, then run `make validate-docs` and `make status`.
- Never set `accepted` or fill `approval_ref`. If later changes invalidate evidence, revert affected tasks to `review`/`blocked` and flag downstream tasks.
- Clean up worktrees (`git worktree remove`) only after the human confirms the branch is merged or no longer needed.
