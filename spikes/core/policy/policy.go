// Package policy is a THROWAWAY M0-CORE-SPIKE experiment for strict,
// bounded parsing of a replow/v0.1 capture policy. It is not production
// code and must not be imported outside spikes/.
package policy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"
)

const (
	// MaxPolicyBytes bounds the raw policy document (spike choice).
	MaxPolicyBytes = 64 << 10
	// MaxDepth is the CONTRACTS.md bounded JSON depth.
	MaxDepth = 64
	version  = "replow/v0.1"
)

var (
	// ErrInvalid maps to CLI exit 64 (invalid configuration).
	ErrInvalid = errors.New("INVALID_CONFIG")
	// ErrExpired maps to POLICY_DENIED (denied scope, exit 2).
	ErrExpired = errors.New("POLICY_DENIED")

	idRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)
)

// Policy is the parsed authorization envelope plus digest of exact bytes.
type Policy struct {
	PolicyID            string
	ExpiresAt           time.Time
	AllowedEndpoints    []string
	AllowedOperations   []string
	AllowedJSONPointers []string
	UnknownBody         string
	MaxBodyBytes        int64
	MaxCaptureSeconds   int64
	MaxRecordingBytes   int64
	Digest              string
}

// invalid builds a safe error: only fixed field names, never input values.
func invalid(field, why string) error { return fmt.Errorf("%w: %s: %s", ErrInvalid, field, why) }

var knownFields = []string{"version", "policyId", "expiresAt", "allowedEndpoints", "allowedOperations",
	"allowedJsonPointers", "unknownBody", "maxBodyBytes", "maxCaptureSeconds", "maxRecordingBytes"}

// Parse validates raw bytes strictly; now is injected for expiry checks.
func Parse(raw []byte, now time.Time) (*Policy, error) {
	if len(raw) == 0 || len(raw) > MaxPolicyBytes {
		return nil, invalid("document", "size out of bounds")
	}
	if !utf8.Valid(raw) {
		return nil, invalid("document", "invalid UTF-8")
	}
	if err := checkStructure(raw); err != nil {
		return nil, err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, invalid("document", "not an object")
	}
	if len(top) != len(knownFields) {
		// Either unknown or missing fields; find which for a safe message.
		for _, k := range knownFields {
			if _, ok := top[k]; !ok {
				return nil, invalid(k, "missing")
			}
		}
		return nil, invalid("document", "unknown field")
	}
	for _, k := range knownFields {
		if _, ok := top[k]; !ok {
			return nil, invalid(k, "missing")
		}
	}
	p := &Policy{}
	var v, exp string
	var err error
	if err = str(top, "version", &v); err != nil {
		return nil, err
	}
	if v != version {
		return nil, invalid("version", "unsupported")
	}
	if err = str(top, "policyId", &p.PolicyID); err != nil {
		return nil, err
	}
	if !idRe.MatchString(p.PolicyID) {
		return nil, invalid("policyId", "pattern")
	}
	if err = str(top, "expiresAt", &exp); err != nil {
		return nil, err
	}
	if p.ExpiresAt, err = time.Parse(time.RFC3339Nano, exp); err != nil {
		return nil, invalid("expiresAt", "not RFC3339")
	}
	if p.AllowedEndpoints, err = strList(top, "allowedEndpoints", 1); err != nil {
		return nil, err
	}
	for _, e := range p.AllowedEndpoints {
		if !idRe.MatchString(e) {
			return nil, invalid("allowedEndpoints", "pattern")
		}
	}
	if p.AllowedOperations, err = strList(top, "allowedOperations", 1); err != nil {
		return nil, err
	}
	for _, o := range p.AllowedOperations {
		if o == "" {
			return nil, invalid("allowedOperations", "empty")
		}
	}
	if p.AllowedJSONPointers, err = strList(top, "allowedJsonPointers", 0); err != nil {
		return nil, err
	}
	for _, ptr := range p.AllowedJSONPointers {
		if !validPointer(ptr) {
			return nil, invalid("allowedJsonPointers", "not RFC 6901")
		}
	}
	if err = str(top, "unknownBody", &p.UnknownBody); err != nil {
		return nil, err
	}
	if p.UnknownBody != "metadata_only" && p.UnknownBody != "reject" {
		return nil, invalid("unknownBody", "enum")
	}
	if p.MaxBodyBytes, err = boundedInt(top, "maxBodyBytes", 1, 65536); err != nil {
		return nil, err
	}
	if p.MaxCaptureSeconds, err = boundedInt(top, "maxCaptureSeconds", 1, 60); err != nil {
		return nil, err
	}
	if p.MaxRecordingBytes, err = boundedInt(top, "maxRecordingBytes", 1, 104857600); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	p.Digest = "sha256:" + hex.EncodeToString(sum[:])
	// Expiry is checked last so a structurally invalid policy is always 64.
	if !now.Before(p.ExpiresAt) {
		return nil, fmt.Errorf("%w: expiresAt: expired", ErrExpired)
	}
	return p, nil
}

