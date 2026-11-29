// Package cloudrunspike is a DISPOSABLE feasibility spike for the SPEC-17
// "ingress proxy owns $PORT, app on a different localhost port" shape.
// It runs on loopback only and proves nothing about real Cloud Run.
package cloudrunspike

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"sync"
)

type Config struct {
	BindHost    string // "0.0.0.0" in a real container; tests use 127.0.0.1
	Port        string // from $PORT, injected by the platform
	AppAddr     string // loopback host:port of the app container
	UpstreamH2C bool   // h2c prior knowledge to the app (needed for gRPC)
}

// ConfigFromEnv validates the container-contract wiring before any listener starts.
func ConfigFromEnv(bindHost, appAddr string) (Config, error) {
	port := os.Getenv("PORT")
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q", port)
	}
	host, aport, err := net.SplitHostPort(appAddr)
	if err != nil {
		return Config{}, err
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return Config{}, errors.New("app address must be loopback")
	}
	if aport == port {
		return Config{}, errors.New("app must not listen on the ingress $PORT")
	}
	return Config{BindHost: bindHost, Port: port, AppAddr: appAddr, UpstreamH2C: true}, nil
}

// Entry is the in-memory form of a recorded exchange: no query, no credential
// headers, no body. Path and Content-Type are stored as received (NOT sanitized;
// path components may be sensitive, CONTRACTS section 3). Nothing here is durable.
type Entry struct {
	Method        string
	Path          string
	Status        int
	ContentType   string
	ReqBodyLen    int
	ReqBodySHA256 string
}

type Coverage struct {
	Entries int
	Gaps    int
}

func (c Coverage) Complete() bool { return c.Gaps == 0 }

type Recorder struct {
	mu      sync.Mutex
	entries []Entry
	gaps    int
	fail    int
}

func NewRecorder() *Recorder { return &Recorder{} }

func (r *Recorder) FailNext(n int) { r.mu.Lock(); r.fail = n; r.mu.Unlock() }

func (r *Recorder) Record(e Entry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fail > 0 { // stands in for a failed durable object-store commit
		r.fail--
		r.gaps++
		return
	}
	r.entries = append(r.entries, e)
}

func (r *Recorder) Entries() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Entry(nil), r.entries...)
}

func (r *Recorder) Coverage() Coverage {
	r.mu.Lock()
	defer r.mu.Unlock()
	return Coverage{Entries: len(r.entries), Gaps: r.gaps}
}

type Ingress struct {
	cfg Config
	rec *Recorder
	rp  *httputil.ReverseProxy
}

func NewIngress(cfg Config, rec *Recorder) (*Ingress, error) {
	u := &url.URL{Scheme: "http", Host: cfg.AppAddr}
	tp := new(http.Protocols)
	if cfg.UpstreamH2C {
		tp.SetUnencryptedHTTP2(true)
	} else {
		tp.SetHTTP1(true)
	}
	rp := &httputil.ReverseProxy{
		Rewrite:       func(pr *httputil.ProxyRequest) { pr.SetURL(u) },
		Transport:     &http.Transport{Protocols: tp},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, "app not ready", http.StatusServiceUnavailable) // no raw error text
		},
	}
	return &Ingress{cfg: cfg, rec: rec, rp: rp}, nil
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(c int) { s.status = c; s.ResponseWriter.WriteHeader(c) }
func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = 200
	}
	return s.ResponseWriter.Write(b)
}
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter } // keeps Flush working

type countBody struct {
	io.ReadCloser
	h hash.Hash
	n int
}

func (c *countBody) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.h.Write(p[:n])
	c.n += n
	return n, err
}

func (i *Ingress) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cb := &countBody{ReadCloser: r.Body, h: sha256.New()}
	r.Body = cb
	sw := &statusWriter{ResponseWriter: w}
	i.rp.ServeHTTP(sw, r)
	if sw.status == 0 {
		sw.status = 200
	}
	i.rec.Record(Entry{Method: r.Method, Path: r.URL.Path, Status: sw.status,
		ContentType: r.Header.Get("Content-Type"), ReqBodyLen: cb.n, ReqBodySHA256: "sha256:" + hex.EncodeToString(cb.h.Sum(nil))})
}

// Start binds BindHost:Port and serves HTTP/1.1 and h2c.
func (i *Ingress) Start() (addr string, stop func(), err error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(i.cfg.BindHost, i.cfg.Port))
	if err != nil {
		return "", nil, err
	}
	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	srv := &http.Server{Handler: i, Protocols: p}
	go srv.Serve(ln)
	return ln.Addr().String(), func() { srv.Close() }, nil
}
