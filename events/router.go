package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
)

const (
	wildcard         = "*"
	typeURLVerify    = "url_verification"
	typeEventCB      = "event_callback"
	typeBlockActions = "block_actions"
	typeSuggestion   = "block_suggestion"
	typeViewSubmit   = "view_submission"
	typeViewClosed   = "view_closed"
	typeShortcut     = "shortcut"
	typeMessageAct   = "message_action"
)

var (
	// ErrNoHandler means nothing is registered for the payload. Transports
	// answer it with an empty success so Slack does not retry.
	ErrNoHandler = errors.New("events: no handler registered")
	// ErrMalformed means the payload could not be parsed.
	ErrMalformed = errors.New("events: malformed payload")
)

// EventHandler handles an Events API event.
type EventHandler func(ctx context.Context, cb *EventCallback, ev *Event) error

// BlockActionHandler handles one action of a block_actions payload.
type BlockActionHandler func(ctx context.Context, in *Interaction, a BlockAction) error

// SuggestionHandler answers a block_suggestion with options.
type SuggestionHandler func(ctx context.Context, in *Interaction) (*OptionsResponse, error)

// ViewSubmissionHandler handles a view_submission; a nil response closes the view.
type ViewSubmissionHandler func(ctx context.Context, in *Interaction) (*ViewResponse, error)

// ViewClosedHandler handles a view_closed.
type ViewClosedHandler func(ctx context.Context, in *Interaction) error

// ShortcutHandler handles a global shortcut or a message shortcut.
type ShortcutHandler func(ctx context.Context, in *Interaction) error

// SlashCommandHandler handles a slash command; a nil response sends an empty acknowledgement.
type SlashCommandHandler func(ctx context.Context, cmd *SlashCommand) (*Response, error)

// RouterOption configures a Router.
type RouterOption func(*Router)

// WithLogger sets the logger used for handler errors.
func WithLogger(l *slog.Logger) RouterOption {
	return func(r *Router) { r.log = l }
}

// Router dispatches payloads to registered handlers. Register every handler
// before the first dispatch; dispatch is safe for concurrent use.
type Router struct {
	log *slog.Logger

	mu          sync.RWMutex
	events      map[string]EventHandler
	actions     map[string]BlockActionHandler
	suggestions map[string]SuggestionHandler
	submissions map[string]ViewSubmissionHandler
	closures    map[string]ViewClosedHandler
	shortcuts   map[string]ShortcutHandler
	commands    map[string]SlashCommandHandler
}

// NewRouter returns an empty Router.
func NewRouter(opts ...RouterOption) *Router {
	r := &Router{
		log:         slog.New(slog.DiscardHandler),
		events:      map[string]EventHandler{},
		actions:     map[string]BlockActionHandler{},
		suggestions: map[string]SuggestionHandler{},
		submissions: map[string]ViewSubmissionHandler{},
		closures:    map[string]ViewClosedHandler{},
		shortcuts:   map[string]ShortcutHandler{},
		commands:    map[string]SlashCommandHandler{},
	}
	for _, o := range opts {
		o(r)
	}

	return r
}

func register[H any](r *Router, m map[string]H, kind, key string, h H) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, dup := m[key]; dup {
		panic(fmt.Sprintf("events: duplicate %s handler registered for %q", kind, key))
	}

	m[key] = h
}

func lookup[H any](r *Router, m map[string]H, key string) (H, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	h, ok := m[key]

	return h, ok
}

// OnEvent registers a handler for an inner event type such as "app_mention".
// The type "*" receives every event, in addition to a specific handler.
func (r *Router) OnEvent(eventType string, h EventHandler) {
	register(r, r.events, "event", eventType, h)
}

// OnBlockAction registers a handler for an action id; it runs once per
// matching action in a block_actions payload.
func (r *Router) OnBlockAction(actionID string, h BlockActionHandler) {
	register(r, r.actions, "block action", actionID, h)
}

// OnBlockSuggestion registers an options loader for an action id.
func (r *Router) OnBlockSuggestion(actionID string, h SuggestionHandler) {
	register(r, r.suggestions, "block suggestion", actionID, h)
}

// OnViewSubmission registers a handler for a view callback id.
func (r *Router) OnViewSubmission(callbackID string, h ViewSubmissionHandler) {
	register(r, r.submissions, "view submission", callbackID, h)
}

// OnViewClosed registers a handler for a view callback id.
func (r *Router) OnViewClosed(callbackID string, h ViewClosedHandler) {
	register(r, r.closures, "view closed", callbackID, h)
}

// OnShortcut registers a handler for a global or message shortcut callback id.
func (r *Router) OnShortcut(callbackID string, h ShortcutHandler) {
	register(r, r.shortcuts, "shortcut", callbackID, h)
}

// OnSlashCommand registers a handler for a command, including its leading "/".
func (r *Router) OnSlashCommand(command string, h SlashCommandHandler) {
	register(r, r.commands, "slash command", command, h)
}

func keys[H any](r *Router, m map[string]H, skip string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]string, 0, len(m))
	for k := range m {
		if k != skip {
			out = append(out, k)
		}
	}

	slices.Sort(out)

	return out
}

// EventTypes lists the registered event types, sorted, without "*".
func (r *Router) EventTypes() []string { return keys(r, r.events, wildcard) }

// SlashCommands lists the registered commands, sorted.
func (r *Router) SlashCommands() []string { return keys(r, r.commands, "") }

