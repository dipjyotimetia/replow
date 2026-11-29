#!/bin/sh
# DISPOSABLE host/toolchain probe for SPEC-11. It only READS host facts and
# compiles Go for Linux targets. It never loads BPF, never uses sudo/capabilities,
# never touches /sys/fs/bpf. It is NOT eBPF evidence: every capture, TLS and
# probe-lifecycle question stays UNTESTED until a Linux x86_64 BTF kernel is
# available and a human authorizes privileged loading in a VM.
set -u
echo "uname: $(uname -srm)"
echo "euid: $(id -u) (probe requires non-root; nothing below needs privilege)"

printf 'BTF at /sys/kernel/btf/vmlinux: '
[ -r /sys/kernel/btf/vmlinux ] && echo present || echo "absent (not Linux or no BTF)"

for t in clang llc bpftool pahole; do
  printf '%s: ' "$t"; command -v "$t" || echo none
done

printf 'clang BPF backend: '
if command -v clang >/dev/null 2>&1; then
  if clang --print-targets 2>/dev/null | grep -qiw bpf; then echo available; else echo "NOT available (clang --print-targets lists no bpf)"; fi
  clang --version 2>/dev/null | head -1
else
  echo "no clang"
fi

# Can a bpf-target compile even be attempted here? Syntax only, no object kept.
if command -v clang >/dev/null 2>&1; then
  TMPD=$(mktemp -d)
  printf 'int f(int x){return x+1;}\n' >"$TMPD/t.c"
  printf 'clang -target bpf -O2 -c (trivial C): '
  if clang -target bpf -O2 -c "$TMPD/t.c" -o "$TMPD/t.o" 2>"$TMPD/err"; then echo ok; else echo "FAILED: $(head -1 "$TMPD/err")"; fi
  rm -rf "$TMPD"
fi

# The userspace sensor would be a Linux Go binary: can we at least cross-compile Go (stdlib) for it?
cd "$(dirname "$0")/.." || exit 3
for a in amd64 arm64; do
  printf 'GOOS=linux GOARCH=%s go build ./... (spike packages, stdlib only): ' "$a"
  if GOOS=linux GOARCH=$a go build ./... 2>/dev/null; then echo ok; else echo FAILED; fi
done
echo "UNTESTED: kernel BTF/CO-RE load, tracepoints/fentry/kprobes, cgroup scoping, PID reuse, ring buffer loss, OpenSSL/Go TLS uprobes, detach/expiry."
