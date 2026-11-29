package grpcspike

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"
)

// Seam: a real HTTP/2 (h2c) client on loopback speaking gRPC wire framing
// by hand, through (a) a recording reverse proxy and (b) a TCP frame tee.

func TestUnaryThroughProxyKeepsTrailersAndRecords(t *testing.T) {
	be := StartBackend(t)
	px := StartProxy(t, be.Addr)
	c := NewClient()

	resp, tr, err := Unary(context.Background(), c, px.Addr, EchoUnary, Req(1, 0, "ok"))
	if err != nil {
		t.Fatal(err)
	}
	if string(resp) != "echo:1" {
		t.Fatalf("resp %q", resp)
	}
	if tr.Get("Grpc-Status") != "0" || tr.Get("X-Spike-Trailer") != "t1" {
		t.Fatalf("client trailers %v", tr)
	}
	recs := px.Records()
	if len(recs) != 1 {
		t.Fatalf("records %d", len(recs))
	}
	r := recs[0]
	if r.Path != EchoUnary || r.HTTPStatus != 200 || r.Trailers.Get("Grpc-Status") != "0" || r.Trailers.Get("X-Spike-Trailer") != "t1" {
		t.Fatalf("record %+v", r)
	}
	if r.ProtoMajor != 2 {
		t.Fatalf("proxy upstream leg not HTTP/2: %d", r.ProtoMajor)
	}
	// Backend must still have seen te: trailers and content-type through the proxy.
	h := be.Headers()
	if len(h) != 1 || h[0].Get("Te") != "trailers" || h[0].Get("Content-Type") != "application/grpc" {
		t.Fatalf("backend saw %v", h)
	}
}

func TestNonOKStatusIsTrailersOnlyAndRecorded(t *testing.T) {
	be := StartBackend(t)
	px := StartProxy(t, be.Addr)
	_, tr, err := Unary(context.Background(), NewClient(), px.Addr, EchoUnary, Req(2, 0, "fail"))
	if err != nil {
		t.Fatal(err)
	}
	if tr.Get("Grpc-Status") != "3" || tr.Get("Grpc-Message") != "bad request" {
		t.Fatalf("trailers %v", tr)
	}
	r := px.Records()[0]
	if r.Trailers.Get("Grpc-Status") != "3" && r.Headers.Get("Grpc-Status") != "3" {
		t.Fatalf("record has no status: %+v", r)
	}
}

func TestDeadlineHeaderPropagatesThroughProxy(t *testing.T) {
	be := StartBackend(t)
	px := StartProxy(t, be.Addr)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, err := Unary(ctx, NewClient(), px.Addr, EchoUnary, Req(3, 0, "ok")); err != nil {
		t.Fatal(err)
	}
	got := be.Headers()[0].Get("Grpc-Timeout")
	if got == "" {
		t.Fatal("grpc-timeout header lost")
	}
	t.Logf("grpc-timeout seen by backend: %s", got)
}

func TestConcurrentCallsShareOneConnectionAndPairByStreamID(t *testing.T) {
	be := StartBackend(t)
	tee := StartTee(t, be.Addr)
	c := NewClient()
	const n = 8
	// Warm up one connection first: the stdlib h2c transport dials one TCP
	// connection per request when none is idle (observed: 8 calls -> 8 conns),
	// so sharing must be established before the concurrent burst.
	if _, _, err := Unary(context.Background(), c, tee.Addr, EchoUnary, Req(0, 0, "ok")); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Earlier calls sleep longer, so completion order is reversed.
			delay := (n - i + 1) * 40
			resp, _, err := Unary(context.Background(), c, tee.Addr, EchoUnary, Req(i, delay, "ok"))
			if err != nil {
				errs <- err
				return
			}
			if string(resp) != fmt.Sprintf("echo:%d", i) {
				errs <- fmt.Errorf("call %d got %q", i, resp)
			}
		}()
		time.Sleep(5 * time.Millisecond) // keep stream-ID allocation order == i
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	if got := tee.Connections(); got != 1 {
		t.Fatalf("expected one TCP connection for %d calls, got %d", n, got)
	}
	st := tee.Streams()
	if len(st) != n+1 { // +1 warm-up stream
		t.Fatalf("streams %d: %+v", len(st), st)
	}
	var ids []uint32
	for _, s := range st {
		if s.ID%2 != 1 {
			t.Fatalf("client stream id %d not odd", s.ID)
		}
		if !s.ClientEnd || !s.ServerEnd || s.ServerHeaderFrames < 2 {
			t.Fatalf("stream %d incomplete: %+v (want END_STREAM both ways and headers+trailers)", s.ID, s)
		}
		ids = append(ids, s.ID)
	}
	// Completion (server END_STREAM) order must be the reverse of stream-ID order,
	// proving connection-level ordering cannot pair requests and responses.
	order := tee.ServerEndOrder()[1:] // drop warm-up stream
	for i := 1; i < len(order); i++ {
		if order[i] >= order[i-1] {
			t.Fatalf("completion order not reversed: %v (ids %v)", order, ids)
		}
	}
	if !tee.PrefaceSeen() {
		t.Fatal("client preface not seen")
	}
}

