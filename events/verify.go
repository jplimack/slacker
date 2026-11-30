// Package events verifies, parses and routes the payloads Slack sends to an
// app: Events API callbacks, interactive payloads and slash commands. The
// Router is transport neutral, so the same handlers serve HTTP and Socket Mode.
package events

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	signatureHeader = "X-Slack-Signature"
	timestampHeader = "X-Slack-Request-Timestamp"
	signatureScheme = "v0"
	maxClockSkew    = 5 * time.Minute
)

var (
	// ErrMissingSignature means the signature or timestamp header is absent.
	ErrMissingSignature = errors.New("events: missing request signature headers")
	// ErrInvalidSignature means the signature does not match the body.
	ErrInvalidSignature = errors.New("events: invalid request signature")
	// ErrStaleTimestamp means the timestamp is more than five minutes from now.
	ErrStaleTimestamp = errors.New("events: request timestamp outside the allowed window")
)

// Verifier checks the v0 signature Slack puts on every HTTP request.
type Verifier struct {
	secret []byte
	now    func() time.Time
}

// VerifierOption configures a Verifier.
type VerifierOption func(*Verifier)

// WithClock replaces the clock used to judge timestamp freshness.
func WithClock(now func() time.Time) VerifierOption {
	return func(v *Verifier) { v.now = now }
}

// NewVerifier returns a Verifier for the app's signing secret.
func NewVerifier(signingSecret string, opts ...VerifierOption) *Verifier {
	v := &Verifier{secret: []byte(signingSecret), now: time.Now}
	for _, o := range opts {
		o(v)
	}

	return v
}

// ErrNoSigningSecret is returned for every request when the Verifier has an empty secret, so
// a missing configuration value cannot make forged requests verify.
var ErrNoSigningSecret = errors.New("events: empty signing secret")

// Verify checks the X-Slack-Signature header against the raw request body. It
// rejects a timestamp more than five minutes from now in either direction and
// compares signatures in constant time.
func (v *Verifier) Verify(h http.Header, body []byte) error {
	if len(v.secret) == 0 {
		return ErrNoSigningSecret
	}
	sig := h.Get(signatureHeader)
	tsRaw := h.Get(timestampHeader)
	if sig == "" || tsRaw == "" {
		return ErrMissingSignature
	}

	sec, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: bad timestamp", ErrInvalidSignature)
	}

	skew := v.now().Sub(time.Unix(sec, 0))
	if skew > maxClockSkew || skew < -maxClockSkew {
		return ErrStaleTimestamp
	}

	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(signatureScheme + ":" + tsRaw + ":"))
	mac.Write(body)
	want := signatureScheme + "=" + hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(want), []byte(sig)) {
		return ErrInvalidSignature
	}

	return nil
}
