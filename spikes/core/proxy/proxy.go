// Package proxy is a THROWAWAY M0-CORE-SPIKE experiment: an explicit,
// bounded HTTP/1.1 reverse proxy with a passive capture tee. It is not
// production code and must not be imported outside spikes/.
//
// Captured exchanges are transient in-memory buffers. They exclude
// credentials and hop-by-hop headers, but bodies are NOT yet sanitized;
// callers must sanitize before any durable output.
package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Limits are explicit capture bounds; all must be positive.
type Limits struct {
	MaxBodyBytes    int64
	MaxExchanges    int64
	UpstreamTimeout time.Duration
}

// Exchange is one observed request/response pair (transient, unsanitized body).
type Exchange struct {
	PairID, Source, Role string
	Sequence             int64
	ObservedAt           time.Time
	Method, Path         string // Path is the escaped path as received
	Query                url.Values
	RequestHeaders       http.Header
	RequestBody          []byte
	RequestBodyBytes     int64
	RequestTruncated     bool
	Status               int // 0 when no upstream response was observed
	ResponseHeaders      http.Header
	ResponseBody         []byte
	ResponseBodyBytes    int64
	ResponseTruncated    bool
	ErrorClass           string // e.g. upstream_timeout; never a raw error string
}

// String renders the exchange for diagnostics/canary scans.
func (e Exchange) String() string {
	type plain Exchange // drop the String method to avoid recursion
	return fmt.Sprintf("%+v", plain(e))
}

// Proxy forwards to exactly one configured upstream.
type Proxy struct {
	source, role string
	lim          Limits
	rp           *httputil.ReverseProxy
	seq          atomic.Int64
	dropped      atomic.Int64
	mu           sync.Mutex
	exchanges    []Exchange
}

type ctxKey struct{}

type state struct{ errClass string }

// New validates the upstream (http only, host required, no userinfo,
// no path/query) and limits, then builds the proxy.
func New(source, role string, upstream *url.URL, lim Limits) (*Proxy, error) {
	if upstream == nil || upstream.Scheme != "http" || upstream.Host == "" || upstream.User != nil ||
		(upstream.Path != "" && upstream.Path != "/") || upstream.RawQuery != "" || upstream.Fragment != "" {
		return nil, errors.New("INVALID_CONFIG: upstream must be http://host[:port] without userinfo, path or query")
	}
	if lim.MaxBodyBytes <= 0 || lim.MaxExchanges <= 0 || lim.UpstreamTimeout <= 0 {
		return nil, errors.New("INVALID_CONFIG: limits must be positive")
	}
	target := &url.URL{Scheme: upstream.Scheme, Host: upstream.Host}
	p := &Proxy{source: source, role: role, lim: lim}
	p.rp = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) { r.SetURL(target) },
		Transport: &http.Transport{
			Proxy:                 nil, // never honour HTTP(S)_PROXY from the environment
			DialContext:           (&net.Dialer{Timeout: lim.UpstreamTimeout}).DialContext,
			ResponseHeaderTimeout: lim.UpstreamTimeout,
			DisableCompression:    true, // do not alter Accept-Encoding / bytes
			MaxIdleConnsPerHost:   16,
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if st, ok := r.Context().Value(ctxKey{}).(*state); ok {
				st.errClass = classify(err)
			}
			w.WriteHeader(http.StatusBadGateway)
		},
		// Raw transport errors may carry hosts or payload fragments; never
		// let them reach stderr. Failures surface only as ErrorClass.
		ErrorLog: log.New(io.Discard, "", 0),
	}
	return p, nil
}

func classify(err error) string {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return "upstream_timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "client_cancelled"
	}
	return "upstream_unreachable"
}

// Exchanges returns a copy of captured exchanges.
func (p *Proxy) Exchanges() []Exchange {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Exchange(nil), p.exchanges...)
}