func TestCancellationVisibleAsRSTStreamAndBackendContext(t *testing.T) {
	be := StartBackend(t)
	tee := StartTee(t, be.Addr)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, _, err := Unary(ctx, NewClient(), tee.Addr, EchoUnary, Req(9, 5000, "ok"))
		done <- err
	}()
	waitFor(t, 2*time.Second, func() bool { return len(be.Headers()) == 1 }) // request reached the backend
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("client err %v", err)
	}
	waitFor(t, 2*time.Second, func() bool { return be.Cancelled() == 1 })
	var rst *FrameEvent
	waitFor(t, 2*time.Second, func() bool {
		for _, f := range tee.Frames() {
			if f.Type == FrameRSTStream && f.FromClient {
				rst = &f
				return true
			}
		}
		return false
	})
	if rst.ErrCode != 8 { // CANCEL
		t.Fatalf("RST_STREAM code %d", rst.ErrCode)
	}
}

func TestBidiStreamThroughProxyOrderHalfCloseAndTrailers(t *testing.T) {
	be := StartBackend(t)
	px := StartProxy(t, be.Addr)
	st, err := OpenBidi(context.Background(), NewClient(), px.Addr, EchoBidi)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if err := st.Send([]byte(fmt.Sprintf("m%d", i))); err != nil {
			t.Fatal(err)
		}
		// Reply must arrive before the next send: proves the proxy does not buffer.
		got, err := st.RecvWithin(2 * time.Second)
		if err != nil {
			t.Fatalf("recv %d: %v", i, err)
		}
		if string(got) != fmt.Sprintf("echo:m%d", i) {
			t.Fatalf("got %q", got)
		}
	}
	st.CloseSend() // half-close
	if _, err := st.RecvWithin(2 * time.Second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF after half-close, got %v", err)
	}
	if tr := st.Trailers(); tr.Get("Grpc-Status") != "0" || tr.Get("X-Spike-Count") != "3" {
		t.Fatalf("trailers %v", tr)
	}
}

func TestFrameReaderBounds(t *testing.T) {
	// Oversize length prefix is rejected from the 5-byte prefix alone.
	huge := []byte{0, 0xff, 0xff, 0xff, 0xff}
	if _, _, err := ReadFrame(bytes.NewReader(huge), 1024); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("want ErrMessageTooLarge, got %v", err)
	}
	// Truncated body.
	trunc := EncodeFrame(false, []byte("abcdef"))[:7]
	if _, _, err := ReadFrame(bytes.NewReader(trunc), 1024); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("want ErrUnexpectedEOF, got %v", err)
	}
	// Compressed flag is surfaced, not silently decoded.
	comp, msg, err := ReadFrame(bytes.NewReader(EncodeFrame(true, []byte("x"))), 1024)
	if err != nil || !comp || string(msg) != "x" {
		t.Fatalf("comp=%v msg=%q err=%v", comp, msg, err)
	}
	// Invalid flag byte rejected.
	if _, _, err := ReadFrame(bytes.NewReader([]byte{2, 0, 0, 0, 0}), 1024); err == nil {
		t.Fatal("flag byte 2 accepted")
	}
}

// Observation only (no assertion on the count, which is a transport detail):
// records how many TCP connections an h2c burst from a cold client opens.
func TestObservationColdStartBurstConnections(t *testing.T) {
	be := StartBackend(t)
	tee := StartTee(t, be.Addr)
	c := NewClient()
	var wg sync.WaitGroup
	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := Unary(context.Background(), c, tee.Addr, EchoUnary, Req(i, 20, "ok")); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	t.Logf("OBSERVATION: 8 concurrent cold-start h2c calls opened %d TCP connection(s)", tee.Connections())
}

func waitFor(t *testing.T, d time.Duration, f func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}
