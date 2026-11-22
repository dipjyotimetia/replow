# Execution plan rules

Use a short written plan for each task; long-running Goals must be bounded to one slice. Save plans in `docs/plans/` using [the template](docs/plans/TEMPLATE.md). Plans are living documents, not new requirements. Update on meaningful discoveries, record scope changes as proposals, keep historical test evidence intact.

Required content: task ID and dependencies, approved spec IDs and ACs, current baseline, highest external test seam, small red/green/refactor slices, exact verification commands, privacy/isolation boundaries, stop conditions, unresolved decisions, evidence location and handoff. Identify what counts as completion before writing code. Propose a separate ADR for cross-cutting changes using `docs/adr/TEMPLATE.md`.

Do not plan future adapters in implementation detail until their milestone; M6 extensions require separate scoped specs. Stop when the task is complete, policy is unclear, a prerequisite is unaccepted, required environment is unavailable, or changes exceed agreed scope. Resume from repo evidence, not the previous chat transcript.
