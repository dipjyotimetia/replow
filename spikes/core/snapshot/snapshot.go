// Package snapshot is a THROWAWAY M0-CORE-SPIKE experiment for atomic,
// content-addressed local snapshot publication and verification in the
// CONTRACTS.md section 2 layout (manifest.json, segments/<hex>.ndjson,
// blobs/<hex>). It is not production code and must not be imported
// outside spikes/. Inputs are assumed ALREADY SANITIZED.
package snapshot

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	version          = "replow/v0.1"
	stagePrefix      = ".replow-stage-"
	maxManifestBytes = 1 << 20
	maxObjectBytes   = 100 << 20 // CONTRACTS.md 100 MiB sanitized recording
)

var (
	// ErrCorrupt maps to reason code SNAPSHOT_CORRUPT.
	ErrCorrupt = errors.New("SNAPSHOT_CORRUPT")
	// ErrInput is an invalid writer input (caller bug or policy violation).
	ErrInput = errors.New("INVALID_INPUT")

	digestRe = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	idRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)

	crashHook = func(string) {} // test-only fault injection point
)

// Input is the sanitized content of one snapshot.
type Input struct {
	RecordingID  string
	PolicyDigest string
	Status       string // complete | partial | unknown
	Coverage     []map[string]any
	Events       []map[string]any // each must carry a unique "eventId"
	Blobs        [][]byte
}

// Digest returns "sha256:<hex>" of exact bytes.
func Digest(b []byte) string {
	s := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(s[:])
}

// Canonical encodes v as deterministic JSON: sorted object keys, compact,
// no HTML escaping, no trailing newline. Numbers round-trip as literals.
func Canonical(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(generic); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func inputErr(why string) error { return fmt.Errorf("%w: %s", ErrInput, why) }

// Write stages every object in a sibling directory on the same volume,
// fsyncs files and directories, writes manifest.json last, then atomically
// renames the stage to out and fsyncs the parent. It returns the manifest
// digest. out must not already exist.
func Write(out string, in Input) (string, error) {
	if !idRe.MatchString(in.RecordingID) || !digestRe.MatchString(in.PolicyDigest) {
		return "", inputErr("recordingId or policyDigest")
	}
	if in.Status != "complete" && in.Status != "partial" && in.Status != "unknown" {
		return "", inputErr("status")
	}
	if len(in.Coverage) == 0 || len(in.Events) == 0 {
		return "", inputErr("coverage and events required")
	}
	blobSizes := map[string]int{}
	for _, b := range in.Blobs {
		blobSizes[Digest(b)] = len(b)
	}
	var seg bytes.Buffer
	ids := map[string]bool{}
	for _, ev := range in.Events {
		id, _ := ev["eventId"].(string)
		if !idRe.MatchString(id) || ids[id] {
			return "", inputErr("missing or duplicate eventId")
		}
		ids[id] = true
		if err := checkPayloadRef(ev, blobSizes); err != nil {
			return "", inputErr(err.Error())
		}
		line, err := Canonical(ev)
		if err != nil {
			return "", inputErr("event not encodable")
		}
		seg.Write(line)
		seg.WriteByte('\n')
	}
	segBytes := seg.Bytes()

	parent := filepath.Dir(out)
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		return "", inputErr("output already exists")
	}
	stage, err := os.MkdirTemp(parent, stagePrefix)
	if err != nil {
		return "", err
	}
	for _, d := range []string{"segments", "blobs"} {
		if err := os.Mkdir(filepath.Join(stage, d), 0o700); err != nil {
			return "", err
		}
	}
	var blobs []map[string]any
	written := map[string]bool{}
	for _, b := range in.Blobs {
		d := Digest(b)
		if written[d] { // identical bytes share one content-addressed object
			continue
		}
		written[d] = true
		if err := writeSync(filepath.Join(stage, "blobs", hexOf(d)), b); err != nil {
			return "", err
		}
		blobs = append(blobs, map[string]any{"digest": d, "bytes": len(b)})
	}
	if blobs == nil {
		blobs = []map[string]any{}
	}
	if err := syncDir(filepath.Join(stage, "blobs")); err != nil {
		return "", err
	}
	crashHook("after-blobs")
	segDigest := Digest(segBytes)
	if err := writeSync(filepath.Join(stage, "segments", hexOf(segDigest)+".ndjson"), segBytes); err != nil {
		return "", err
	}
	if err := syncDir(filepath.Join(stage, "segments")); err != nil {
		return "", err
	}
	crashHook("after-segments")
	manifest := map[string]any{
		"version": version, "recordingId": in.RecordingID, "policyDigest": in.PolicyDigest, "status": in.Status,
		"segments": []map[string]any{{"digest": segDigest, "bytes": len(segBytes), "events": len(in.Events)}},
		"blobs":    blobs, "coverage": in.Coverage,
	}
	mb, err := Canonical(manifest)
	if err != nil {
		return "", inputErr("manifest not encodable")
	}
	mb = append(mb, '\n')
	tmp := filepath.Join(stage, "manifest.json.tmp")
	if err := writeSync(tmp, mb); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, filepath.Join(stage, "manifest.json")); err != nil {
		return "", err
	}
	if err := syncDir(stage); err != nil {
		return "", err
	}
	crashHook("after-manifest")
	crashHook("before-publish")
	// Spike limitation: Lstat+Rename is not RENAME_NOREPLACE; a concurrent
	// creator of an empty out directory could be replaced.
	if err := os.Rename(stage, out); err != nil {
		return "", err
	}
	if err := syncDir(parent); err != nil {
		return "", err
	}
	return Digest(mb), nil
}