// AllowsOperation reports whether endpoint and operation are both in scope.
// Spike limitation: v0.1 policy does not bind operations to endpoints.
func (p *Policy) AllowsOperation(endpoint, op string) bool {
	return contains(p.AllowedEndpoints, endpoint) && contains(p.AllowedOperations, op)
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

type frame struct {
	obj    bool
	keys   map[string]bool
	expKey bool
}

// markValue records that a value completed inside the current container;
// in an object the next token must be a key or '}'.
func markValue(stack []*frame) {
	if n := len(stack); n > 0 && stack[n-1].obj {
		stack[n-1].expKey = true
	}
}

// CheckJSONObject applies the same bounded structural rules to any
// untrusted JSON document (spike reuse by the sanitizer): valid UTF-8,
// single top-level object, depth <= MaxDepth, no duplicate keys.
func CheckJSONObject(raw []byte) error {
	if !utf8.Valid(raw) {
		return invalid("document", "invalid UTF-8")
	}
	return checkStructure(raw)
}

// checkStructure walks tokens: one top-level object, depth <= MaxDepth,
// no duplicate keys at any level, nothing after the value.
func checkStructure(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var stack []*frame
	seen := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return invalid("document", "malformed JSON")
		}
		if !seen {
			if d, ok := tok.(json.Delim); !ok || d != '{' {
				return invalid("document", "not an object")
			}
		} else if len(stack) == 0 {
			return invalid("document", "trailing data")
		}
		seen = true
		if n := len(stack); n > 0 && stack[n-1].obj && stack[n-1].expKey {
			if d, ok := tok.(json.Delim); ok && d == '}' {
				stack = stack[:n-1]
				markValue(stack)
				continue
			}
			k, ok := tok.(string)
			if !ok {
				return invalid("document", "malformed JSON")
			}
			if stack[n-1].keys[k] {
				return invalid("document", "duplicate key")
			}
			stack[n-1].keys[k] = true
			stack[n-1].expKey = false
			continue
		}
		if d, ok := tok.(json.Delim); ok {
			switch d {
			case '{', '[':
				if len(stack) >= MaxDepth {
					return invalid("document", "too deep")
				}
				stack = append(stack, &frame{obj: d == '{', keys: map[string]bool{}, expKey: d == '{'})
			case ']':
				stack = stack[:len(stack)-1]
				markValue(stack)
			}
			continue
		}
		markValue(stack)
	}
	if len(stack) != 0 || !seen {
		return invalid("document", "malformed JSON")
	}
	return nil
}

func str(top map[string]json.RawMessage, k string, out *string) error {
	raw := bytes.TrimSpace(top[k])
	if len(raw) == 0 || raw[0] != '"' {
		return invalid(k, "not a string")
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return invalid(k, "not a string")
	}
	return nil
}

func strList(top map[string]json.RawMessage, k string, min int) ([]string, error) {
	raw := bytes.TrimSpace(top[k])
	if len(raw) == 0 || raw[0] != '[' {
		return nil, invalid(k, "not an array")
	}
	var xs []string
	if err := json.Unmarshal(raw, &xs); err != nil {
		return nil, invalid(k, "not a string array")
	}
	if len(xs) < min {
		return nil, invalid(k, "too few items")
	}
	return xs, nil
}

func boundedInt(top map[string]json.RawMessage, k string, lo, hi int64) (int64, error) {
	n, err := strconv.ParseInt(string(bytes.TrimSpace(top[k])), 10, 64)
	if err != nil {
		return 0, invalid(k, "not an integer in range")
	}
	if n < lo || n > hi {
		return 0, invalid(k, "out of range")
	}
	return n, nil
}

// validPointer: RFC 6901, non-root, "~" only as "~0" or "~1".
func validPointer(p string) bool {
	if len(p) == 0 || p[0] != '/' {
		return false
	}
	for i := 0; i < len(p); i++ {
		if p[i] == '~' && (i+1 >= len(p) || (p[i+1] != '0' && p[i+1] != '1')) {
			return false
		}
	}
	return true
}
