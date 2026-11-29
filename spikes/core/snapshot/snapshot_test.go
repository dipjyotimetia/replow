// THROWAWAY M0 spike test. Not production code.
package snapshot_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/dipjyotimetia/replow/spikes/core/snapshot"
)

func exampleDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "docs", "requirements", "contracts", "examples", "snapshot")
}

func sampleInput() snapshot.Input {
	req := []byte(`{"quantity":2,"sku":"book"}`)
	return snapshot.Input{
		RecordingID:  "rec-spike-1",
		PolicyDigest: "sha256:" + strings.Repeat("a", 64),
		Status:       "complete",
		Coverage: []map[string]any{{"source": "checkout", "status": "complete", "eligible": 1, "observed": 1,
			"dropped": 0, "truncated": 0, "startedAt": "2026-11-29T00:00:00Z"}},
		Events: []map[string]any{{"version": "replow/v0.1", "eventId": "event-1", "pairId": "pair-1",
			"note":    "<html-safe & unescaped>",
			"payload": map[string]any{"digest": snapshot.Digest(req), "bytes": len(req), "mediaType": "application/json"}}},
		Blobs: [][]byte{req},
	}
}

func TestVerifyContractExampleSnapshot(t *testing.T) {
	d, err := snapshot.Verify(exampleDir())
	if err != nil {
		t.Fatalf("contract example should verify: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(exampleDir(), "manifest.json"))
	if d != snapshot.Digest(raw) {
		t.Fatalf("manifest digest must be over exact bytes")
	}
}

func TestWriteThenVerifyRoundTrip(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "snap")
	d1, err := snapshot.Write(out, sampleInput())
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	d2, err := snapshot.Verify(out)
	if err != nil || d1 != d2 {
		t.Fatalf("Verify: %v (%s vs %s)", err, d1, d2)
	}
	m, _ := os.ReadFile(filepath.Join(out, "manifest.json"))
	if !strings.HasSuffix(string(m), "}\n") || strings.Count(string(m), "\n") != 1 || strings.Contains(string(m), ": ") {
		t.Fatalf("manifest not compact with single LF: %q", m)
	}
	// Deterministic: same input in another directory yields identical digest.
	d3, err := snapshot.Write(filepath.Join(parent, "snap2"), sampleInput())
	if err != nil || d3 != d1 {
		t.Fatalf("non-deterministic manifest: %s vs %s (%v)", d3, d1, err)
	}
	seg, _ := filepath.Glob(filepath.Join(out, "segments", "*.ndjson"))
	b, _ := os.ReadFile(seg[0])
	if !strings.Contains(string(b), "<html-safe & unescaped>") {
		t.Fatalf("canonical JSON must not HTML-escape: %s", b)
	}
	if _, err := snapshot.Write(out, sampleInput()); err == nil {
		t.Fatalf("Write must refuse to overwrite an existing snapshot")
	}
	if left, _ := filepath.Glob(filepath.Join(parent, ".replow-stage-*")); len(left) != 0 {
		t.Fatalf("stage left behind after success: %v", left)
	}
}

func TestWriteRejectsInconsistentInput(t *testing.T) {
	in := sampleInput()
	in.Events[0]["payload"].(map[string]any)["digest"] = "sha256:" + strings.Repeat("b", 64)
	if _, err := snapshot.Write(filepath.Join(t.TempDir(), "s"), in); err == nil {
		t.Fatalf("event referencing missing blob must be rejected")
	}
	in = sampleInput()
	in.Events = append(in.Events, in.Events[0])
	if _, err := snapshot.Write(filepath.Join(t.TempDir(), "s"), in); err == nil {
		t.Fatalf("duplicate event ID must be rejected")
	}
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o700)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	cases := map[string]func(t *testing.T, dir string){
		"one byte in segment": func(t *testing.T, dir string) {
			seg, _ := filepath.Glob(filepath.Join(dir, "segments", "*.ndjson"))
			b, _ := os.ReadFile(seg[0])
			b[10] ^= 0x01
			_ = os.WriteFile(seg[0], b, 0o600)
		},
		"one byte in blob": func(t *testing.T, dir string) {
			bl, _ := filepath.Glob(filepath.Join(dir, "blobs", "*"))
			b, _ := os.ReadFile(bl[0])
			b[0] ^= 0x01
			_ = os.WriteFile(bl[0], b, 0o600)
		},
		"missing blob": func(t *testing.T, dir string) {
			bl, _ := filepath.Glob(filepath.Join(dir, "blobs", "*"))
			_ = os.Remove(bl[0])
		},
		"symlinked segment": func(t *testing.T, dir string) {
			seg, _ := filepath.Glob(filepath.Join(dir, "segments", "*.ndjson"))
			moved := filepath.Join(t.TempDir(), "elsewhere")
			_ = os.Rename(seg[0], moved)
			_ = os.Symlink(moved, seg[0])
		},
		"stray file": func(t *testing.T, dir string) {
			_ = os.WriteFile(filepath.Join(dir, "blobs", "extra"), []byte("x"), 0o600)
		},
		"unknown manifest field": func(t *testing.T, dir string) {
			p := filepath.Join(dir, "manifest.json")
			b, _ := os.ReadFile(p)
			_ = os.WriteFile(p, []byte(strings.Replace(string(b), `{`, `{"raw":true,`, 1)), 0o600)
		},
		"missing manifest": func(t *testing.T, dir string) { _ = os.Remove(filepath.Join(dir, "manifest.json")) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "snap")
			if _, err := snapshot.Write(dir, sampleInput()); err != nil {
				t.Fatal(err)
			}
			mutate(t, dir)
			_, err := snapshot.Verify(dir)
			if !errors.Is(err, snapshot.ErrCorrupt) {
				t.Fatalf("want SNAPSHOT_CORRUPT, got %v", err)
			}
		})
	}
	t.Run("contract example copy with mutated segment", func(t *testing.T) {
		dir := t.TempDir()
		copyTree(t, exampleDir(), dir)
		seg, _ := filepath.Glob(filepath.Join(dir, "segments", "*.ndjson"))
		b, _ := os.ReadFile(seg[0])
		b[len(b)-3] ^= 0x01
		_ = os.WriteFile(seg[0], b, 0o600)
		if _, err := snapshot.Verify(dir); !errors.Is(err, snapshot.ErrCorrupt) {
			t.Fatalf("want SNAPSHOT_CORRUPT, got %v", err)
		}
	})
	t.Run("symlinked snapshot root", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "snap")
		if _, err := snapshot.Write(dir, sampleInput()); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "link")
		_ = os.Symlink(dir, link)
		if _, err := snapshot.Verify(link); !errors.Is(err, snapshot.ErrCorrupt) {
			t.Fatalf("want SNAPSHOT_CORRUPT for symlink root, got %v", err)
		}
	})
}

