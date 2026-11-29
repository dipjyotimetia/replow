package cloudrunspike

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Seam: real HTTP clients -> ingress proxy (the container that owns $PORT) ->
// app on a different loopback port. Models the Cloud Run multi-container
// shape locally; says nothing about Cloud Run itself.

const canary = "CANARY-TOKEN-91d2"

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	return p
}

func startApp(t *testing.T, addr string, h http.Handler) {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	srv := &http.Server{Handler: h, Protocols: p}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
}

func startIngress(t *testing.T, appAddr string, rec *Recorder) string {
	t.Helper()
	t.Setenv("PORT", freePort(t)) // the platform injects $PORT
	cfg, err := ConfigFromEnv("127.0.0.1", appAddr)
	if err != nil {
		t.Fatal(err)
	}
	ing, err := NewIngress(cfg, rec)
	if err != nil {
		t.Fatal(err)
	}
	addr, stop, err := ing.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return addr
}

// The ingress records after the response is complete, so the entry can land a
// moment after the client has read the body; poll instead of racing.
func waitEntries(t *testing.T, rec *Recorder, n int) []Entry {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if es := rec.Entries(); len(es) >= n {
			return es
		}
		time.Sleep(5 * time.Millisecond)
	}
	return rec.Entries()
}

func waitCoverage(t *testing.T, rec *Recorder, total int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if c := rec.Coverage(); c.Entries+c.Gaps >= total {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("recorder never reached %d outcomes", total)
}

func h2cClient() *http.Client {
	p := new(http.Protocols)
	p.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: &http.Transport{Protocols: p}}
}

func TestIngressForwardsRecordsSanitizedAndKeepsHTTP2(t *testing.T) {
	appAddr := "127.0.0.1:" + freePort(t)
	var seenAuth atomic.Value
	var proto atomic.Int32
	startApp(t, appAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth.Store(r.Header.Get("Authorization"))
		proto.Store(int32(r.ProtoMajor))
		b, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "app:%d", len(b))
	}))
	rec := NewRecorder()
	ing := startIngress(t, appAddr, rec)

	req, _ := http.NewRequest("POST", "http://"+ing+"/orders?x="+canary, strings.NewReader("body-"+canary))
	req.Header.Set("Authorization", "Bearer "+canary)
	req.Header.Set("Cookie", "sid="+canary)
	req.Header.Set("Content-Type", "text/plain")
	resp, err := h2cClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(string(b), "app:") {
		t.Fatalf("resp %d %q", resp.StatusCode, b)
	}
	if seenAuth.Load() != "Bearer "+canary { // SUT traffic must be forwarded unmodified
		t.Fatalf("app did not receive credentials unchanged: %v", seenAuth.Load())
	}
	if proto.Load() != 2 {
		t.Fatalf("app saw HTTP/%d; want h2c preserved end to end", proto.Load())
	}
	es := waitEntries(t, rec, 1)
	if len(es) != 1 {
		t.Fatalf("entries %d", len(es))
	}
	// Persisted form must not contain the canary anywhere (headers, path query, body).
	if s := fmt.Sprintf("%+v", es[0]); strings.Contains(s, canary) {
		t.Fatalf("canary persisted: %s", s)
	}
	if es[0].Path != "/orders" || es[0].Status != 200 || es[0].ReqBodyLen != len("body-"+canary) || es[0].ReqBodySHA256 == "" {
		t.Fatalf("entry %+v", es[0])
	}
}

func TestEgressBypassingIngressIsUnobserved(t *testing.T) {
	var depCalls atomic.Int32
	dep := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		depCalls.Add(1)
		w.Write([]byte("dep"))
	}))
	defer dep.Close()
	appAddr := "127.0.0.1:" + freePort(t)
	startApp(t, appAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// App calls its dependency directly, not via any explicit proxy endpoint.
		resp, err := http.Get(dep.URL)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		resp.Body.Close()
		w.Write([]byte("ok"))
	}))
	rec := NewRecorder()
	ing := startIngress(t, appAddr, rec)
	resp, err := http.Get("http://" + ing + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v %v", resp, err)
	}
	resp.Body.Close()
	if depCalls.Load() != 1 {
		t.Fatal("dependency not called")
	}
	if n := len(waitEntries(t, rec, 1)); n != 1 { // only the ingress leg; the egress call is invisible
		t.Fatalf("entries=%d: egress must not appear", n)
	}
}

func TestRecorderFailureIsAGapNotAnOutage(t *testing.T) {
	appAddr := "127.0.0.1:" + freePort(t)
	startApp(t, appAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	rec := NewRecorder()
	ing := startIngress(t, appAddr, rec)
	rec.FailNext(1)
	for i := 0; i < 2; i++ {
		resp, err := http.Get("http://" + ing + "/")
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("app traffic must continue: %v %v", resp, err)
		}
		resp.Body.Close()
		waitCoverage(t, rec, i+1) // the post-response Record for this request must land before the next
	}
	waitEntries(t, rec, 1)
	c := rec.Coverage()
	if c.Entries != 1 || c.Gaps != 1 || c.Complete() {
		t.Fatalf("coverage %+v", c)
	}
}

func TestStartupOrderingReturns503UntilAppReady(t *testing.T) {
	appAddr := "127.0.0.1:" + freePort(t) // nothing listening yet
	rec := NewRecorder()
	ing := startIngress(t, appAddr, rec)
	resp, err := http.Get("http://" + ing + "/")
	if err != nil || resp.StatusCode != 503 {
		t.Fatalf("want 503 before app is up, got %v %v", resp, err)
	}
	resp.Body.Close()
	startApp(t, appAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("up")) }))
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		resp, err = http.Get("http://" + ing + "/")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("ingress never became ready")
}

func TestConfigRejectsInvalid(t *testing.T) {
	t.Setenv("PORT", "")
	if _, err := ConfigFromEnv("127.0.0.1", "127.0.0.1:9001"); err == nil {
		t.Fatal("missing PORT accepted")
	}
	t.Setenv("PORT", "9001")
	if _, err := ConfigFromEnv("127.0.0.1", "127.0.0.1:9001"); err == nil {
		t.Fatal("app port equal to ingress port accepted")
	}
	t.Setenv("PORT", "notaport")
	if _, err := ConfigFromEnv("127.0.0.1", "127.0.0.1:9002"); err == nil {
		t.Fatal("non-numeric PORT accepted")
	}
	t.Setenv("PORT", "9001")
	if _, err := ConfigFromEnv("127.0.0.1", "example.com:9002"); err == nil {
		t.Fatal("non-loopback app address accepted")
	}
}
