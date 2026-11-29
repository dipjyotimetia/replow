// Package sanitize is a THROWAWAY M0-CORE-SPIKE experiment that turns
// transient proxy exchanges into sanitized replow/v0.1 events and blobs
// before any durable write. It is not production code and must not be
// imported outside spikes/.
//
// Rules (spike): operation must be in policy scope, otherwise the
// exchange is excluded and counted. Only Content-Type is kept as a header.
// Query values are replaced. JSON bodies keep only allowlisted JSON
// Pointers. Truncated, non-JSON or structurally invalid bodies become
// metadata-only (or are excluded when the policy says reject).
package sanitize

import (
	"bytes"
	"encoding/json"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/policy"
	"github.com/dipjyotimetia/replow/spikes/core/proxy"
	"github.com/dipjyotimetia/replow/spikes/core/snapshot"
)

// Recording accumulates sanitized events for one capture session.
type Recording struct {
	pol         *policy.Policy
	id          string
	started     time.Time
	seq         int64
	events      []map[string]any
	blobs       [][]byte
	blobBytes   int64
	excluded    int64
	rejected    int64
	coverage    []map[string]any
	allComplete bool
}

// NewRecording starts a session bound to an already-validated policy.
func NewRecording(p *policy.Policy, recordingID string, started time.Time) *Recording {
	return &Recording{pol: p, id: recordingID, started: started.UTC(), allComplete: true}
}

// Excluded counts exchanges outside the policy's eligible scope.
func (r *Recording) Excluded() int64 { return r.excluded }

// Rejected counts in-scope exchanges refused by unknownBody=reject.
func (r *Recording) Rejected() int64 { return r.rejected }

// Add sanitizes all exchanges observed by one proxy source.
func (r *Recording) Add(exs []proxy.Exchange, dropped int64, direction string) {
	source := ""
	var observed, truncated, rejected int64
	for _, ex := range exs {
		source = ex.Source
		op := ex.Method + " " + ex.Path
		if !r.pol.AllowsOperation(ex.Source, op) {
			r.excluded++
			continue
		}
		reqEv, reqOK, reqTrunc := r.event(ex, direction, op, "request", ex.RequestHeaders, ex.RequestBody, ex.RequestTruncated)
		var respEv map[string]any
		respOK, respTrunc := true, false
		if ex.ErrorClass != "" {
			respEv = r.base(ex, direction, op, "transport_error", http.Header{})
			respEv["completeness"] = "partial"
			respEv["http"].(map[string]any)["errorClass"] = ex.ErrorClass
		} else {
			respEv, respOK, respTrunc = r.event(ex, direction, op, "response", ex.ResponseHeaders, ex.ResponseBody, ex.ResponseTruncated)
			respEv["http"].(map[string]any)["status"] = ex.Status
		}
		if !reqOK || !respOK {
			// unknownBody=reject: whole pair dropped, never stored raw. It was
			// in eligible scope, so coverage must not claim it was observed.
			rejected++
			continue
		}
		r.events = append(r.events, reqEv, respEv)
		observed++
		if reqTrunc || respTrunc || ex.RequestTruncated || ex.ResponseTruncated {
			truncated++
		}
	}
	r.rejected += rejected
	status := "complete"
	if dropped > 0 || truncated > 0 || rejected > 0 {
		status = "partial"
		r.allComplete = false
	}
	r.coverage = append(r.coverage, map[string]any{
		"source": source, "status": status, "eligible": observed + dropped + rejected, "observed": observed,
		"dropped": dropped, "truncated": truncated,
		"startedAt": r.started.Format(time.RFC3339Nano), "endedAt": time.Now().UTC().Format(time.RFC3339Nano),
	})
}

// Input returns the sanitized snapshot input.
func (r *Recording) Input() snapshot.Input {
	status := "complete"
	if !r.allComplete {
		status = "partial"
	}
	return snapshot.Input{RecordingID: r.id, PolicyDigest: r.pol.Digest, Status: status,
		Coverage: r.coverage, Events: r.events, Blobs: r.blobs}
}

