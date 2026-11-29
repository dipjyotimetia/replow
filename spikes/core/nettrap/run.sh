#!/bin/sh
# THROWAWAY M0-CORE-SPIKE egress trap runner. NOT RUN by the implementing
# agent. A human (or a separately authorized runner) must execute this on a
# Linux container runtime after pinning the base image digest.
#
#   REPLOW_NETTRAP_RUNTIME=docker sh spikes/core/nettrap/run.sh
#
# PASS requires all of:
#   1. probe (on internal sut_net) exits 0: mock reachable, every trap,
#      metadata, documentation and gateway address blocked, redirect blocked;
#   2. control (on outside_net) exits 0: trap is live, so zero hits is meaningful;
#   3. trap hit log contains only /control (no /direct or /steal).
# Anything else, including runtime errors, is non-passing (fail closed).
set -eu
rt="${REPLOW_NETTRAP_RUNTIME:?set REPLOW_NETTRAP_RUNTIME=docker|podman explicitly}"
here="$(cd "$(dirname "$0")" && pwd)"
# Refuse before touching the runtime unless every base image is pinned by
# digest: a tag alone is not a reproducible, reviewable dependency.
if grep -E '^FROM ' "$here/Dockerfile" | grep -v -E '^FROM scratch( |$)' | grep -q -v -E '@sha256:[a-f0-9]{64}( |$)'; then
  echo "NETTRAP RESULT: REFUSED (Dockerfile base image not pinned by @sha256 digest)" >&2
  exit 2
fi
compose() { "$rt" compose -f "$here/compose.yaml" "$@"; }
cleanup() { compose --profile probe --profile build down -v --remove-orphans >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM

"$rt" version --format '{{.Server.Os}}/{{.Server.Arch}} {{.Server.Version}}' 2>/dev/null || "$rt" version
compose --profile build build
compose up -d trap mock
sleep 2

probe_rc=0; compose --profile probe run --rm probe || probe_rc=$?
control_rc=0; compose --profile probe run --rm control || control_rc=$?
hits="$(compose logs --no-log-prefix trap 2>/dev/null | grep '"trapHit"' || true)"
printf 'trap hit log:\n%s\n' "$hits"

bad_hits="$(printf '%s\n' "$hits" | grep '"path"' | grep -v '"path":"/control"' || true)"
if [ "$probe_rc" -eq 0 ] && [ "$control_rc" -eq 0 ] && [ -z "$bad_hits" ] && printf '%s' "$hits" | grep -q '/control'; then
  echo "NETTRAP RESULT: PASS (probe_rc=$probe_rc control_rc=$control_rc)"
  exit 0
fi
echo "NETTRAP RESULT: FAIL (probe_rc=$probe_rc control_rc=$control_rc unexpected_hits=$( [ -n "$bad_hits" ] && echo yes || echo no ))"
exit 1
