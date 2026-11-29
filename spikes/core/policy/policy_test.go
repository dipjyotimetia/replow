// THROWAWAY M0 spike test. Not production code.
package policy_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/policy"
)

var now = time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)

func examplePolicy(t *testing.T) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	p := filepath.Join(filepath.Dir(file), "..", "..", "..", "docs", "requirements", "contracts", "examples", "policy.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	return b
}

func TestParseExamplePolicy(t *testing.T) {
	raw := examplePolicy(t)
	p, err := policy.Parse(raw, now)
	if err != nil {
		t.Fatalf("Parse(example) error: %v", err)
	}
	if p.PolicyID != "synthetic-policy" || p.MaxBodyBytes != 65536 || p.UnknownBody != "metadata_only" {
		t.Fatalf("unexpected fields: %+v", p)
	}
	if !strings.HasPrefix(p.Digest, "sha256:") || len(p.Digest) != 71 {
		t.Fatalf("bad digest %q", p.Digest)
	}
	// Digest is over exact bytes: appending insignificant whitespace changes it.
	p2, err := policy.Parse(append(append([]byte{}, raw...), ' '), now)
	if err != nil {
		t.Fatalf("whitespace variant: %v", err)
	}
	if p2.Digest == p.Digest {
		t.Fatalf("digest must be over exact bytes")
	}
	if !p.AllowsOperation("checkout", "POST /checkout") || p.AllowsOperation("payments", "POST /checkout") || p.AllowsOperation("checkout", "DELETE /checkout") {
		t.Fatalf("scope check wrong")
	}
}

const base = `"version":"replow/v0.1","policyId":"p1","expiresAt":"2099-01-01T00:00:00Z","allowedEndpoints":["checkout"],"allowedOperations":["POST /checkout"],"allowedJsonPointers":["/sku"],"unknownBody":"reject","maxBodyBytes":1024,"maxCaptureSeconds":60,"maxRecordingBytes":1048576`

func TestParseRejects(t *testing.T) {
	deep := strings.Repeat(`{"a":`, 70) + "1" + strings.Repeat("}", 70)
	cases := []struct {
		name string
		in   string
		want error
	}{
		{"base ok sanity", "{" + base + "}", nil},
		{"unknown key", "{" + base + `,"rawCapture":true}`, policy.ErrInvalid},
		{"duplicate key", "{" + base + `,"maxBodyBytes":65536}`, policy.ErrInvalid},
		{"trailing data", "{" + base + "} {}", policy.ErrInvalid},
		{"wrong version", "{" + strings.Replace(base, "replow/v0.1", "replow/v0.2", 1) + "}", policy.ErrInvalid},
		{"zero body", "{" + strings.Replace(base, `"maxBodyBytes":1024`, `"maxBodyBytes":0`, 1) + "}", policy.ErrInvalid},
		{"body above contract max", "{" + strings.Replace(base, `"maxBodyBytes":1024`, `"maxBodyBytes":65537`, 1) + "}", policy.ErrInvalid},
		{"overflow", "{" + strings.Replace(base, `"maxBodyBytes":1024`, `"maxBodyBytes":99999999999999999999999`, 1) + "}", policy.ErrInvalid},
		{"fractional", "{" + strings.Replace(base, `"maxBodyBytes":1024`, `"maxBodyBytes":1.5`, 1) + "}", policy.ErrInvalid},
		{"capture too long", "{" + strings.Replace(base, `"maxCaptureSeconds":60`, `"maxCaptureSeconds":61`, 1) + "}", policy.ErrInvalid},
		{"bad unknownBody", "{" + strings.Replace(base, `"unknownBody":"reject"`, `"unknownBody":"raw"`, 1) + "}", policy.ErrInvalid},
		{"bad id", "{" + strings.Replace(base, `"policyId":"p1"`, `"policyId":"../etc"`, 1) + "}", policy.ErrInvalid},
		{"bad pointer", "{" + strings.Replace(base, `["/sku"]`, `["sku"]`, 1) + "}", policy.ErrInvalid},
		{"bad pointer escape", "{" + strings.Replace(base, `["/sku"]`, `["/a~2b"]`, 1) + "}", policy.ErrInvalid},
		{"empty endpoints", "{" + strings.Replace(base, `["checkout"]`, `[]`, 1) + "}", policy.ErrInvalid},
		{"missing field", "{" + strings.Replace(base, `,"maxRecordingBytes":1048576`, ``, 1) + "}", policy.ErrInvalid},
		{"null field", "{" + strings.Replace(base, `"unknownBody":"reject"`, `"unknownBody":null`, 1) + "}", policy.ErrInvalid},
		{"bad time", "{" + strings.Replace(base, "2099-01-01T00:00:00Z", "tomorrow", 1) + "}", policy.ErrInvalid},
		{"too deep", deep, policy.ErrInvalid},
		{"invalid utf8", "{" + strings.Replace(base, `"p1"`, "\"p\xff\"", 1) + "}", policy.ErrInvalid},
		{"expired", "{" + strings.Replace(base, "2099-01-01T00:00:00Z", "2026-11-28T00:00:00Z", 1) + "}", policy.ErrExpired},
		{"not object", `[]`, policy.ErrInvalid},
		{"empty", ``, policy.ErrInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := policy.Parse([]byte(c.in), now)
			if c.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestParseRejectsOversizedInput(t *testing.T) {
	big := "{" + base + `,"x":"` + strings.Repeat("a", policy.MaxPolicyBytes) + `"}`
	_, err := policy.Parse([]byte(big), now)
	if !errors.Is(err, policy.ErrInvalid) {
		t.Fatalf("oversize: got %v", err)
	}
}

func TestErrorsDoNotEchoInput(t *testing.T) {
	canary := "SECRET-CANARY-7f3a"
	_, err := policy.Parse([]byte("{"+base+`,"`+canary+`":1}`), now)
	if err == nil || strings.Contains(err.Error(), canary) {
		t.Fatalf("error must be safe and non-nil, got %v", err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte("{" + base + "}"))
	f.Add([]byte(`{"a":{"a":[1,2,{"b":null}]}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = policy.Parse(b, now) // must not panic
	})
}
