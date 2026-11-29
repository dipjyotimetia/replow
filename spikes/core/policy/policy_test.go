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

// Review finding 5: each bound is exercised on its own. The violating
// document is otherwise valid (or, for depth, differs from a control only
// by one nesting level), and the specific safe reason is asserted, so the
// test fails if that bound is removed.
func TestEachBoundRejectsOnItsOwn(t *testing.T) {
	valid := "{" + base + "}"
	nest := func(n int) string { // n nested arrays as the allowedJsonPointers value
		return "{" + strings.Replace(base, `["/sku"]`, strings.Repeat("[", n)+strings.Repeat("]", n), 1) + "}"
	}
	pad := func(total int) string { // whitespace keeps the policy valid JSON
		return valid + strings.Repeat(" ", total-len(valid))
	}
	cases := []struct {
		name, in, reason string // reason "" means must parse
	}{
		{"size: control at limit", pad(policy.MaxPolicyBytes), ""},
		{"size: one byte over", pad(policy.MaxPolicyBytes + 1), "document: size out of bounds"},
		{"utf8: control valid multibyte", "{" + strings.Replace(base, `"POST /checkout"`, `"POST /checkouté"`, 1) + "}", ""},
		{"utf8: invalid byte in operation", "{" + strings.Replace(base, `"POST /checkout"`, "\"POST /checkout\xff\"", 1) + "}", "document: invalid UTF-8"},
		{"depth: control at 64", nest(maxDepthMinusTop()), "allowedJsonPointers: not a string array"},
		{"depth: 65", nest(maxDepthMinusTop() + 1), "document: too deep"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := policy.Parse([]byte(c.in), now)
			if c.reason == "" {
				if err != nil {
					t.Fatalf("control must parse: %v", err)
				}
				return
			}
			if !errors.Is(err, policy.ErrInvalid) || !strings.HasSuffix(err.Error(), c.reason) {
				t.Fatalf("want reason %q, got %v", c.reason, err)
			}
		})
	}
}

// maxDepthMinusTop is the number of nested arrays that, inside the
// top-level object, reach exactly policy.MaxDepth.
func maxDepthMinusTop() int { return policy.MaxDepth - 1 }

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
