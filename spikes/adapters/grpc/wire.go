// Package grpcspike is a DISPOSABLE feasibility spike for SPEC-08 (gRPC / HTTP/2).
// It speaks gRPC wire framing by hand over stdlib h2c on loopback. It is not
// product code and proves nothing about grpc-go interoperability.
package grpcspike

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	EchoUnary = "/spike.Echo/Unary"
	EchoBidi  = "/spike.Echo/Bidi"

	maxMsg = 1 << 20
)

var ErrMessageTooLarge = errors.New("grpc message exceeds configured maximum")

// EncodeFrame builds the 5-byte gRPC length-prefixed message framing.
func EncodeFrame(compressed bool, msg []byte) []byte {
	b := make([]byte, 5, 5+len(msg))
	if compressed {
		b[0] = 1
	}
	binary.BigEndian.PutUint32(b[1:], uint32(len(msg)))
	return append(b, msg...)
}

// ReadFrame reads one message. The declared length is checked against max
// before any body allocation. io.EOF only if no byte was read.
func ReadFrame(r io.Reader, max int) (compressed bool, msg []byte, err error) {
	var p [5]byte
	if _, err = io.ReadFull(r, p[:]); err != nil {
		return false, nil, err
	}
	if p[0] > 1 {
		return false, nil, fmt.Errorf("invalid compressed-flag byte %d", p[0])
	}
	n := binary.BigEndian.Uint32(p[1:])
	if int64(n) > int64(max) {
		return false, nil, ErrMessageTooLarge
	}
	msg = make([]byte, n)
	if _, err = io.ReadFull(r, msg); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return false, nil, err
	}
	return p[0] == 1, msg, nil
}

// Req builds the spike's request message: id, handler delay in ms, mode ok|fail.
func Req(id, delayMs int, mode string) []byte {
	return []byte(fmt.Sprintf("id=%d;delay=%d;mode=%s", id, delayMs, mode))
}

// NewClient returns an HTTP/2 prior-knowledge (h2c) client.
func NewClient() *http.Client {
	p := new(http.Protocols)
	p.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: &http.Transport{Protocols: p}}
}

func newReq(ctx context.Context, addr, method string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+method, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("Te", "trailers")
	if dl, ok := ctx.Deadline(); ok {
		ms := time.Until(dl).Milliseconds()
		if ms < 1 {
			ms = 1
		}
		req.Header.Set("Grpc-Timeout", strconv.FormatInt(ms, 10)+"m")
	}
	return req, nil
}

// Unary performs one unary call. Returned trailers merge real trailers with
// a trailers-only response's header block (grpc-status in headers).
func Unary(ctx context.Context, c *http.Client, addr, method string, req []byte) ([]byte, http.Header, error) {
	hr, err := newReq(ctx, addr, method, bytes.NewReader(EncodeFrame(false, req)))
	if err != nil {
		return nil, nil, err
	}
	resp, err := c.Do(hr)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	_, msg, rerr := ReadFrame(resp.Body, maxMsg)
	if rerr != nil && rerr != io.EOF {
		return nil, nil, rerr
	}
	if _, err := io.Copy(io.Discard, resp.Body); err != nil { // trailers arrive after EOF
		return nil, nil, err
	}
	tr := http.Header{}
	if resp.Header.Get("Grpc-Status") != "" { // trailers-only
		for k, v := range resp.Header {
			tr[k] = v
		}
	}
	for k, v := range resp.Trailer {
		tr[k] = v
	}
	return msg, tr, nil
}

// BidiStream is a client for one bidirectional streaming call.
type BidiStream struct {
	pw    io.WriteCloser
	respC chan *http.Response
	errC  chan error
	resp  *http.Response
}

func OpenBidi(ctx context.Context, c *http.Client, addr, method string) (*BidiStream, error) {
	pr, pw := io.Pipe()
	hr, err := newReq(ctx, addr, method, pr)
	if err != nil {
		return nil, err
	}
	s := &BidiStream{pw: pw, respC: make(chan *http.Response, 1), errC: make(chan error, 1)}
	go func() {
		resp, err := c.Do(hr)
		if err != nil {
			s.errC <- err
			return
		}
		s.respC <- resp
	}()
	return s, nil
}

func (s *BidiStream) Send(msg []byte) error {
	_, err := s.pw.Write(EncodeFrame(false, msg))
	return err
}

// CloseSend half-closes the client side (END_STREAM on the request).
func (s *BidiStream) CloseSend() { _ = s.pw.Close() }

func (s *BidiStream) RecvWithin(d time.Duration) ([]byte, error) {
	if s.resp == nil {
		select {
		case s.resp = <-s.respC:
		case err := <-s.errC:
			return nil, err
		case <-time.After(d):
			return nil, errors.New("timeout waiting for response headers")
		}
	}
	type res struct {
		m   []byte
		err error
	}
	ch := make(chan res, 1)
	go func() {
		_, m, err := ReadFrame(s.resp.Body, maxMsg)
		ch <- res{m, err}
	}()
	select {
	case r := <-ch:
		return r.m, r.err
	case <-time.After(d):
		return nil, errors.New("timeout waiting for message")
	}
}

// Trailers is valid after Recv has returned io.EOF.
func (s *BidiStream) Trailers() http.Header { return s.resp.Trailer }

// shared small helper
type syncCounter struct {
	mu sync.Mutex
	n  int
}

func (c *syncCounter) inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }
func (c *syncCounter) get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