func hexOf(d string) string { return strings.TrimPrefix(d, "sha256:") }

func checkPayloadRef(ev map[string]any, blobs map[string]int) error {
	p, ok := ev["payload"]
	if !ok {
		return nil
	}
	pm, ok := p.(map[string]any)
	if !ok {
		return errors.New("payload not an object")
	}
	d, _ := pm["digest"].(string)
	size, known := blobs[d]
	if !known {
		return errors.New("payload references unknown blob")
	}
	if n, ok := toInt(pm["bytes"]); !ok || n != int64(size) {
		return errors.New("payload size mismatch")
	}
	return nil
}

func toInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	}
	return 0, false
}

func writeSync(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// Reconcile removes orphaned stage directories owned by this writer
// (prefix match, real directories only, symlinks ignored) under parent.
func Reconcile(parent string) (int, error) {
	ents, err := os.ReadDir(parent)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), stagePrefix) || e.Type()&os.ModeSymlink != 0 || !e.IsDir() {
			continue
		}
		if err := os.RemoveAll(filepath.Join(parent, e.Name())); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

type manifestDoc struct {
	Version      string           `json:"version"`
	RecordingID  string           `json:"recordingId"`
	PolicyDigest string           `json:"policyDigest"`
	Status       string           `json:"status"`
	Segments     []segRef         `json:"segments"`
	Blobs        []blobRef        `json:"blobs"`
	Coverage     []map[string]any `json:"coverage"`
}
type segRef struct {
	Digest string `json:"digest"`
	Bytes  int64  `json:"bytes"`
	Events int64  `json:"events"`
}
type blobRef struct {
	Digest string `json:"digest"`
	Bytes  int64  `json:"bytes"`
}

func corrupt(why string) error { return fmt.Errorf("%w: %s", ErrCorrupt, why) }

