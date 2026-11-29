package grpcspike

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Backend is a minimal h2c gRPC-framing server (hand written, no grpc-go).
type Backend struct {
	Addr      string
	mu        sync.Mutex
	headers   []http.Header
	cancelled syncCounter
}

func (b *Backend) Headers() []http.Header {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]http.Header(nil), b.headers...)
}

func (b *Backend) Cancelled() int { return b.cancelled.get() }

func h2cServer(h http.Handler) *http.Server {
	p := new(http.Protocols)
	p.SetUnencryptedHTTP2(true)
	return &http.Server{Handler: h, Protocols: p}
}

func serve(t testing.TB, h http.Handler) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0") // loopback only
	if err != nil {
		t.Fatal(err)
	}
	srv := h2cServer(h)
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return ln.Addr().String()
}

func parseReq(m []byte) (id, delay int, mode string) {
	for _, kv := range strings.Split(string(m), ";") {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "id":
			id, _ = strconv.Atoi(v)
		case "delay":
			delay, _ = strconv.Atoi(v)
		case "mode":
			mode = v
		}
	}
	return
}

func StartBackend(t testing.TB) *Backend {
	b := &Backend{}
	mux := http.NewServeMux()
	mux.HandleFunc(EchoUnary, func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		b.headers = append(b.headers, r.Header.Clone())
		b.mu.Unlock()
		_, m, err := ReadFrame(r.Body, maxMsg)
		if err != nil {
			w.Header().Set("Grpc-Status", "13")
			return
		}
		id, delay, mode := parseReq(m)
		select {
		case <-time.After(time.Duration(delay) * time.Millisecond):
		case <-r.Context().Done():
			b.cancelled.inc()
			return
		}
		w.Header().Set("Content-Type", "application/grpc")
		if mode == "fail" { // trailers-only error response
			w.Header().Set("Grpc-Status", "3")
			w.Header().Set("Grpc-Message", "bad request")
			return
		}
		w.Header().Set("Trailer", "Grpc-Status, X-Spike-Trailer")
		w.Write(EncodeFrame(false, []byte(fmt.Sprintf("echo:%d", id))))
		w.Header().Set("Grpc-Status", "0")
		w.Header().Set("X-Spike-Trailer", fmt.Sprintf("t%d", id))
	})
	mux.HandleFunc(EchoBidi, func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, X-Spike-Count")
		w.WriteHeader(200)
		rc.Flush()
		n := 0
		for {
			_, m, err := ReadFrame(r.Body, maxMsg)
			if err == io.EOF { // client half-closed
				w.Header().Set("Grpc-Status", "0")
				w.Header().Set("X-Spike-Count", strconv.Itoa(n))
				return
			}
			if err != nil {
				return
			}
			n++
			w.Write(EncodeFrame(false, append([]byte("echo:"), m...)))
			rc.Flush()
		}
	})
	b.Addr = serve(t, mux)
	return b
}
