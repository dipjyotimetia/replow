package grpcspike

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"sort"
	"sync"
	"testing"
)

type FrameType byte

const (
	FrameData         FrameType = 0
	FrameHeaders      FrameType = 1
	FramePriority     FrameType = 2
	FrameRSTStream    FrameType = 3
	FrameSettings     FrameType = 4
	FramePing         FrameType = 6
	FrameGoAway       FrameType = 7
	FrameWindowUpdate FrameType = 8
)

const (
	flagEndStream byte = 0x1
	h2Preface          = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
	maxFrameLen        = 1 << 20 // bound for the spike parser
)

type FrameEvent struct {
	FromClient bool
	Type       FrameType
	Flags      byte
	StreamID   uint32
	Len        int
	ErrCode    uint32 // RST_STREAM / GOAWAY only
}

type StreamInfo struct {
	ID                 uint32
	ClientEnd          bool
	ServerEnd          bool
	ServerHeaderFrames int
}

// Tee is a transparent TCP relay that parses HTTP/2 frame headers in both
// directions. It cannot decode header blocks (HPACK) with the stdlib alone.
type Tee struct {
	Addr    string
	mu      sync.Mutex
	conns   int
	preface bool
	frames  []FrameEvent
	perr    error
	open    []net.Conn
}

func (t *Tee) Connections() int  { t.mu.Lock(); defer t.mu.Unlock(); return t.conns }
func (t *Tee) PrefaceSeen() bool { t.mu.Lock(); defer t.mu.Unlock(); return t.preface }
func (t *Tee) ParseError() error { t.mu.Lock(); defer t.mu.Unlock(); return t.perr }
func (t *Tee) Frames() []FrameEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]FrameEvent(nil), t.frames...)
}

func (t *Tee) Streams() []StreamInfo {
	m := map[uint32]*StreamInfo{}
	for _, f := range t.Frames() {
		if f.StreamID == 0 {
			continue
		}
		s := m[f.StreamID]
		if s == nil {
			s = &StreamInfo{ID: f.StreamID}
			m[f.StreamID] = s
		}
		end := f.Flags&flagEndStream != 0 && (f.Type == FrameData || f.Type == FrameHeaders)
		if f.FromClient {
			s.ClientEnd = s.ClientEnd || end
		} else {
			s.ServerEnd = s.ServerEnd || end
			if f.Type == FrameHeaders {
				s.ServerHeaderFrames++
			}
		}
	}
	var out []StreamInfo
	for _, s := range m {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ServerEndOrder lists stream IDs in the order the server ended them.
func (t *Tee) ServerEndOrder() []uint32 {
	var o []uint32
	for _, f := range t.Frames() {
		if !f.FromClient && f.Flags&flagEndStream != 0 && (f.Type == FrameData || f.Type == FrameHeaders) && f.StreamID != 0 {
			o = append(o, f.StreamID)
		}
	}
	return o
}

func StartTee(t testing.TB, upstream string) *Tee {
	tee := &Tee{}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tee.Addr = ln.Addr().String()
	t.Cleanup(func() {
		ln.Close()
		tee.mu.Lock()
		defer tee.mu.Unlock()
		for _, c := range tee.open {
			c.Close()
		}
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			tee.mu.Lock()
			tee.conns++
			tee.mu.Unlock()
			up, err := net.Dial("tcp", upstream)
			if err != nil {
				c.Close()
				continue
			}
			tee.mu.Lock()
			tee.open = append(tee.open, c, up)
			tee.mu.Unlock()
			go tee.pump(c, up, true)
			go tee.pump(up, c, false)
		}
	}()
	return tee
}

func (t *Tee) pump(src, dst net.Conn, fromClient bool) {
	var buf bytes.Buffer
	prefaceDone := !fromClient
	tmp := make([]byte, 32<<10)
	for {
		n, err := src.Read(tmp)
		if n > 0 {
			dst.Write(tmp[:n]) // relay first, observe second: never alters bytes
			buf.Write(tmp[:n])
			prefaceDone = t.parse(&buf, fromClient, prefaceDone)
		}
		if err != nil {
			if tc, ok := dst.(*net.TCPConn); ok {
				tc.CloseWrite()
			}
			return
		}
	}
}

func (t *Tee) parse(buf *bytes.Buffer, fromClient, prefaceDone bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !prefaceDone {
		if buf.Len() < len(h2Preface) {
			return false
		}
		if string(buf.Next(len(h2Preface))) == h2Preface {
			t.preface = true
		} else {
			t.perr = io.ErrUnexpectedEOF
		}
	}
	for buf.Len() >= 9 {
		h := buf.Bytes()[:9]
		length := int(h[0])<<16 | int(h[1])<<8 | int(h[2])
		if length > maxFrameLen {
			t.perr = io.ErrShortBuffer
			buf.Reset()
			return true
		}
		if buf.Len() < 9+length {
			return true
		}
		f := FrameEvent{FromClient: fromClient, Type: FrameType(h[3]), Flags: h[4],
			StreamID: binary.BigEndian.Uint32(h[5:9]) & 0x7fffffff, Len: length}
		payload := buf.Bytes()[9 : 9+length]
		switch f.Type {
		case FrameRSTStream:
			if length == 4 {
				f.ErrCode = binary.BigEndian.Uint32(payload)
			}
		case FrameGoAway:
			if length >= 8 {
				f.ErrCode = binary.BigEndian.Uint32(payload[4:8])
			}
		}
		t.frames = append(t.frames, f)
		buf.Next(9 + length)
	}
	return true
}
