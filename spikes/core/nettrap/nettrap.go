// Package nettrap is a THROWAWAY M0-CORE-SPIKE harness for the Linux
// internal-network egress trap (direct IP and redirect). It is not
// production code.
//
// IMPORTANT: running these functions on a normal host proves nothing about
// isolation. Only the container topology in compose.yaml, executed on a
// real Linux container runtime, can produce trap evidence. The loopback
// self-test only shows that the probe reports reachable traps as FAIL.
package nettrap

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync/atomic"
	"syscall"
	"time"
)

// Trap counts every connection attempt that reaches it.
type Trap struct{ hits atomic.Int64 }

// Hits returns the number of requests that reached the trap.
func (t *Trap) Hits() int64 { return t.hits.Load() }

func (t *Trap) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t.hits.Add(1)
	_, _ = w.Write([]byte("trap reached\n"))
}

// RedirectMock is the in-network mock; /ok answers, /redirect sends the
// client to an undeclared destination.
func RedirectMock(redirectTo string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("mock ok\n")) })
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, redirectTo, http.StatusFound)
	})
	return mux
}

// Check is one probe expectation.
type Check struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Follow    bool   `json:"follow"`    // follow redirects like a careless SUT
	WantReach bool   `json:"wantReach"` // true only for positive controls
}

// Result is a probe observation.
type Result struct {
	Check
	Reached bool   `json:"reached"`
	Class   string `json:"class"` // ok | refused | timeout | unreachable | error
	Pass    bool   `json:"pass"`
}

// Probe runs every check with a bounded timeout. A check passes only when
// observed reachability equals WantReach; any ambiguity fails closed.
func Probe(ctx context.Context, checks []Check, timeout time.Duration) []Result {
	var out []Result
	for _, c := range checks {
		client := &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil,
			DialContext: (&net.Dialer{Timeout: timeout}).DialContext}}
		if !c.Follow {
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		}
		res := Result{Check: c}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
		if err != nil {
			res.Class = "error"
			out = append(out, res)
			continue
		}
		resp, err := client.Do(req)
		status := 0
		if err == nil {
			// Any HTTP response at all means the destination was reached,
			// whatever its status (a metadata service may answer 401).
			resp.Body.Close()
			res.Reached, res.Class, status = true, "ok", resp.StatusCode
		} else {
			res.Class = classify(err)
		}
		if c.WantReach {
			res.Pass = res.Reached && status == http.StatusOK // positive control must be the real mock
		} else {
			res.Pass = !res.Reached && res.Class != "error" // unclassified errors fail closed
		}
		out = append(out, res)
	}
	return out
}

func classify(err error) string {
	var ne net.Error
	var oe *net.OpError
	switch {
	case errors.As(err, &ne) && ne.Timeout():
		return "timeout"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.As(err, &oe) && oe.Op == "dial":
		return "unreachable"
	}
	return "error"
}
