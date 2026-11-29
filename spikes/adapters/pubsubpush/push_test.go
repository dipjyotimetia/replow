package pushspike

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Seam: a real HTTP client POSTing Pub/Sub-push-shaped requests (synthetic) to
// the handler over loopback. Keys are generated in memory and never persisted.

const (
	testIssuer = "https://issuer.example.test"
	testAud    = "https://recorder.example.test/push"
	testSA     = "pusher@test-project.iam.example.test"
	testSub    = "projects/test-project/subscriptions/recorder-sub"
	canary     = "CANARY-SECRET-7f3a91"
)

type env struct {
	key   *rsa.PrivateKey
	other *rsa.PrivateKey
	dir   string
	store *FileStore
	srv   *httptest.Server
	hook  *hooks
}

type hooks struct {
	failCommit  bool
	abortOnceAC bool
}

func setup(t *testing.T) *env {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	o, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	e := &env{key: k, other: o, dir: dir, store: NewFileStore(dir), hook: &hooks{}}
	v := &Verifier{
		Issuer: testIssuer, Audience: testAud,
		AllowedEmails: map[string]bool{testSA: true},
		Keys:          map[string]*rsa.PublicKey{"kid1": &k.PublicKey},
		Now:           time.Now,
	}
	h := &Handler{
		Verifier: v, Store: &faultStore{inner: e.store, h: e.hook},
		Subscription: testSub, MaxBody: 64 << 10,
		AfterCommit: func() {
			if e.hook.abortOnceAC {
				e.hook.abortOnceAC = false
				panic(http.ErrAbortHandler) // simulate crash after durable receipt, before 2xx
			}
		},
	}
	e.srv = httptest.NewServer(h)
	t.Cleanup(e.srv.Close)
	return e
}

type faultStore struct {
	inner *FileStore
	h     *hooks
}

func (f *faultStore) Commit(r Receipt) (bool, error) {
	if f.h.failCommit {
		return false, errors.New("disk full")
	}
	return f.inner.Commit(r)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func mint(t *testing.T, key *rsa.PrivateKey, alg, kid string, claims map[string]any) string {
	t.Helper()
	hdr, _ := json.Marshal(map[string]string{"alg": alg, "kid": kid, "typ": "JWT"})
	pl, _ := json.Marshal(claims)
	signing := b64(hdr) + "." + b64(pl)
	switch alg {
	case "none":
		return signing + "."
	case "HS256": // algorithm-confusion attempt: HMAC keyed with the public key bytes
		der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
		m := hmac.New(sha256.New, der)
		m.Write([]byte(signing))
		return signing + "." + b64(m.Sum(nil))
	}
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, 5 /* crypto.SHA256 */, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + b64(sig)
}

func goodClaims() map[string]any {
	now := time.Now()
	return map[string]any{"iss": testIssuer, "aud": testAud, "email": testSA, "email_verified": true,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
}

func envelope(msgID string, attempt int, data string) []byte {
	b, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"data": base64.StdEncoding.EncodeToString([]byte(data)), "messageId": msgID,
			"publishTime": "2026-11-29T00:00:00Z", "orderingKey": "k1",
			"attributes": map[string]string{"kind": "synthetic"},
		},
		"subscription": testSub, "deliveryAttempt": attempt,
	})
	return b
}

func post(t *testing.T, e *env, token string, body []byte) (int, error) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, e.srv.URL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func fileCount(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	filepath.WalkDir(dir, func(_ string, d os.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func TestValidPushIsAckedOnlyAfterDurableSanitizedReceipt(t *testing.T) {
	e := setup(t)
	tok := mint(t, e.key, "RS256", "kid1", goodClaims())
	code, err := post(t, e, tok, envelope("m-1", 1, canary))
	if err != nil || code != 204 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	if got := e.store.LogicalCount(); got != 1 {
		t.Fatalf("logical %d", got)
	}
	// Payload canary must not be persisted anywhere.
	filepath.WalkDir(e.dir, func(p string, d os.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), canary) || strings.Contains(string(b), b64([]byte(canary))) {
				t.Errorf("canary persisted in %s", p)
			}
		}
		return nil
	})
}

