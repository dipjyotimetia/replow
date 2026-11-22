# Replow

**Status: pre-implementation.** Replow is a proposed open-source application behaviour capture, simulation and verification platform for APIs, event brokers, workflow engines and distributed applications. There is no working capture, mock or replay engine yet. The project name and Go module identity are provisional.

## Start here

1. Read [START-HERE.md](START-HERE.md) (setup, first Codex session and approvals).
2. Read [AGENTS.md](AGENTS.md), [PLANS.md](PLANS.md) and [PROGRESS.md](PROGRESS.md).
3. Use [the implementation queue](engineering/tasks.json) and [milestone prompts](docs/codex/PROMPTS.md). The [task ledger](engineering/progress.json) starts entirely pending.
4. Preserve [the full v3 specification pack](docs/requirements/README.md): [normative contracts](docs/requirements/CONTRACTS.md), [M1 requirements and AC01–AC23](docs/requirements/M1-IMPLEMENTATION.md), [PRD](docs/requirements/PRD-v2.md), [decisions](docs/requirements/DECISIONS.md).

## Engineering checks

Install the candidate pinned Go toolchain (1.27.4) and Python 3.12+, then:

```sh
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements-dev.txt
make validate-docs
make check
make build
./bin/replow --help
```

`make check` checks the bootstrap CLI and repository contracts, **not product capabilities**. The starter command explicitly rejects unsupported commands. `make gate TASK=M1-A` checks whether the recorded evidence ledger permits that task's acceptance; it is not a substitute for actually executing acceptance tests. No default Make target installs infrastructure, accesses cloud services or performs privileged operations.

## Roadmap

M0 feasibility and approval → M1 local HTTP capture/replay → M2 gRPC, Kafka, Pub/Sub and basic Cloud Run → M3 causal workflows and Temporal testing → M4 eBPF/TLS, Kubernetes and durable deployment → M5 advanced verification, MCP and optional Temporal campaigns → M6 ecosystem extensions. See the original specs for detailed scope and dependencies.

## License and governance

Proposed Apache-2.0 userspace license (included). Kernel probes require separate compatibility review. Review attribution, third-party dependencies, name clearance, and license before public distribution. See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).
