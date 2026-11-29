// THROWAWAY M0 spike test. Not production code.
package sanitize_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/policy"
	"github.com/dipjyotimetia/replow/spikes/core/proxy"
	"github.com/dipjyotimetia/replow/spikes/core/sanitize"
)

var now = time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)

func pol(t *testing.T, unknown string) *policy.Policy {
	t.Helper()
	raw := `{"version":"replow/v0.1","policyId":"p","expiresAt":"2099-01-01T00:00:00Z","allowedEndpoints":["svc"],"allowedOperations":["POST /x"],"allowedJsonPointers":["/a","/n/keep"],"unknownBody":"` + unknown + `","maxBodyBytes":1024,"maxCaptureSeconds":60,"maxRecordingBytes":1048576}`
	p, err := policy.Parse([]byte(raw), now)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func ex(body string, ct string, trunc bool) proxy.Exchange {
	h := http.Header{"Content-Type": {ct}}
	return proxy.Exchange{PairID: "pair-1", Source: "svc", Role: "entry", Method: "POST", Path: "/x", ObservedAt: now,
		RequestHeaders: h, RequestBody: []byte(body), RequestTruncated: trunc, Status: 200, ResponseHeaders: http.Header{}}
}

func TestBodyDispositions(t *testing.T) {
	cases := []struct {
		name, unknown, body, ct string
		trunc                   bool
		wantEvents              int
		wantRedaction, wantBlob string
		wantStatus              string
	}{
		{"nested allowlist", "reject", `{"a":1,"secret":"SYNTHETIC-CANARY","n":{"keep":true,"drop":"SYNTHETIC-CANARY"}}`, "application/json", false, 2, "sanitized", `{"a":1,"n":{"keep":true}}`, "complete"},
		{"truncated is partial", "reject", `{"a":`, "application/json", true, 2, "metadata_only", "", "partial"},
		{"duplicate keys metadata-only", "metadata_only", `{"a":1,"a":"SYNTHETIC-CANARY"}`, "application/json", false, 2, "metadata_only", "", "complete"},
		{"binary metadata-only", "metadata_only", "SYNTHETIC-CANARY\x00", "application/octet-stream", false, 2, "metadata_only", "", "complete"},
		{"binary rejected", "reject", "SYNTHETIC-CANARY\x00", "application/octet-stream", false, 0, "", "", "complete"},
		{"exact decimal kept", "reject", `{"a":1.000000000000000000001}`, "application/json; charset=utf-8", false, 2, "sanitized", `{"a":1.000000000000000000001}`, "complete"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := sanitize.NewRecording(pol(t, c.unknown), "rec", now)
			r.Add([]proxy.Exchange{ex(c.body, c.ct, c.trunc)}, 0, "inbound")
			in := r.Input()
			if len(in.Events) != c.wantEvents {
				t.Fatalf("events=%d want %d", len(in.Events), c.wantEvents)
			}
			if in.Status != c.wantStatus {
				t.Fatalf("status=%s want %s", in.Status, c.wantStatus)
			}
			all := ""
			for _, b := range in.Blobs {
				all += string(b)
			}
			if strings.Contains(all, "SYNTHETIC-CANARY") {
				t.Fatalf("canary in blob")
			}
			if c.wantEvents == 0 {
				return
			}
			if got := in.Events[0]["redaction"]; got != c.wantRedaction {
				t.Fatalf("redaction=%v want %s", got, c.wantRedaction)
			}
			if c.wantBlob != "" && (len(in.Blobs) != 1 || string(in.Blobs[0]) != c.wantBlob) {
				t.Fatalf("blob=%q want %s", in.Blobs, c.wantBlob)
			}
		})
	}
}

func TestDroppedMakesCoveragePartial(t *testing.T) {
	r := sanitize.NewRecording(pol(t, "reject"), "rec", now)
	r.Add([]proxy.Exchange{ex(`{"a":1}`, "application/json", false)}, 3, "inbound")
	in := r.Input()
	if in.Status != "partial" || in.Coverage[0]["dropped"] != int64(3) || in.Coverage[0]["eligible"] != int64(4) {
		t.Fatalf("coverage not honest: %v %v", in.Status, in.Coverage)
	}
}
