package events_test

import (
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/tx0tx/slacker/pkg/events"
)

func TestVerify(t *testing.T) {
	body := []byte(`{"type":"event_callback"}`)
	now := fixedNow.Unix()

	tests := []struct {
		name   string
		header func() http.Header
		body   []byte
		want   error
	}{
		{"valid", func() http.Header { return signedHeader(now, body) }, body, nil},
		{"five minutes old is allowed", func() http.Header { return signedHeader(now-300, body) }, body, nil},
		{"five minutes ahead is allowed", func() http.Header { return signedHeader(now+300, body) }, body, nil},
		{"just over five minutes old", func() http.Header { return signedHeader(now-301, body) }, body, events.ErrStaleTimestamp},
		{"just over five minutes ahead", func() http.Header { return signedHeader(now+301, body) }, body, events.ErrStaleTimestamp},
		{"missing signature", func() http.Header {
			h := signedHeader(now, body)
			h.Del("X-Slack-Signature")

			return h
		}, body, events.ErrMissingSignature},
		{"missing timestamp", func() http.Header {
			h := signedHeader(now, body)
			h.Del("X-Slack-Request-Timestamp")

			return h
		}, body, events.ErrMissingSignature},
		{"tampered body", func() http.Header { return signedHeader(now, body) }, []byte(`{"type":"other"}`), events.ErrInvalidSignature},
		{"wrong secret", func() http.Header {
			h := signedHeader(now, body)
			h.Set("X-Slack-Signature", sign("another-secret", now, body))

			return h
		}, body, events.ErrInvalidSignature},
		{"garbage timestamp", func() http.Header {
			h := signedHeader(now, body)
			h.Set("X-Slack-Request-Timestamp", "soon")

			return h
		}, body, events.ErrInvalidSignature},
	}

	v := events.NewVerifier(testSecret, events.WithClock(fixedClock))

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := v.Verify(tc.header(), tc.body)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Verify() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestVerifyRefusesEmptySecret(t *testing.T) {
	t.Parallel()
	v := events.NewVerifier("")
	h := http.Header{}
	h.Set("X-Slack-Request-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	h.Set("X-Slack-Signature", "v0=00")
	if err := v.Verify(h, []byte("{}")); !errors.Is(err, events.ErrNoSigningSecret) {
		t.Fatalf("Verify() = %v, want ErrNoSigningSecret", err)
	}
}
