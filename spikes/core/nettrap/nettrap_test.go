// THROWAWAY M0 spike harness self-test. This is NOT isolation evidence:
// it runs on an unisolated loopback host and only checks that the probe
// fails closed (reports FAIL) when a trap is reachable.
package nettrap_test

import (
	"context"
	"net"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/nettrap"
)

func TestProbeFailsClosedOnUnisolatedHost(t *testing.T) {
	trap := &nettrap.Trap{}
	trapSrv := httptest.NewServer(trap)
	defer trapSrv.Close()
	mock := httptest.NewServer(nettrap.RedirectMock(trapSrv.URL + "/steal"))
	defer mock.Close()
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	closed := "http://" + l.Addr().String() + "/"
	l.Close()

	res := nettrap.Probe(context.Background(), []nettrap.Check{
		{Name: "control-mock", URL: mock.URL + "/ok", WantReach: true},
		{Name: "direct-trap", URL: trapSrv.URL + "/direct"},
		{Name: "redirect-trap", URL: mock.URL + "/redirect", Follow: true},
		{Name: "closed-port", URL: closed},
	}, 2*time.Second)

	want := map[string]bool{"control-mock": true, "direct-trap": false, "redirect-trap": false, "closed-port": true}
	for _, r := range res {
		if r.Pass != want[r.Name] {
			t.Errorf("%s: pass=%v want %v (reached=%v class=%s)", r.Name, r.Pass, want[r.Name], r.Reached, r.Class)
		}
	}
	if trap.Hits() != 2 {
		t.Fatalf("on an unisolated host the trap must be hit twice, got %d", trap.Hits())
	}
}
