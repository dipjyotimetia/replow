// THROWAWAY M0 spike test. Not production code. All traffic is loopback.
package proxy_test

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/proxy"
)

const canary = "Bearer SYNTHETIC-CANARY-c0ffee"

func checkoutUpstream(t *testing.T, sawAuth *atomic.Bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Nominated") != "" || r.Header.Get("Keep-Alive") != "" {
			http.Error(w, "hop-by-hop leaked", 500)
			return
		}
		if sawAuth != nil && r.Header.Get("Authorization") != "" {
			sawAuth.Store(true)
		}
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "session=SYNTHETIC-CANARY-cookie")
		w.WriteHeader(201)
		if bytes.Contains(b, []byte(`"big"`)) {
			_, _ = w.Write(bytes.Repeat([]byte("x"), 200))
			return
		}
		_, _ = w.Write([]byte(`{"order":"o-test-1","reservation":"r-test-1"}`))
	}))
}

func newProxy(t *testing.T, upstream string, lim proxy.Limits) (*proxy.Proxy, *httptest.Server) {
	t.Helper()
	u, _ := url.Parse(upstream)
	p, err := proxy.New("checkout", "entry", u, lim)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	return p, srv
}

var defLimits = proxy.Limits{MaxBodyBytes: 64 << 10, MaxExchanges: 1000, UpstreamTimeout: 2 * time.Second}

func TestRecordsCheckoutExchangeWithoutSecrets(t *testing.T) {
	var sawAuth atomic.Bool
	up := checkoutUpstream(t, &sawAuth)
	defer up.Close()
	p, srv := newProxy(t, up.URL, defLimits)

	req, _ := http.NewRequest("POST", srv.URL+"/checkout?a=1&a=2&b=%2F", strings.NewReader(`{"sku":"book","quantity":2}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", canary)
	req.Header.Set("Cookie", "sid=SYNTHETIC-CANARY-cookie")
	req.Header.Set("Connection", "X-Nominated")
	req.Header.Set("X-Nominated", "hop")
	req.Header.Add("X-Repeat", "one")
	req.Header.Add("X-Repeat", "two")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 || string(body) != `{"order":"o-test-1","reservation":"r-test-1"}` {
		t.Fatalf("passthrough broken: %d %s", resp.StatusCode, body)
	}
	if !sawAuth.Load() {
		t.Fatalf("record mode is passthrough: upstream should still receive the application's own header")
	}
	ex := p.Exchanges()
	if len(ex) != 1 {
		t.Fatalf("want 1 exchange, got %d", len(ex))
	}
	e := ex[0]
	if e.PairID == "" || e.Source != "checkout" || e.Role != "entry" || e.Method != "POST" || e.Path != "/checkout" || e.Status != 201 {
		t.Fatalf("bad exchange: %+v", e)
	}
	if got := e.Query["a"]; len(got) != 2 || got[0] != "1" || got[1] != "2" || e.Query["b"][0] != "/" {
		t.Fatalf("query multimap not preserved: %v", e.Query)
	}
	if got := e.RequestHeaders.Values("X-Repeat"); len(got) != 2 {
		t.Fatalf("repeated headers not preserved: %v", got)
	}
	for _, h := range []string{"Authorization", "Cookie", "Connection", "X-Nominated"} {
		if e.RequestHeaders.Get(h) != "" {
			t.Fatalf("captured request header %s must be removed", h)
		}
	}
	if e.ResponseHeaders.Get("Set-Cookie") != "" {
		t.Fatalf("Set-Cookie must not be captured")
	}
	if string(e.RequestBody) != `{"sku":"book","quantity":2}` || e.RequestTruncated || e.ResponseTruncated {
		t.Fatalf("body capture wrong: %q", e.RequestBody)
	}
	if strings.Contains(e.String(), "SYNTHETIC-CANARY") {
		t.Fatalf("canary in captured exchange")
	}
}

func TestBodyOverLimitTruncatesCaptureNotPassthrough(t *testing.T) {
	up := checkoutUpstream(t, nil)
	defer up.Close()
	lim := defLimits
	lim.MaxBodyBytes = 16
	p, srv := newProxy(t, up.URL, lim)
	resp, err := http.Post(srv.URL+"/checkout", "application/json", strings.NewReader(`{"sku":"big","quantity":200000}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 || len(b) != 200 {
		t.Fatalf("passthrough must be unaffected by capture limit: %d len=%d", resp.StatusCode, len(b))
	}
	e := p.Exchanges()[0]
	if !e.RequestTruncated || !e.ResponseTruncated || len(e.RequestBody) != 16 || len(e.ResponseBody) != 16 {
		t.Fatalf("truncation not visible: reqT=%v respT=%v %d %d", e.RequestTruncated, e.ResponseTruncated, len(e.RequestBody), len(e.ResponseBody))
	}
	if e.ResponseBodyBytes != 200 {
		t.Fatalf("observed length should be counted: %d", e.ResponseBodyBytes)
	}
}

func TestExchangeCapDropsAndCounts(t *testing.T) {
	up := checkoutUpstream(t, nil)
	defer up.Close()
	lim := defLimits
	lim.MaxExchanges = 1
	p, srv := newProxy(t, up.URL, lim)
	for i := 0; i < 3; i++ {
		resp, err := http.Post(srv.URL+"/checkout", "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 201 {
			t.Fatalf("passthrough changed by capture cap: %d", resp.StatusCode)
		}
	}
	if n := len(p.Exchanges()); n != 1 || p.Dropped() != 2 {
		t.Fatalf("want 1 captured 2 dropped, got %d / %d", n, p.Dropped())
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	var trapHits atomic.Int64
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { trapHits.Add(1) }))
	defer trap.Close()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, trap.URL+"/steal", http.StatusFound)
	}))
	defer up.Close()
	p, srv := newProxy(t, up.URL, defLimits)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(srv.URL + "/checkout")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 302 || trapHits.Load() != 0 {
		t.Fatalf("proxy must not follow redirects: status=%d trap=%d", resp.StatusCode, trapHits.Load())
	}
	if p.Exchanges()[0].Status != 302 {
		t.Fatalf("redirect status should be recorded as observed")
	}
}

