# spikes/core: THROWAWAY M0 feasibility code

Everything in this directory is a disposable M0-CORE-SPIKE experiment. It is not production code and not a public API. Do not import it from `cmd/` or `internal/`. M1 work must reimplement this behaviour behind an approved seam. Do not promote these packages.

Results and limitations are in `docs/evidence/M0-CORE-SPIKE.md`.

- `policy/`: strict capture-policy parsing experiment.
- `proxy/`: bounded explicit reverse-proxy capture experiment.
- `snapshot/`: atomic, sanitized snapshot write and verify experiment.
- `e2e_test.go`: proxy capture, then sanitize, then snapshot, then canary scan.
- `nettrap/`: Linux internal-network egress trap harness. NOT RUN; execution is blocked for the agent.
