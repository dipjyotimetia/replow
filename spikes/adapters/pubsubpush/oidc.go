// Package pushspike is a DISPOSABLE feasibility spike for SPEC-10 / SPEC-17
// authenticated push ingestion. Stdlib only. Keys here are locally generated
// test keys; Google JWKS retrieval and Cloud Run IAM are UNTESTED.
package pushspike

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrUnauthenticated = errors.New("unauthenticated") // maps to 401
	ErrForbidden       = errors.New("forbidden")       // maps to 403
)

type Verifier struct {
	Issuer        string
	Audience      string
	AllowedEmails map[string]bool
	Keys          map[string]*rsa.PublicKey // kid -> key (stand-in for a JWKS cache)
	Now           func() time.Time
}

const leeway = 30 * time.Second

func decodeSeg(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }

// Verify checks an RS256 compact JWS. The algorithm is pinned: the token's
// alg header is never used to select a verification method.
func (v *Verifier) Verify(token string) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || len(token) > 8<<10 {
		return ErrUnauthenticated
	}
	hb, err := decodeSeg(parts[0])
	if err != nil {
		return ErrUnauthenticated
	}
	var hdr struct{ Alg, Kid string }
	if json.Unmarshal(hb, &hdr) != nil || hdr.Alg != "RS256" {
		return ErrUnauthenticated
	}
	key := v.Keys[hdr.Kid]
	sig, err := decodeSeg(parts[2])
	if key == nil || err != nil {
		return ErrUnauthenticated
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig) != nil {
		return ErrUnauthenticated
	}
	pb, err := decodeSeg(parts[1])
	if err != nil {
		return ErrUnauthenticated
	}
	var c struct {
		Iss           string   `json:"iss"`
		Aud           string   `json:"aud"`
		Email         string   `json:"email"`
		EmailVerified bool     `json:"email_verified"`
		Exp           *float64 `json:"exp"`
		Nbf           *float64 `json:"nbf"`
	}
	if json.Unmarshal(pb, &c) != nil || c.Exp == nil {
		return ErrUnauthenticated
	}
	now := v.Now()
	if now.After(time.Unix(int64(*c.Exp), 0).Add(leeway)) {
		return ErrUnauthenticated
	}
	if c.Nbf != nil && now.Add(leeway).Before(time.Unix(int64(*c.Nbf), 0)) {
		return ErrUnauthenticated
	}
	if c.Iss != v.Issuer || c.Aud != v.Audience {
		return ErrUnauthenticated
	}
	if !c.EmailVerified || !v.AllowedEmails[c.Email] {
		return ErrForbidden
	}
	return nil
}