func TestTransportFailureIsFacetNotFabricatedResponse(t *testing.T) {
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer slow.Close()
	for _, c := range []struct{ name, url, class string }{
		{"unreachable", deadURL, "upstream_unreachable"},
		{"timeout", slow.URL, "upstream_timeout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lim := defLimits
			lim.UpstreamTimeout = 100 * time.Millisecond
			p, srv := newProxy(t, c.url, lim)
			resp, err := http.Get(srv.URL + "/reserve")
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadGateway {
				t.Fatalf("client should see 502, got %d", resp.StatusCode)
			}
			e := p.Exchanges()[0]
			if e.ErrorClass != c.class || e.Status != 0 {
				t.Fatalf("want errorClass=%s status=0, got %q %d", c.class, e.ErrorClass, e.Status)
			}
		})
	}
}

// Review finding 2: upstream aborts mid-body. ReverseProxy panics with
// http.ErrAbortHandler; the exchange must still be recorded as incomplete.
func TestUpstreamAbortMidBodyIsRecordedIncomplete(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		conn, _, err := http.NewResponseController(w).Hijack()
		if err == nil {
			conn.Close()
		}
	}))
	defer up.Close()
	p, srv := newProxy(t, up.URL, defLimits)
	resp, err := http.Get(srv.URL + "/reserve")
	if err == nil {
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(p.Exchanges())+int(p.Dropped()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	ex := p.Exchanges()
	if len(ex) != 1 {
		t.Fatalf("aborted exchange must be recorded, got %d exchanges, %d dropped", len(ex), p.Dropped())
	}
	if ex[0].ErrorClass != "body_copy_aborted" || !ex[0].ResponseTruncated {
		t.Fatalf("want errorClass=body_copy_aborted and truncated, got %q truncated=%v", ex[0].ErrorClass, ex[0].ResponseTruncated)
	}
	// Review finding 7: raw transport errors must not reach the process log.
	if strings.Contains(logBuf.String(), "httputil") || strings.Contains(logBuf.String(), "EOF") {
		t.Fatalf("raw transport error leaked to log: %q", logBuf.String())
	}
}

var logBuf syncBuffer

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func TestMain(m *testing.M) {
	log.SetOutput(&logBuf) // ReverseProxy falls back to the std logger when ErrorLog is nil
	os.Exit(m.Run())
}

func TestNewRejectsUnsafeUpstream(t *testing.T) {
	for _, s := range []string{"ftp://x", "http://user:pw@example.test", "http://", "http://h/path?q=1"} {
		u, _ := url.Parse(s)
		if _, err := proxy.New("s", "entry", u, defLimits); err == nil {
			t.Fatalf("expected rejection for %q", s)
		}
	}
	u, _ := url.Parse("http://127.0.0.1:1")
	if _, err := proxy.New("s", "entry", u, proxy.Limits{}); err == nil {
		t.Fatalf("zero limits must be rejected")
	}
}
