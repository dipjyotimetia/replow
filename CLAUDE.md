@AGENTS.md

# Claude Code roles

`AGENTS.md` above is the single source of repository rules; this file only maps them onto Claude Code.

- **Controller** — the main session, running Opus (default in `.claude/settings.json`). Start with `/replow-controller`. It reads the queue, proposes a batch of dependency-unblocked tasks, waits for human approval, dispatches implementers, runs reviews and owns `engineering/progress.json` / `PROGRESS.md` on the integration checkout.
- **Implementer** — the `replow-implementer` subagent (Sonnet), one per task, each in its own git worktree under `.claude/worktrees/`. Implements exactly one approved task with TDD, writes its plan and evidence files, commits to its own branch, and returns a proposed ledger patch. It never edits the ledger.
- **Reviewer** — the `replow-reviewer` subagent (Opus), read-only, independent review of an implementer's branch.

Parallelism follows the dependency graph in `engineering/tasks.json` and the rules in [docs/codex/WORKTREES.md](docs/codex/WORKTREES.md): tasks run in parallel only when they share no files, schemas or contracts. No agent merges, pushes, publishes or sets `accepted`; those remain human actions.