// readRegular opens a non-symlink regular file, confirms the opened file
// is the one that was Lstat'd, and reads at most limit bytes.
func readRegular(path string, limit int64) ([]byte, error) {
	li, err := os.Lstat(path)
	if err != nil || !li.Mode().IsRegular() {
		return nil, corrupt("missing or non-regular object")
	}
	if li.Size() > limit {
		return nil, corrupt("object too large")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, corrupt("unreadable object")
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !os.SameFile(li, fi) {
		return nil, corrupt("object changed during verification")
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, corrupt("object too large")
	}
	return b, nil
}

// Verify checks a published snapshot and returns its manifest digest.
func Verify(dir string) (string, error) {
	li, err := os.Lstat(dir)
	if err != nil || !li.IsDir() {
		return "", corrupt("snapshot root missing, not a directory or a symlink")
	}
	mb, err := readRegular(filepath.Join(dir, "manifest.json"), maxManifestBytes)
	if err != nil {
		return "", err
	}
	dec := json.NewDecoder(bytes.NewReader(mb))
	dec.DisallowUnknownFields()
	var m manifestDoc
	if err := dec.Decode(&m); err != nil {
		return "", corrupt("manifest does not parse strictly")
	}
	if dec.More() {
		return "", corrupt("trailing manifest data")
	}
	if m.Version != version || !idRe.MatchString(m.RecordingID) || !digestRe.MatchString(m.PolicyDigest) ||
		(m.Status != "complete" && m.Status != "partial" && m.Status != "unknown") || len(m.Segments) == 0 || len(m.Coverage) == 0 {
		return "", corrupt("manifest fields invalid")
	}
	if err := expectEntries(dir, map[string]bool{"manifest.json": true, "segments": true, "blobs": true}); err != nil {
		return "", err
	}
	blobSizes := map[string]int{}
	wantBlobs := map[string]bool{}
	for _, b := range m.Blobs {
		if !digestRe.MatchString(b.Digest) || wantBlobs[hexOf(b.Digest)] {
			return "", corrupt("bad or duplicate blob reference")
		}
		raw, err := readRegular(filepath.Join(dir, "blobs", hexOf(b.Digest)), maxObjectBytes)
		if err != nil {
			return "", err
		}
		if Digest(raw) != b.Digest || int64(len(raw)) != b.Bytes {
			return "", corrupt("blob digest or size mismatch")
		}
		wantBlobs[hexOf(b.Digest)] = true
		blobSizes[b.Digest] = len(raw)
	}
	wantSegs := map[string]bool{}
	ids := map[string]bool{}
	for _, s := range m.Segments {
		name := hexOf(s.Digest) + ".ndjson"
		if !digestRe.MatchString(s.Digest) || wantSegs[name] {
			return "", corrupt("bad or duplicate segment reference")
		}
		raw, err := readRegular(filepath.Join(dir, "segments", name), maxObjectBytes)
		if err != nil {
			return "", err
		}
		if Digest(raw) != s.Digest || int64(len(raw)) != s.Bytes {
			return "", corrupt("segment digest or size mismatch")
		}
		if len(raw) == 0 || raw[len(raw)-1] != '\n' {
			return "", corrupt("segment missing final LF")
		}
		var count int64
		sc := bufio.NewScanner(bytes.NewReader(raw))
		sc.Buffer(make([]byte, 0, 64<<10), maxObjectBytes)
		for sc.Scan() {
			count++
			d := json.NewDecoder(bytes.NewReader(sc.Bytes()))
			d.UseNumber()
			var ev map[string]any
			if err := d.Decode(&ev); err != nil || d.More() {
				return "", corrupt("segment line is not one JSON object")
			}
			id, _ := ev["eventId"].(string)
			if !idRe.MatchString(id) || ids[id] {
				return "", corrupt("missing or duplicate eventId")
			}
			ids[id] = true
			if err := checkPayloadRef(ev, blobSizes); err != nil {
				return "", corrupt(err.Error())
			}
		}
		if sc.Err() != nil || count != s.Events {
			return "", corrupt("segment event count mismatch")
		}
		wantSegs[name] = true
	}
	if err := expectEntries(filepath.Join(dir, "blobs"), wantBlobs); err != nil {
		return "", err
	}
	if err := expectEntries(filepath.Join(dir, "segments"), wantSegs); err != nil {
		return "", err
	}
	return Digest(mb), nil
}

// expectEntries rejects any directory entry that is not exactly expected.
func expectEntries(dir string, want map[string]bool) error {
	li, err := os.Lstat(dir)
	if err != nil || !li.IsDir() {
		return corrupt("missing or symlinked directory")
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return corrupt("unreadable directory")
	}
	if len(ents) != len(want) {
		return corrupt("unexpected or missing directory entries")
	}
	for _, e := range ents {
		if !want[e.Name()] {
			return corrupt("unexpected directory entry")
		}
	}
	return nil
}
