package main

import (
	"bytes"
	"strings"
	"testing"
)

// These are bootstrap checks only, not SPEC-01 or M1 acceptance evidence.
func TestStarterHelp(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"--help"}, &out, &err); code != 0 || !strings.Contains(out.String(), "pre-implementation") || err.Len() != 0 {
		t.Fatalf("unexpected help: code=%d out=%q err=%q", code, out.String(), err.String())
	}
}

func TestStarterDoesNotClaimProductSupport(t *testing.T) {
	for _, args := range [][]string{nil, {"record"}, {"inspect"}, {"replay"}, {"doctor"}, {"synthetic-secret-canary"}} {
		var out, err bytes.Buffer
		code := run(args, &out, &err)
		if code != 64 || out.Len() != 0 || err.Len() == 0 || strings.Contains(err.String(), "synthetic-secret-canary") {
			t.Fatal("unsupported argv was not rejected safely")
		}
	}
}
