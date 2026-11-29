# Adapter feasibility spikes (disposable)

Task `M0-ADAPTER-SPIKES`. Exploration only: not product code, not acceptance evidence, no capability claim. Findings and limits are in `docs/evidence/M0-ADAPTER-SPIKES.md`.

Separate Go module (stdlib only), so the root module and `make check` package lists are unaffected.

```
cd spikes/adapters
go vet ./... && go test -race -count=1 ./...
```

| Dir | Spec | What it is |
|---|---|---|
| `grpc/` | 08 | Hand-framed gRPC over stdlib h2c: recording reverse proxy, HTTP/2 frame tee, bidi passthrough |
| `pubsubpush/` | 10, 17 | Push receiver: stdlib RS256 OIDC check with local keys, envelope validation, durable receipt before 2xx, dedup |
| `cloudrun/` | 17 | Ingress proxy on `$PORT` with the app on another loopback port, sanitized entries, gap accounting |
| `temporal/probe.sh` | 13 | Local Temporal dev server via the CLI, run with an empty environment and throwaway HOME (no credentials) |
| `ebpf/probe.sh` | 11 | Read-only host/toolchain facts. Never loads BPF, never uses privilege |

Not used, on purpose: Docker, sudo, cloud, credentials, network beyond loopback, third-party modules.