// TestMain doubles as the child process for TestCrashDuringStagedWrite:
// when re-executed with the environment set it writes a snapshot and exits
// abruptly at the named staging point (no deferred cleanup runs).
func TestMain(m *testing.M) {
	if point, out := os.Getenv("REPLOW_SPIKE_CRASH_AT"), os.Getenv("REPLOW_SPIKE_CRASH_OUT"); point != "" {
		snapshot.SetCrashHook(func(p string) {
			if p == point {
				os.Exit(7)
			}
		})
		_, _ = snapshot.Write(out, sampleInput())
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCrashDuringStagedWrite(t *testing.T) {
	for _, point := range []string{"after-blobs", "after-segments", "after-manifest", "before-publish"} {
		t.Run(point, func(t *testing.T) {
			parent := t.TempDir()
			out := filepath.Join(parent, "snap")
			cmd := exec.Command(os.Args[0], "-test.run=^$")
			cmd.Env = append(os.Environ(), "REPLOW_SPIKE_CRASH_AT="+point, "REPLOW_SPIKE_CRASH_OUT="+out)
			err := cmd.Run()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != 7 {
				t.Fatalf("child did not crash at %s: %v", point, err)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatalf("snapshot visible after crash at %s", point)
			}
			if _, err := snapshot.Verify(out); err == nil {
				t.Fatalf("crashed snapshot must not verify")
			}
			stages, _ := filepath.Glob(filepath.Join(parent, ".replow-stage-*"))
			if len(stages) != 1 {
				t.Fatalf("expected one orphaned stage, got %v", stages)
			}
			if _, err := snapshot.Verify(stages[0]); err == nil && point != "before-publish" && point != "after-manifest" {
				t.Fatalf("stage before manifest must not verify")
			}
			n, err := snapshot.Reconcile(parent)
			if err != nil || n != 1 {
				t.Fatalf("Reconcile: n=%d err=%v", n, err)
			}
			if left, _ := filepath.Glob(filepath.Join(parent, ".replow-stage-*")); len(left) != 0 {
				t.Fatalf("stage not reconciled: %v", left)
			}
			if _, err := snapshot.Write(out, sampleInput()); err != nil {
				t.Fatalf("write after reconcile: %v", err)
			}
			if _, err := snapshot.Verify(out); err != nil {
				t.Fatalf("verify after reconcile: %v", err)
			}
		})
	}
}

func TestReconcileIgnoresForeignEntries(t *testing.T) {
	parent := t.TempDir()
	_ = os.WriteFile(filepath.Join(parent, ".replow-stage-file"), []byte("x"), 0o600)
	_ = os.Mkdir(filepath.Join(parent, "other"), 0o700)
	target := t.TempDir()
	_ = os.Symlink(target, filepath.Join(parent, ".replow-stage-link"))
	n, err := snapshot.Reconcile(parent)
	if err != nil || n != 0 {
		t.Fatalf("Reconcile must ignore non-directory and symlink entries: n=%d err=%v", n, err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("symlink target must not be removed")
	}
}
