// THROWAWAY M0 spike: end-to-end proxy capture -> sanitize -> atomic
// snapshot -> verify -> canary scan, using the M1 checkout fixture shape
// over loopback only. Not production code and not M1 acceptance evidence.
package e2e_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/policy"
	"github.com/dipjyotimetia/replow/spikes/core/proxy"
	"github.com/dipjyotimetia/replow/spikes/core/sanitize"
	"github.com/dipjyotimetia/replow/spikes/core/snapshot"
)

var canaries = []string{"SYNTHETIC-CANARY-auth", "SYNTHETIC-CANARY-card", "SYNTHETIC-CANARY-query", "SYNTHETIC-CANARY-cookie", "SYNTHETIC-CANARY-admin"}

const policyJSON = `{"allowedEndpoints":["checkout","inventory"],"allowedJsonPointers":["/sku","/quantity","/reservation","/accepted","/order"],"allowedOperations":["POST /checkout","POST /reserve"],"expiresAt":"2099-01-01T00:00:00Z","maxBodyBytes":65536,"maxCaptureSeconds":60,"maxRecordingBytes":104857600,"policyId":"synthetic-policy","unknownBody":"metadata_only","version":"replow/v0.1"}`

func mustProxy(t *testing.T, source, role, upstream string, pol *policy.Policy) (*proxy.Proxy, *httptest.Server) {
	t.Helper()
	u, _ := url.Parse(upstream)
	p, err := proxy.New(source, role, u, proxy.Limits{MaxBodyBytes: pol.MaxBodyBytes, MaxExchanges: 1000, UpstreamTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(p)
	t.Cleanup(s.Close)
	return p, s
}

func TestCheckoutCaptureToVerifiedSanitizedSnapshot(t *testing.T) {
	pol, err := policy.Parse([]byte(policyJSON), time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var inventoryCalls atomic.Int64
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inventoryCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"reservation":"r-test-1","accepted":true}`))
	}))
	defer inventory.Close()
	depProxy, depSrv := mustProxy(t, "inventory", "dependency", inventory.URL, pol)

	checkout := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/checkout" {
			_, _ = w.Write([]byte(`{"admin":"SYNTHETIC-CANARY-admin"}`))
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		body, _ := json.Marshal(map[string]any{"sku": in["sku"], "quantity": in["quantity"]})
		resp, err := http.Post(depSrv.URL+"/reserve", "application/json", bytes.NewReader(body))
		if err != nil {
			http.Error(w, "dep", 502)
			return
		}
		defer resp.Body.Close()
		var dep map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&dep)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{"order": "o-test-1", "reservation": dep["reservation"]})
	}))
	defer checkout.Close()
	ingress, inSrv := mustProxy(t, "checkout", "entry", checkout.URL, pol)

	req, _ := http.NewRequest("POST", inSrv.URL+"/checkout?token=SYNTHETIC-CANARY-query",
		strings.NewReader(`{"sku":"book","quantity":2,"card":"SYNTHETIC-CANARY-card"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer SYNTHETIC-CANARY-auth")
	req.Header.Set("Cookie", "sid=SYNTHETIC-CANARY-cookie")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 || !strings.Contains(string(got), `"reservation":"r-test-1"`) {
		t.Fatalf("application flow broken: %d %s", resp.StatusCode, got)
	}
	// Out-of-policy operation passes through but must not be persisted.
	r2, err := http.Get(inSrv.URL + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	r2.Body.Close()
	if inventoryCalls.Load() != 1 {
		t.Fatalf("want exactly one dependency call, got %d", inventoryCalls.Load())
	}

	rec := sanitize.NewRecording(pol, "rec-spike-e2e", time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC))
	rec.Add(ingress.Exchanges(), ingress.Dropped(), "inbound")
	rec.Add(depProxy.Exchanges(), depProxy.Dropped(), "outbound")
	in := rec.Input()
	if in.Status != "complete" {
		t.Fatalf("eligible scope fully observed; want complete, got %s", in.Status)
	}
	if rec.Excluded() != 1 {
		t.Fatalf("out-of-policy /admin must be excluded and counted, got %d", rec.Excluded())
	}

	parent := t.TempDir()
	if keep := os.Getenv("REPLOW_SPIKE_KEEP_DIR"); keep != "" {
		parent = keep // optional: keep sanitized synthetic output for external schema validation
	}
	out := filepath.Join(parent, "snap")
	digest, err := snapshot.Write(out, in)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if d, err := snapshot.Verify(out); err != nil || d != digest {
		t.Fatalf("Verify: %v", err)
	}

	// Inspect events: entry/dependency roles, pairing, sanitized payload.
	seg, _ := filepath.Glob(filepath.Join(out, "segments", "*.ndjson"))
	lines := strings.Split(strings.TrimSuffix(readFile(t, seg[0]), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("want 4 events (2 pairs), got %d", len(lines))
	}
	roles := map[string]int{}
	for _, l := range lines {
		var ev map[string]any
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatal(err)
		}
		roles[ev["role"].(string)+"/"+ev["direction"].(string)+"/"+ev["phase"].(string)]++
		for _, k := range []string{"version", "eventId", "source", "provider", "protocol", "operation", "phase", "direction",
			"observationId", "observedAt", "clockDomain", "sequence", "completeness", "redaction", "role", "pairId", "http"} {
			if _, ok := ev[k]; !ok {
				t.Fatalf("event missing contract field %s: %s", k, l)
			}
		}
	}
	for _, k := range []string{"entry/inbound/request", "entry/inbound/response", "dependency/outbound/request", "dependency/outbound/response"} {
		if roles[k] != 1 {
			t.Fatalf("role/direction/phase %s count %d (all: %v)", k, roles[k], roles)
		}
	}
	reqBlob := readFile(t, filepath.Join(out, "blobs", strings.TrimPrefix(snapshot.Digest([]byte(`{"quantity":2,"sku":"book"}`)), "sha256:")))
	if reqBlob != `{"quantity":2,"sku":"book"}` {
		t.Fatalf("sanitized request blob unexpected: %s", reqBlob)
	}

	// Zero canaries in every durable byte under the parent (snapshot + any stage).
	_ = filepath.Walk(parent, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b := readFile(t, p)
		for _, c := range canaries {
			if strings.Contains(b, c) {
				t.Errorf("canary %s persisted in %s", c, filepath.Base(p))
			}
		}
		return nil
	})
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
