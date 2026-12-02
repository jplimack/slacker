package events_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/tx0tx/slacker/pkg/events"
)

// fuzzRouter registers a no-op handler for the keys the seeds use, so inputs reach the handlers.
func fuzzRouter() *events.Router {
	r := events.NewRouter()
	r.OnEvent("*", func(context.Context, *events.EventCallback, *events.Event) error { return nil })
	r.OnBlockAction("a1", func(context.Context, *events.Interaction, events.BlockAction) error { return nil })
	r.OnBlockSuggestion("a1", func(context.Context, *events.Interaction) (*events.OptionsResponse, error) { return nil, nil })
	r.OnViewSubmission("v1", func(context.Context, *events.Interaction) (*events.ViewResponse, error) { return nil, nil })
	r.OnViewClosed("v1", func(context.Context, *events.Interaction) error { return nil })
	r.OnShortcut("s1", func(context.Context, *events.Interaction) error { return nil })
	r.OnSlashCommand("/deploy", func(context.Context, *events.SlashCommand) (*events.Response, error) { return nil, nil })

	return r
}

// A payload the router cannot use is reported as ErrMalformed or ErrNoHandler, never another error.
func checkRouterErr(t *testing.T, err error) {
	t.Helper()

	if err != nil && !errors.Is(err, events.ErrMalformed) && !errors.Is(err, events.ErrNoHandler) {
		t.Fatalf("unexpected error class: %v", err)
	}
}

func FuzzHandleEventsAPI(f *testing.F) {
	f.Add([]byte(`{"type":"url_verification","challenge":"abc123","token":"t"}`))
	f.Add([]byte(`{"type":"event_callback","team_id":"T1","event_id":"Ev1","event":{"type":"message","user":"U1","text":"hi","channel":"C1"}}`))
	f.Add([]byte(`{"type":"event_callback","event":"not an object"}`))
	f.Add([]byte(`{"type":"app_rate_limited"}`))
	f.Add([]byte(`[]`))

	r := fuzzRouter()

	f.Fuzz(func(t *testing.T, body []byte) {
		_, err := r.HandleEventsAPI(context.Background(), body)
		checkRouterErr(t, err)
	})
}

func FuzzHandleInteraction(f *testing.F) {
	f.Add([]byte(`{"type":"block_actions","actions":[{"action_id":"a1","type":"button","value":"x"}]}`))
	f.Add([]byte(`{"type":"block_suggestion","action_id":"a1","value":"q"}`))
	f.Add([]byte(`{"type":"view_submission","view":{"callback_id":"v1","state":{"values":{}}}}`))
	f.Add([]byte(`{"type":"view_closed","view":{"callback_id":"v1"}}`))
	f.Add([]byte(`{"type":"shortcut","callback_id":"s1","trigger_id":"t"}`))
	f.Add([]byte(`{"type":"message_action","callback_id":"s1"}`))
	f.Add([]byte(`{"type":"view_submission"}`))

	r := fuzzRouter()

	f.Fuzz(func(t *testing.T, payload []byte) {
		_, err := r.HandleInteraction(context.Background(), payload)
		checkRouterErr(t, err)
	})
}

// FuzzHTTPHandler drives the whole HTTP path with a valid signature: no body may cause a server error.
func FuzzHTTPHandler(f *testing.F) {
	const form = "application/x-www-form-urlencoded"

	f.Add("application/json", `{"type":"url_verification","challenge":"c"}`)
	f.Add("application/json", `{"type":"event_callback","event":{"type":"message"}}`)
	f.Add(form, "payload="+url.QueryEscape(`{"type":"block_actions","actions":[{"action_id":"a1"}]}`))
	f.Add(form, "command=%2Fdeploy&text=prod&user_id=U1&trigger_id=t")
	f.Add(form, "command=%2Fdeploy&text=%zz")
	f.Add(form, "team_id=T1")
	f.Add("", "")

	h := fuzzRouter().HTTPHandler(events.NewVerifier(testSecret, events.WithClock(fixedClock)))

	f.Fuzz(func(t *testing.T, contentType, body string) {
		req := httptest.NewRequest(http.MethodPost, "/slack", strings.NewReader(body))
		req.Header = signedHeader(fixedNow.Unix(), []byte(body))
		req.Header.Set("Content-Type", contentType)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code >= http.StatusInternalServerError {
			t.Fatalf("status %d for %q %q", rec.Code, contentType, body)
		}
	})
}

// FuzzVerify checks that Verify accepts a request only when the signature is the one Slack would send.
func FuzzVerify(f *testing.F) {
	body := []byte(`{"type":"url_verification"}`)
	ts := strconv.FormatInt(fixedNow.Unix(), 10)

	f.Add(testSecret, ts, sign(testSecret, fixedNow.Unix(), body), body)
	f.Add(testSecret, ts, "v0=00", body)
	f.Add(testSecret, "abc", "", body)
	f.Add("", ts, sign("", fixedNow.Unix(), body), body)
	f.Add(testSecret, "-1", sign(testSecret, -1, body), []byte(nil))

	f.Fuzz(func(t *testing.T, secret, tsRaw, sig string, body []byte) {
		v := events.NewVerifier(secret, events.WithClock(fixedClock))

		h := http.Header{}
		h.Set("X-Slack-Request-Timestamp", tsRaw)
		h.Set("X-Slack-Signature", sig)

		if err := v.Verify(h, body); err != nil {
			return
		}

		sec, perr := strconv.ParseInt(tsRaw, 10, 64)
		if perr != nil || secret == "" || sig != sign(secret, sec, body) {
			t.Fatalf("Verify accepted secret=%q ts=%q sig=%q", secret, tsRaw, sig)
		}
	})
}
