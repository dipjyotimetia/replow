package grpcspike

import (
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"testing"
)

// Record is what a recording explicit proxy can observe through net/http.
// Note: net/http does not expose the HTTP/2 stream ID, so pairing here is
// implicit (one handler invocation per stream), not a recorded fact.
type Record struct {
	Path       string
	HTTPStatus int
	ProtoMajor int // upstream leg
	Headers    http.Header
	Trailers   http.Header
}

type Proxy struct {
	Addr string
	mu   sync.Mutex
	recs []Record
}

func (p *Proxy) Records() []Record {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Record(nil), p.recs...)
}

type trailerBody struct {
	io.ReadCloser
	res  *http.Response
	done func(http.Header)
	once sync.Once
}

func (b *trailerBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err == io.EOF {
		b.once.Do(func() { b.done(b.res.Trailer.Clone()) }) // trailers valid only after EOF
	}
	return n, err
}

// StartProxy starts an h2c reverse proxy with upstream h2c, streaming flush.
func StartProxy(t testing.TB, upstream string) *Proxy {
	p := &Proxy{}
	u := &url.URL{Scheme: "http", Host: upstream}
	tp := new(http.Protocols)
	tp.SetUnencryptedHTTP2(true)
	rp := &httputil.ReverseProxy{
		Rewrite:       func(pr *httputil.ProxyRequest) { pr.SetURL(u) },
		Transport:     &http.Transport{Protocols: tp},
		FlushInterval: -1,
		ModifyResponse: func(res *http.Response) error {
			rec := Record{Path: res.Request.URL.Path, HTTPStatus: res.StatusCode, ProtoMajor: res.ProtoMajor, Headers: res.Header.Clone()}
			res.Body = &trailerBody{ReadCloser: res.Body, res: res, done: func(tr http.Header) {
				rec.Trailers = tr
				p.mu.Lock()
				p.recs = append(p.recs, rec)
				p.mu.Unlock()
			}}
			return nil
		},
	}
	p.Addr = serve(t, rp)
	return p
}