// Dropped counts exchanges passed through but not captured (cap reached).
func (p *Proxy) Dropped() int64 { return p.dropped.Load() }

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	seq := p.seq.Add(1)
	if seq > p.lim.MaxExchanges {
		p.dropped.Add(1)
		p.rp.ServeHTTP(w, r)
		return
	}
	st := &state{}
	r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, st))
	ex := Exchange{
		PairID: "pair-" + strconv.FormatInt(seq, 10), Source: p.source, Role: p.role, Sequence: seq,
		ObservedAt: time.Now().UTC(), Method: r.Method, Path: r.URL.EscapedPath(),
		Query: r.URL.Query(), RequestHeaders: safeHeaders(r.Header),
	}
	reqCap := &capBuf{max: p.lim.MaxBodyBytes}
	if r.Body != nil && r.Body != http.NoBody {
		r.Body = &teeBody{rc: r.Body, cap: reqCap}
	}
	rw := &capWriter{ResponseWriter: w, cap: &capBuf{max: p.lim.MaxBodyBytes}}
	// Record on every exit path. ReverseProxy panics with http.ErrAbortHandler
	// when the body copy fails mid-stream; record the exchange as incomplete,
	// then re-panic so net/http still aborts the client connection.
	defer func() {
		rec := recover()
		ex.RequestBody, ex.RequestBodyBytes, ex.RequestTruncated = reqCap.snapshot()
		switch {
		case st.errClass != "":
			ex.ErrorClass = st.errClass // transport failure facet; no fabricated response
		default:
			ex.Status = rw.status
			ex.ResponseHeaders = rw.hdr
			ex.ResponseBody, ex.ResponseBodyBytes, ex.ResponseTruncated = rw.cap.snapshot()
			if rec != nil {
				// Observed bytes are incomplete whatever the declared length.
				ex.ErrorClass, ex.ResponseTruncated = "body_copy_aborted", true
			}
		}
		p.mu.Lock()
		p.exchanges = append(p.exchanges, ex)
		p.mu.Unlock()
		if rec != nil {
			panic(rec)
		}
	}()
	p.rp.ServeHTTP(rw, r)
}

var hopByHop = []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate",
	"Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade"}
var sensitive = []string{"Authorization", "Cookie", "Set-Cookie"}

// safeHeaders drops hop-by-hop, Connection-nominated and credential headers.
func safeHeaders(h http.Header) http.Header {
	out := h.Clone()
	for _, v := range h.Values("Connection") {
		for _, f := range strings.Split(v, ",") {
			if f = strings.TrimSpace(f); f != "" {
				out.Del(f)
			}
		}
	}
	for _, k := range append(hopByHop, sensitive...) {
		out.Del(k)
	}
	return out
}

// capBuf keeps the first max bytes and counts all bytes. It is locked
// because the transport may still read the request body from its own
// goroutine after the response has been delivered.
type capBuf struct {
	mu  sync.Mutex
	max int64
	n   int64
	buf []byte
}

func (c *capBuf) snapshot() ([]byte, int64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.buf...), c.n, c.n > int64(len(c.buf))
}

func (c *capBuf) add(b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if room := c.max - int64(len(c.buf)); room > 0 {
		if int64(len(b)) < room {
			room = int64(len(b))
		}
		c.buf = append(c.buf, b[:room]...)
	}
	c.n += int64(len(b))
}

type teeBody struct {
	rc  io.ReadCloser
	cap *capBuf
}

func (t *teeBody) Read(b []byte) (int, error) {
	n, err := t.rc.Read(b)
	t.cap.add(b[:n])
	return n, err
}

func (t *teeBody) Close() error { return t.rc.Close() }

type capWriter struct {
	http.ResponseWriter
	cap    *capBuf
	status int
	hdr    http.Header
}

func (c *capWriter) WriteHeader(code int) {
	if c.status == 0 {
		c.status = code
		c.hdr = safeHeaders(c.ResponseWriter.Header())
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *capWriter) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.WriteHeader(http.StatusOK)
	}
	n, err := c.ResponseWriter.Write(b)
	c.cap.add(b[:n])
	return n, err
}

// Unwrap lets http.ResponseController reach Flush on the real writer.
func (c *capWriter) Unwrap() http.ResponseWriter { return c.ResponseWriter }