func (r *Recording) base(ex proxy.Exchange, direction, op, phase string, h http.Header) map[string]any {
	r.seq++
	q := map[string]any{}
	for k, vs := range ex.Query {
		red := make([]string, len(vs))
		for i := range red {
			red[i] = "redacted"
		}
		q[k] = red
	}
	headers := map[string]any{}
	if ct := h.Values("Content-Type"); len(ct) > 0 {
		headers["content-type"] = ct
	}
	role := "entry"
	if ex.Role == "dependency" {
		role = "dependency"
	}
	httpFields := map[string]any{"headers": headers}
	if phase == "request" {
		httpFields["method"], httpFields["path"], httpFields["query"] = ex.Method, ex.Path, q
	}
	return map[string]any{
		"version": "replow/v0.1", "eventId": "evt-" + strconv.FormatInt(r.seq, 10), "source": ex.Source,
		"provider": "proxy", "protocol": "http1", "operation": op, "phase": phase, "direction": direction,
		"observationId": ex.Source + "-" + ex.PairID + "-" + phase, "observedAt": ex.ObservedAt.Format(time.RFC3339Nano),
		"clockDomain": "wall", "sequence": r.seq, "completeness": "complete", "redaction": "sanitized",
		"role": role, "pairId": ex.Source + "-" + ex.PairID, "http": httpFields,
	}
}

// event builds one request/response event. ok=false means policy rejects
// it; the third result reports truncation (capture limit or recording budget).
func (r *Recording) event(ex proxy.Exchange, direction, op, phase string, h http.Header, body []byte, trunc bool) (map[string]any, bool, bool) {
	ev := r.base(ex, direction, op, phase, h)
	if len(body) == 0 && !trunc {
		return ev, true, false
	}
	clean, reason := sanitizeBody(h.Get("Content-Type"), body, trunc, r.pol.AllowedJSONPointers)
	switch {
	case reason == "truncated":
		ev["redaction"], ev["completeness"] = "metadata_only", "partial"
		return ev, true, true
	case reason != "":
		if r.pol.UnknownBody == "reject" {
			return nil, false, false
		}
		ev["redaction"], ev["completeness"] = "metadata_only", "partial"
		return ev, true, false
	case r.blobBytes+int64(len(clean)) > r.pol.MaxRecordingBytes:
		// Recording budget exhausted: payload omitted, which is truncation
		// (CONTRACTS.md: oversize capture yields truncation, not complete).
		ev["redaction"], ev["completeness"] = "metadata_only", "partial"
		return ev, true, true
	}
	r.blobs = append(r.blobs, clean)
	r.blobBytes += int64(len(clean))
	ev["payload"] = map[string]any{"digest": snapshot.Digest(clean), "bytes": len(clean), "mediaType": "application/json"}
	return ev, true, trunc
}

// sanitizeBody returns canonical allowlisted JSON or a non-empty reason.
func sanitizeBody(contentType string, body []byte, trunc bool, allow []string) ([]byte, string) {
	if trunc {
		return nil, "truncated"
	}
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil || mt != "application/json" {
		return nil, "unknown_media_type"
	}
	if err := policy.CheckJSONObject(body); err != nil {
		return nil, "invalid_json"
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v map[string]any
	if err := dec.Decode(&v); err != nil {
		return nil, "invalid_json"
	}
	allowed := map[string]bool{}
	for _, p := range allow {
		allowed[p] = true
	}
	out, err := snapshot.Canonical(filter(v, "", allowed, allow))
	if err != nil {
		return nil, "invalid_json"
	}
	return out, ""
}

func escape(k string) string { return strings.NewReplacer("~", "~0", "/", "~1").Replace(k) }

func filter(obj map[string]any, prefix string, allowed map[string]bool, all []string) map[string]any {
	out := map[string]any{}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p := prefix + "/" + escape(k)
		if allowed[p] {
			out[k] = obj[k]
			continue
		}
		child, isObj := obj[k].(map[string]any)
		if !isObj {
			continue
		}
		for _, a := range all {
			if strings.HasPrefix(a, p+"/") {
				out[k] = filter(child, p, allowed, all)
				break
			}
		}
	}
	return out
}
