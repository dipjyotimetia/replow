# Progress

**Initial status: starter kit only. All product work and M0 approvals pending.**

`engineering/tasks.json` defines task order; `engineering/progress.json` is the authoritative status ledger. `make status` displays eligible work. Accepted prerequisites—not an agent's summary—unlock dependencies. Milestone gates require actual tests where applicable.

Current next task: **M0-BOOTSTRAP** (verify real repository, toolchain and CI; resolve identity). The packaged CLI smoke tests are scaffold tests, not product acceptance. No acceptance vector is marked passed. Do not mark M0 complete until evidence for toolchain, isolation, proxy/storage spike, adapter feasibility and approved testing seams is recorded.

After each task append a concise dated handoff (task, candidate commit, what changed, evidence path, test failures/skips, open risks and next unblocked task). Per-task progress and approvals live in the JSON ledger. Do not duplicate entries as completed checklists here.
