package pushspike

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type Handler struct {
	Verifier     *Verifier
	Store        Store
	Subscription string // exact expected subscription resource name
	MaxBody      int64
	AfterCommit  func() // test hook: fires after durable commit, before the ack
}

var msgIDRe = regexp.MustCompile(`^[0-9A-Za-z_-]{1,128}$`)

type pushEnvelope struct {
	Message struct {
		Data        string            `json:"data"`
		Attributes  map[string]string `json:"attributes"`
		MessageID   string            `json:"messageId"`
		PublishTime string            `json:"publishTime"`
		OrderingKey string            `json:"orderingKey"`
	} `json:"message"`
	Subscription    string `json:"subscription"`
	DeliveryAttempt int    `json:"deliveryAttempt"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	// 1. Authenticate before reading or parsing any body.
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		http.Error(w, "unauthenticated", http.StatusUnauthorized)
		return
	}
	if err := h.Verifier.Verify(tok); err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, ErrForbidden) {
			code = http.StatusForbidden
		}
		http.Error(w, "denied", code)
		return
	}
	// 2. Bounded, strict envelope decode.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.MaxBody))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "read", http.StatusBadRequest)
		}
		return
	}
	var env pushEnvelope
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&env); err != nil || dec.More() {
		http.Error(w, "bad envelope", http.StatusBadRequest)
		return
	}
	if env.Subscription != h.Subscription {
		http.Error(w, "wrong subscription", http.StatusForbidden)
		return
	}
	if !msgIDRe.MatchString(env.Message.MessageID) {
		http.Error(w, "bad message id", http.StatusBadRequest)
		return
	}
	data, err := base64.StdEncoding.DecodeString(env.Message.Data)
	if err != nil {
		http.Error(w, "bad data", http.StatusBadRequest)
		return
	}
	sum := sha256.Sum256(data)
	// 3. Durable sanitized receipt BEFORE any 2xx.
	rec := Receipt{
		LogicalKey: LogicalKey(env.Subscription, env.Message.MessageID), MessageID: env.Message.MessageID,
		Subscription: env.Subscription, OrderingKey: env.Message.OrderingKey, PublishTime: env.Message.PublishTime,
		DeliveryAttempt: env.DeliveryAttempt, DataLen: len(data), DataSHA256: "sha256:" + hex.EncodeToString(sum[:]),
	}
	if _, err := h.Store.Commit(rec); err != nil {
		http.Error(w, "not durable", http.StatusInternalServerError) // non-2xx => redelivery
		return
	}
	if h.AfterCommit != nil {
		h.AfterCommit()
	}
	w.WriteHeader(http.StatusNoContent)
}
