# Parallel work without overlapping writes

Start serially through M1. After the foundation is accepted, use separate worktrees for independent M2 adapters. The queue conservatively gates broker schema support on M2-SCHEMA; request a separately approved plain-JSON-only slice if you want to parallelize before schema resolution. Do not edit the same shared interfaces in parallel.

```sh
# from a clean, reviewed main branch
git worktree add -b feat/m2-grpc ../replow-grpc main
git worktree add -b feat/m2-sdk ../replow-sdk main
```

Open independent Codex sessions rooted at each worktree. Assign one task and explicit files/interfaces after reviewing the plan. Each author uses its own plan/evidence file. Keep the central ledger on the integration branch: concurrent changes to `engineering/progress.json` must be reconciled by the human/integration owner; agents can submit proposed status patches without overwriting others. Rebase and rerun impacted tests; new shared contracts require an approved ADR and serial merge. Run independent review on the actual candidate. Clean worktrees only after reviewing merge/backup status. No automated push/merge.

For cloud coding sessions, use unprivileged synthetic fixtures and reproducible dependencies; platform-specific tests may need separately approved Linux infrastructure. Verify exact Codex feature availability in your client.

## Claude Code

In Claude Code the main session is the controller (Opus) and runs [the controller skill](../../.claude/skills/replow-controller/SKILL.md). It dispatches one `replow-implementer` subagent (Sonnet) per approved task, each in its own worktree under `.claude/worktrees/` (git-ignored), and an independent read-only `replow-reviewer` per candidate. The same rules apply: one task per worktree, no parallel edits to shared interfaces, implementers return proposed ledger patches instead of editing `engineering/progress.json`, and the controller applies them on the integration checkout only after a human merges. No agent merges, pushes or accepts.
