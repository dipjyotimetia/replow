#!/bin/sh
# DISPOSABLE probe for SPEC-13 feasibility. Unprivileged, loopback only, in-memory
# dev server, synthetic workflow type, no worker, no SDK, no credentials.
# It records what the Temporal CLI/dev server expose; it is NOT SDK replay and
# NOT fresh-execution proof. Output is printed for the evidence file.
set -eu

command -v temporal >/dev/null 2>&1 || { echo "BLOCKED: temporal CLI not installed"; exit 3; }
TEMPORAL_BIN=$(command -v temporal)
# Run every CLI call in an empty environment with a throwaway HOME so that no
# ambient CLI profile (for example a cloud OAuth login) or TEMPORAL_* variable can
# be picked up. Observed without this: the CLI attempted an OAuth refresh from an
# ambient profile on a purely local server. This probe must use no credentials.
ISO_HOME=$(mktemp -d)
T() { env -i PATH=/usr/bin:/bin HOME="$ISO_HOME" "$TEMPORAL_BIN" "$@"; }
echo "cli: $(T --version)"

pick_port() { python3 -I -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()'; }
PORT=$(pick_port); HPORT=$(pick_port)
TMP=$(mktemp -d)
LOG="$TMP/server.log"
trap 'kill "$PID" 2>/dev/null || true; wait "$PID" 2>/dev/null || true; rm -rf "$TMP" "$ISO_HOME"' EXIT

# Not via the T() function: a backgrounded function forks a subshell, so $! would
# not be the server pid and the trap could not stop it (observed once: leftover server).
env -i PATH=/usr/bin:/bin HOME="$ISO_HOME" "$TEMPORAL_BIN" server start-dev --headless --ip 127.0.0.1 \
  --port "$PORT" --http-port "$HPORT" --log-level error >"$LOG" 2>&1 &
PID=$!
ADDR="127.0.0.1:$PORT"

i=0
until T operator cluster health --address "$ADDR" >/dev/null 2>&1; do
  i=$((i+1)); [ "$i" -gt 60 ] && { echo "server did not become healthy"; sed 's/^/  log: /' "$LOG" | head -20; exit 3; }
  sleep 0.5
done
echo "server healthy on loopback ($ADDR), in-memory store"
echo "listening sockets owned by server pid (expect loopback only):"
lsof -nP -a -p "$PID" -iTCP -sTCP:LISTEN 2>/dev/null | awk 'NR>1{print "  "$9}' | sort -u

NS="spike-ns-$$"
T operator namespace create --address "$ADDR" --namespace "$NS" --retention 1d >/dev/null
echo "namespace created: $NS"
T operator namespace list --address "$ADDR" 2>/dev/null | grep -E '^\s*NamespaceInfo.Name' | sed 's/^/  /'

TQ="spike-tq-$$"
WID="spike-wf-$$"
# Synthetic payload carrying a canary, to observe how history exports represent payloads.
T workflow start --address "$ADDR" --namespace "$NS" --type SpikeWorkflow \
  --task-queue "$TQ" --workflow-id "$WID" --input '{"canary":"CANARY-TEMPORAL-5c1e"}' >/dev/null
echo "started workflow id=$WID on unique task queue $TQ (no worker polling)"

echo "--- history export (JSON), keys of first event and payload encoding ---"
T workflow show --address "$ADDR" --namespace "$NS" --workflow-id "$WID" --output json >"$TMP/h.json"
python3 -I - "$TMP/h.json" <<'PY'
import json, sys, base64
d = json.load(open(sys.argv[1]))
evs = d["events"]
print("event count:", len(evs))
for e in evs:
    print("  eventId=%s type=%s" % (e["eventId"], e["eventType"]))
print("first event keys:", sorted(evs[0].keys()))
inp = evs[0]["workflowExecutionStartedEventAttributes"]["input"]["payloads"][0]
print("payload metadata:", {k: base64.b64decode(v).decode() for k, v in inp["metadata"].items()})
print("payload data is base64 of cleartext:", base64.b64decode(inp["data"]).decode())
print("=> exported history carries raw payload bytes (cleartext JSON here); must be sanitized before any store")
PY

echo "--- task queue isolation: pending workflow task on our queue only ---"
T task-queue describe --address "$ADDR" --namespace "$NS" --task-queue "$TQ" 2>&1 | sed 's/^/  /' | head -8
echo "--- cleanup: terminate owned workflow ---"
T workflow terminate --address "$ADDR" --namespace "$NS" --workflow-id "$WID" --reason spike-cleanup >/dev/null && echo "terminated $WID"
echo "UNTESTED here: SDK WorkflowReplayer, data converter/codec, nondeterminism detection, activity trap, sandboxing (needs go.temporal.io/sdk, not available offline)."
