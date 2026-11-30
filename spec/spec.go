// Package spec holds Slack's Web API methods, Events API event types and OAuth scopes as
// generated tables, with the token types and scopes each one needs. The tables are generated
// by cmd/slackgen from the pinned specifications under specs/ (see specs/SOURCES.md); do not
// edit the *_gen.go files by hand.
package spec

//go:generate go run ../internal/gen/cmd/gen -specs ../specs -root ..

import (
	"slices"
	"strings"
)

// TokenType is a kind of Slack access token.
type TokenType string

// Token types that appear in Slack's reference.
const (
	Bot           TokenType = "bot"
	User          TokenType = "user"
	AppLevel      TokenType = "app_level"
	Configuration TokenType = "configuration"
	LegacyBot     TokenType = "legacy_bot"
)

// Arg is one documented argument of a Web API method.
type Arg struct {
	Name     string
	Type     string
	Required bool
}

// Method describes one Web API method.
type Method struct {
	// Name is the method name, e.g. "chat.postMessage".
	Name string
	// HTTPMethod is the documented HTTP verb (Slack accepts POST for every method).
	HTTPMethod string
	// RateLimit is the documented rate-limit tier ("t1".."t4", or "special").
	RateLimit string
	// Deprecated is true when the reference page says the method is deprecated.
	Deprecated bool
	// Scopes lists, per token type, the scopes that allow the call. Several scopes for one
	// token type are alternatives: usually one per conversation type (channels, groups, im,
	// mpim). A method with no entry for a token type cannot be called with that token type,
	// unless Scopes is empty, which means no scope is required.
	Scopes map[TokenType][]string
	// Args are the documented arguments, required ones first, in documented order.
	Args []Arg
}

// AcceptsToken reports whether the method documents scopes for t, or needs no scopes at all.
func (m *Method) AcceptsToken(t TokenType) bool {
	if len(m.Scopes) == 0 {
		return true
	}
	_, ok := m.Scopes[t]
	return ok
}

const tokenArg = "token"

// RequiredArgs returns the names of the required arguments other than token.
func (m *Method) RequiredArgs() []string {
	var out []string
	for _, a := range m.Args {
		if a.Required && a.Name != tokenArg {
			out = append(out, a.Name)
		}
	}
	return out
}

// Event describes one Events API event type as it is named in an app manifest's
// bot_events or user_events (e.g. "message.channels").
type Event struct {
	Name string
	// Scopes are the scopes one of which is needed to receive the event. Several scopes are
	// alternatives, one per conversation type. Empty means no scope is required.
	Scopes []string
	// EventsAPI is true when the event is delivered by the Events API (else RTM only).
	EventsAPI bool
}

// Scope describes one OAuth scope.
type Scope struct {
	Name       string
	TokenTypes []TokenType
}

// Allows reports whether the scope can be granted to token type t.
func (s *Scope) Allows(t TokenType) bool {
	return slices.Contains(s.TokenTypes, t)
}

// LookupMethod returns the method named name.
func LookupMethod(name string) (Method, bool) {
	i, ok := slices.BinarySearchFunc(methods, name, func(m Method, n string) int { return strings.Compare(m.Name, n) })
	if !ok {
		return Method{}, false
	}
	return methods[i], true
}

// LookupEvent returns the event type named name.
func LookupEvent(name string) (Event, bool) {
	i, ok := slices.BinarySearchFunc(events, name, func(e Event, n string) int { return strings.Compare(e.Name, n) })
	if !ok {
		return Event{}, false
	}
	return events[i], true
}

// LookupScope returns the scope named name.
func LookupScope(name string) (Scope, bool) {
	i, ok := slices.BinarySearchFunc(scopes, name, func(s Scope, n string) int { return strings.Compare(s.Name, n) })
	if !ok {
		return Scope{}, false
	}
	return scopes[i], true
}

// Methods returns every method name, sorted.
func Methods() []string { return names(methods, func(m Method) string { return m.Name }) }

// Events returns every event type name, sorted.
func Events() []string { return names(events, func(e Event) string { return e.Name }) }

// Scopes returns every scope name, sorted.
func Scopes() []string { return names(scopes, func(s Scope) string { return s.Name }) }

func names[T any](in []T, f func(T) string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