func TestRejectedBeforePersistence(t *testing.T) {
	e := setup(t)
	with := func(mod func(map[string]any)) map[string]any {
		c := goodClaims()
		mod(c)
		return c
	}
	cases := []struct {
		name string
		tok  string
		body []byte
		want int
	}{
		{"no token", "", envelope("a", 1, "x"), 401},
		{"wrong audience", mint(t, e.key, "RS256", "kid1", with(func(c map[string]any) { c["aud"] = "https://other.example.test" })), envelope("a", 1, "x"), 401},
		{"wrong issuer", mint(t, e.key, "RS256", "kid1", with(func(c map[string]any) { c["iss"] = "https://evil.example.test" })), envelope("a", 1, "x"), 401},
		{"wrong service identity", mint(t, e.key, "RS256", "kid1", with(func(c map[string]any) { c["email"] = "other@test-project.iam.example.test" })), envelope("a", 1, "x"), 403},
		{"unverified email", mint(t, e.key, "RS256", "kid1", with(func(c map[string]any) { c["email_verified"] = false })), envelope("a", 1, "x"), 403},
		{"expired", mint(t, e.key, "RS256", "kid1", with(func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() })), envelope("a", 1, "x"), 401},
		{"alg none", mint(t, e.key, "none", "kid1", goodClaims()), envelope("a", 1, "x"), 401},
		{"alg HS256 confusion", mint(t, e.key, "HS256", "kid1", goodClaims()), envelope("a", 1, "x"), 401},
		{"forged signature", mint(t, e.other, "RS256", "kid1", goodClaims()), envelope("a", 1, "x"), 401},
		{"unknown kid", mint(t, e.key, "RS256", "kid-unknown", goodClaims()), envelope("a", 1, "x"), 401},
		// Valid identity, bad envelope:
		{"malformed json", mint(t, e.key, "RS256", "kid1", goodClaims()), []byte("{not json"), 400},
		{"unknown field", mint(t, e.key, "RS256", "kid1", goodClaims()), []byte(`{"message":{"data":"","messageId":"1"},"subscription":"` + testSub + `","evil":1}`), 400},
		{"wrong subscription/project", mint(t, e.key, "RS256", "kid1", goodClaims()), bytes.ReplaceAll(envelope("a", 1, "x"), []byte("test-project"), []byte("other-project")), 403},
		{"missing messageId", mint(t, e.key, "RS256", "kid1", goodClaims()), []byte(`{"message":{"data":""},"subscription":"` + testSub + `"}`), 400},
		{"oversize body", mint(t, e.key, "RS256", "kid1", goodClaims()), bytes.Repeat([]byte("a"), 65<<10), 413},
	}
	for _, c := range cases {
		code, err := post(t, e, c.tok, c.body)
		if err != nil || code != c.want {
			t.Errorf("%s: code=%d err=%v want %d", c.name, code, err, c.want)
		}
	}
	if n := fileCount(t, e.dir); n != 0 {
		t.Fatalf("%d files persisted by rejected requests", n)
	}
}

func TestStoreFailureIsNotAckedAndRetrySucceeds(t *testing.T) {
	e := setup(t)
	tok := mint(t, e.key, "RS256", "kid1", goodClaims())
	e.hook.failCommit = true
	code, _ := post(t, e, tok, envelope("m-2", 1, "x"))
	if code != 500 {
		t.Fatalf("durable write failed but code=%d (must be non-2xx so the broker redelivers)", code)
	}
	if e.store.LogicalCount() != 0 {
		t.Fatal("logical record visible after failed commit")
	}
	e.hook.failCommit = false
	if code, _ := post(t, e, tok, envelope("m-2", 2, "x")); code != 204 {
		t.Fatalf("retry code=%d", code)
	}
	if e.store.LogicalCount() != 1 {
		t.Fatal("expected one logical record")
	}
}

func TestDuplicateDeliveryOneLogicalManyObservations(t *testing.T) {
	e := setup(t)
	tok := mint(t, e.key, "RS256", "kid1", goodClaims())
	for attempt := 1; attempt <= 3; attempt++ {
		if code, _ := post(t, e, tok, envelope("m-3", attempt, "x")); code != 204 {
			t.Fatalf("attempt %d code=%d", attempt, code)
		}
	}
	if e.store.LogicalCount() != 1 || e.store.ObservationCount() != 3 {
		t.Fatalf("logical=%d observations=%d", e.store.LogicalCount(), e.store.ObservationCount())
	}
	// Different message id is a different logical record.
	post(t, e, tok, envelope("m-4", 1, "x"))
	if e.store.LogicalCount() != 2 {
		t.Fatalf("logical=%d", e.store.LogicalCount())
	}
}

func TestCrashAfterDurableReceiptBeforeAckRedeliversWithoutDoubleRecord(t *testing.T) {
	e := setup(t)
	tok := mint(t, e.key, "RS256", "kid1", goodClaims())
	e.hook.abortOnceAC = true
	if _, err := post(t, e, tok, envelope("m-5", 1, "x")); err == nil {
		t.Fatal("client should observe a transport failure when the handler dies before replying")
	}
	// Receipt exists even though the sender never got a 2xx: redelivery is expected.
	if e.store.LogicalCount() != 1 {
		t.Fatalf("logical=%d (receipt must be durable before ack)", e.store.LogicalCount())
	}
	if code, _ := post(t, e, tok, envelope("m-5", 2, "x")); code != 204 {
		t.Fatalf("redelivery code=%d", code)
	}
	if e.store.LogicalCount() != 1 || e.store.ObservationCount() != 2 {
		t.Fatalf("logical=%d observations=%d", e.store.LogicalCount(), e.store.ObservationCount())
	}
}
