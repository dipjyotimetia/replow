# Start here — Codex workflow

This is a greenfield starter; no GitHub repository is created, no product implementation is claimed. All original v3 requirement files are copied unchanged, including illustrative evidence that is **not** production test evidence.

## 1. Set up a repository

Extract the archive; the top-level `replow-codex-starter` directory is the repository root. Review the included files (particularly agent instructions and CI). Create an empty private GitHub repository when ready, then initialize locally:

```sh
cd replow
git init -b main
git add .
git commit -m "chore: bootstrap Replow engineering kit"
```

Optional, after creating an empty private repository in your own account/org:

```sh
git remote add origin git@github.com:dipjyotimetia/replow.git
git push -u origin main
```

Do not type the angle-bracket placeholder literally. Before new packages import this module, choose the actual Go module identity and update `go.mod` in M0. Keep the name provisional until clearance. Protect `main`, require CI and review; do not let agents push directly to main or publish releases. Nothing here requires GitHub to work locally.

## 2. Tools and account

Install [Codex CLI or desktop](https://chatgpt.com/codex) and sign in with ChatGPT to use your eligible plan. See [Codex documentation](https://developers.openai.com/codex/) and [Goals guide](https://developers.openai.com/cookbook/examples/codex/using_goals_in_codex). The exact model menu and usage limits depend on your plan and client; do not hard-code model names. Use a higher reasoning effort for architecture, concurrency and security; ordinary effort for bounded implementation.

Install [Go](https://go.dev/dl/) at the candidate version in `.go-version` (1.27.4, listed in the [official release history](https://go.dev/doc/devel/release)). Verify downloaded checksums using go.dev. This is a proposed M0 choice, not an approved ADR; do not silently downgrade. Also install Python 3.12+, Git, Make and a C toolchain for Go race tests. Python tooling is development-only. Docker/compatible runtime is required later on an approved Linux test host for strict isolation, not for the bootstrap CLI.

```sh
python3 -m venv .venv
. .venv/bin/activate
python -m pip install --require-hashes --only-binary=:all: -r requirements-dev.txt
make validate-docs
make check
```

The development lock pins the direct and transitive validator dependencies and lists their wheel hashes. CI pins the upstream actions by full commit SHA. See the [engineering evidence workflow](engineering/README.md) for validation and review.

## 3. Start the first session

Open the repository in Codex desktop, or run `codex` from the root. Review detected `AGENTS.md` and project skills under `.agents/skills/` (if a client does not discover them, direct Codex to the SKILL.md manually). Use workspace-write with approval for actions outside the workspace; keep outbound network restricted. Prefer the client's trusted defaults over changing global sandbox settings. Never use full-access/bypass options simply to make a test pass. No API key or cloud credential is needed for initial work.

Paste the **M0 feasibility and approval** prompt from [PROMPTS.md](docs/codex/PROMPTS.md). Review its evidence and approve the M0 gate explicitly. Then open a new thread for M1-A; use `/goal` if supported, or paste the same bounded objective as a normal prompt. Goals stop on completion, budget or blockers; review evidence before accepting. Do not ask the agent to implement the whole product in one goal.

## 4. Daily development loop

- Check `make status` for the first dependency-unblocked task. Review proposed plan and testing seam before implementation, especially new public contracts or security boundaries.
- Start a task branch/worktree. Read only applicable specs and normative contracts. Use `$replow-implement` (or reference its file). Deliver one small end-to-end slice using failing public-seam tests first.
- Run local checks, record actual evidence with exact command, commit SHA, environment, outcomes and limitations, then move task to `review`. Never let the implementation agent mark its own work accepted.
- Open a separate review session with `$replow-review`; resolve findings. Run applicable acceptance tests in the target environment. Human approves task and records acceptance in the ledger. Only then merge and unblock downstream work.
- Review CI, application results and usage before starting another goal. If Pro limits become a bottleneck, reduce context and parallel work; no fixed hours or token budget is guaranteed.

## 5. Mac + Linux arrangement

Mac: coding, local proxy diagnostics, docs and PR reviews. Ubuntu or a dedicated Linux VM: container isolation, race/integration tests and eventually eBPF. Use a dedicated isolated test checkout, not your host's normal network or live services. Do not put personal cloud credentials, production data or host sockets in fixtures. Docker daemon access can imply host-level privileges; approve infrastructure lifecycle yourself. Never run untrusted PR code on a homelab self-hosted runner. Keep hosted PR checks unprivileged. Use private test fixtures and separately qualified Linux/cloud gates for later releases.

## 6. Optional Matt Pocock skills

The v3 specs already follow the reviewed `to-spec` template. The included Replow skills are original project-specific instructions, not copied third-party skills. If desired, inspect and install selected upstream [engineering skills](https://github.com/mattpocock/skills/tree/main/skills/engineering) using their current instructions. Run `/setup-matt-pocock-skills` only after establishing an issue tracker and its labels. Keep tracker state synchronized with the local ledger; only publish approved issues and apply `ready-for-agent` after scope and testing seams are approved.

## What is not complete

The starter does not implement AC01–AC23, product protocol adapters, Docker isolation proof, privileged capture, cloud authentication, releases or any production integration. CI configuration is supplied, not claimed executed on GitHub. See [VALIDATION.md](VALIDATION.md) for actual checks performed while packaging.