// Shortcuts lists the registered shortcut callback ids, sorted.
func (r *Router) Shortcuts() []string { return keys(r, r.shortcuts, "") }

// HasInteractivity reports whether any block action, suggestion, view or shortcut handler exists.
func (r *Router) HasInteractivity() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.actions)+len(r.suggestions)+len(r.submissions)+len(r.closures)+len(r.shortcuts) > 0
}

// HasOptionsLoad reports whether any block_suggestion handler exists.
func (r *Router) HasOptionsLoad() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.suggestions) > 0
}

// HandleEventsAPI dispatches an Events API body. For url_verification it
// returns the challenge response; otherwise it returns no body.
func (r *Router) HandleEventsAPI(ctx context.Context, body []byte) ([]byte, error) {
	var cb EventCallback
	if err := json.Unmarshal(body, &cb); err != nil {
		return nil, fmt.Errorf("%w: events api: %w", ErrMalformed, err)
	}

	switch cb.Type {
	case typeURLVerify:
		out, err := json.Marshal(map[string]string{"challenge": cb.Challenge})
		if err != nil {
			return nil, fmt.Errorf("events: encode challenge: %w", err)
		}

		return out, nil
	case typeEventCB:
		return nil, r.dispatchEvent(ctx, &cb)
	default:
		return nil, fmt.Errorf("%w: events api type %q", ErrNoHandler, cb.Type)
	}
}

func (r *Router) dispatchEvent(ctx context.Context, cb *EventCallback) error {
	ev := Event{Raw: cb.Event}
	if err := json.Unmarshal(cb.Event, &ev); err != nil {
		return fmt.Errorf("%w: inner event: %w", ErrMalformed, err)
	}

	var errs []error

	ran := false

	for _, key := range []string{ev.Type, wildcard} {
		h, ok := lookup(r, r.events, key)
		if !ok {
			continue
		}

		ran = true

		if err := h(ctx, cb, &ev); err != nil {
			errs = append(errs, fmt.Errorf("event %q: %w", ev.Type, err))
		}
	}

	if !ran {
		return fmt.Errorf("%w: event %q", ErrNoHandler, ev.Type)
	}

	return errors.Join(errs...)
}

// HandleInteraction dispatches an interactive payload (the JSON, not the
// form wrapper). It returns the JSON response body, or nil when there is none.
func (r *Router) HandleInteraction(ctx context.Context, payload []byte) ([]byte, error) {
	var in Interaction
	if err := json.Unmarshal(payload, &in); err != nil {
		return nil, fmt.Errorf("%w: interaction: %w", ErrMalformed, err)
	}

	in.Raw = payload

	switch in.Type {
	case typeBlockActions:
		return nil, r.dispatchActions(ctx, &in)
	case typeSuggestion:
		h, ok := lookup(r, r.suggestions, in.ActionID)
		if !ok {
			return nil, fmt.Errorf("%w: block suggestion %q", ErrNoHandler, in.ActionID)
		}

		resp, err := h(ctx, &in)

		return encodeOptional(resp, err)
	case typeViewSubmit:
		h, ok := lookup(r, r.submissions, viewCallbackID(&in))
		if !ok {
			return nil, fmt.Errorf("%w: view submission %q", ErrNoHandler, viewCallbackID(&in))
		}

		resp, err := h(ctx, &in)

		return encodeOptional(resp, err)
	case typeViewClosed:
		h, ok := lookup(r, r.closures, viewCallbackID(&in))
		if !ok {
			return nil, fmt.Errorf("%w: view closed %q", ErrNoHandler, viewCallbackID(&in))
		}

		return nil, h(ctx, &in)
	case typeShortcut, typeMessageAct:
		h, ok := lookup(r, r.shortcuts, in.CallbackID)
		if !ok {
			return nil, fmt.Errorf("%w: shortcut %q", ErrNoHandler, in.CallbackID)
		}

		return nil, h(ctx, &in)
	default:
		return nil, fmt.Errorf("%w: interaction type %q", ErrNoHandler, in.Type)
	}
}

func viewCallbackID(in *Interaction) string {
	if in.View == nil {
		return ""
	}

	return in.View.CallbackID
}

func (r *Router) dispatchActions(ctx context.Context, in *Interaction) error {
	var errs []error

	ran := false

	for i := range in.Actions {
		a := in.Actions[i]

		h, ok := lookup(r, r.actions, a.ActionID)
		if !ok {
			continue
		}

		ran = true

		if err := h(ctx, in, a); err != nil {
			errs = append(errs, fmt.Errorf("action %q: %w", a.ActionID, err))
		}
	}

	if !ran {
		return fmt.Errorf("%w: block actions", ErrNoHandler)
	}

	return errors.Join(errs...)
}

// HandleSlashCommand dispatches a slash command and returns the JSON response
// body, or nil when the handler returned no response.
func (r *Router) HandleSlashCommand(ctx context.Context, cmd *SlashCommand) ([]byte, error) {
	h, ok := lookup(r, r.commands, cmd.Command)
	if !ok {
		return nil, fmt.Errorf("%w: slash command %q", ErrNoHandler, cmd.Command)
	}

	resp, err := h(ctx, cmd)

	return encodeOptional(resp, err)
}

// encodeOptional marshals a non-nil response, passing the handler error through.
func encodeOptional[T any](resp *T, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, nil
	}

	out, mErr := json.Marshal(resp)
	if mErr != nil {
		return nil, fmt.Errorf("events: encode response: %w", mErr)
	}

	return out, nil
}
