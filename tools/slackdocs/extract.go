package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Docs is everything extracted from the reference pages.
type Docs struct {
	Methods []Method
	Events  []Event
	Scopes  []Scope
}

// Method is one Web API method's reference facts.
type Method struct {
	Name       string              `json:"name"`
	HTTPMethod string              `json:"http_method"`
	RateLimit  string              `json:"rate_limit,omitempty"`
	Deprecated bool                `json:"deprecated,omitempty"`
	Scopes     map[string][]string `json:"scopes,omitempty"`
	Args       []Arg               `json:"args,omitempty"`
	URL        string              `json:"url"`
}

// Arg is one documented method argument.
type Arg struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required,omitempty"`
}

// Event is one Events API event type.
type Event struct {
	Name    string   `json:"name"`
	Subtype string   `json:"subtype,omitempty"`
	Scopes  []string `json:"scopes,omitempty"`
	APIs    []string `json:"apis,omitempty"`
	Summary string   `json:"summary,omitempty"`
	URL     string   `json:"url"`
}

// Scope is one OAuth scope and the token types that can hold it.
type Scope struct {
	Name       string   `json:"name"`
	TokenTypes []string `json:"token_types,omitempty"`
	Summary    string   `json:"summary,omitempty"`
	URL        string   `json:"url"`
}

// Extract parses pages keyed by their path under /reference/ (e.g. "methods/chat.postMessage").
func Extract(pages map[string]string) Docs {
	keys := make([]string, 0, len(pages))
	for k := range pages {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var d Docs
	for _, k := range keys {
		fm, body, ok := splitFrontMatter(pages[k])
		if !ok {
			continue
		}
		switch fm.str("subtype") {
		case "method":
			if m, found := parseMethod(fm, body); found {
				d.Methods = append(d.Methods, m)
			}
		case "event":
			if e, found := parseEvent(k, fm); found {
				d.Events = append(d.Events, e)
			}
		case "scope":
			if s, found := parseScope(fm); found {
				d.Scopes = append(d.Scopes, s)
			}
		}
	}
	slices.SortFunc(d.Methods, func(a, b Method) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(d.Events, func(a, b Event) int {
		return strings.Compare(a.Name+"/"+a.Subtype, b.Name+"/"+b.Subtype)
	})
	slices.SortFunc(d.Scopes, func(a, b Scope) int { return strings.Compare(a.Name, b.Name) })
	return d
}

func parseMethod(fm frontMatter, body string) (Method, bool) {
	name := fm.str("method_name")
	if name == "" {
		return Method{}, false
	}
	intro, _, _ := strings.Cut(body, "## Facts")
	m := Method{
		Name:       name,
		HTTPMethod: fm.str("http_method"),
		RateLimit:  fm.str("rate_limit"),
		Deprecated: strings.Contains(strings.ToLower(intro), "deprecated"),
		Scopes:     bodyScopes(body),
		Args:       bodyArgs(body),
		URL:        fm.str("url"),
	}
	if len(m.Scopes) == 0 {
		m.Scopes = fm.mapOfLists("scopes")
	}
	return m, true
}

var subtypeRE = regexp.MustCompile(`^events/([^/]+)/([^/]+)$`)

func parseEvent(key string, fm frontMatter) (Event, bool) {
	e := Event{
		Name:    fm.str("event_name"),
		Scopes:  fm.list("scopes"),
		APIs:    fm.list("apis"),
		Summary: fm.str("summary"),
		URL:     fm.str("url"),
	}
	if m := subtypeRE.FindStringSubmatch(key); m != nil {
		e.Name, e.Subtype = m[1], m[2]
	} else if e.Name == "" {
		e.Name = strings.TrimPrefix(key, "events/")
	}
	if e.Name == "" {
		return Event{}, false
	}
	slices.Sort(e.Scopes)
	return e, true
}

func parseScope(fm frontMatter) (Scope, bool) {
	s := Scope{Name: fm.str("scope_name"), TokenTypes: fm.list("token_types"), Summary: fm.str("summary"), URL: fm.str("url")}
	return s, s.Name != ""
}

var (
	tokenLineRE = regexp.MustCompile(`^([A-Za-z -]+) token:$`)
	scopeLinkRE = regexp.MustCompile("\\[`([^`]+)`\\]\\(")
	argRE       = regexp.MustCompile("^\\*\\*`([^`]+)`\\*\\*(?:`([^`]*)`)?(Required|Optional)")
)

// bodyScopes reads the "**Scopes**" fact: "Bot token:" style lines followed by scope links.
func bodyScopes(body string) map[string][]string {
	_, rest, ok := strings.Cut(body, "**Scopes**")
	if !ok {
		return nil
	}
	out := map[string][]string{}
	kind := ""
	for line := range strings.Lines(rest) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "**") {
			break
		}
		if m := tokenLineRE.FindStringSubmatch(line); m != nil {
			kind = strings.ToLower(strings.ReplaceAll(m[1], " ", "_"))
			continue
		}
		if kind == "" {
			continue
		}
		for _, m := range scopeLinkRE.FindAllStringSubmatch(line, -1) {
			out[kind] = append(out[kind], m[1])
		}
	}
	if len(out) == 0 {
		return nil
	}
	for k := range out {
		slices.Sort(out[k])
		out[k] = slices.Compact(out[k])
	}
	return out
}

func bodyArgs(body string) []Arg {
	_, rest, ok := strings.Cut(body, "## Arguments")
	if !ok {
		return nil
	}
	rest, _, _ = strings.Cut(rest, "\n## ")
	var args []Arg
	for line := range strings.Lines(rest) {
		if m := argRE.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			args = append(args, Arg{Name: m[1], Type: m[2], Required: m[3] == "Required"})
		}
	}
	return args
}

// frontMatter holds the few YAML shapes the reference pages use: scalar strings, flow
// sequences of quoted strings, block sequences, and one level of nested mappings.
type frontMatter map[string]any

func splitFrontMatter(page string) (frontMatter, string, bool) {
	rest, ok := strings.CutPrefix(page, "---\n")
	if !ok {
		return nil, "", false
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", false
	}
	return parseFrontMatter(head), body, true
}

func parseFrontMatter(head string) frontMatter {
	fm := frontMatter{}
	var (
		key    string
		nested map[string]any
	)
	for line := range strings.Lines(head) {
		line = strings.TrimRight(line, "\r\n")
		indented := strings.HasPrefix(line, " ")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
		case indented && strings.HasPrefix(trimmed, "- "):
			l, _ := fm[key].([]string) //nolint:errcheck // absent means a new list
			fm[key] = append(l, unquote(strings.TrimPrefix(trimmed, "- ")))
		case indented:
			if nested == nil {
				nested = map[string]any{}
				fm[key] = nested
			}
			k, v, _ := strings.Cut(trimmed, ":")
			nested[k] = scalarOrList(strings.TrimSpace(v))
		default:
			k, v, _ := strings.Cut(trimmed, ":")
			key, nested = k, nil
			v = strings.TrimSpace(v)
			if v != "" {
				fm[k] = scalarOrList(v)
			}
		}
	}
	return fm
}

func scalarOrList(v string) any {
	if strings.HasPrefix(v, "[") {
		var l []string
		if json.Unmarshal([]byte(v), &l) == nil {
			return l
		}
	}
	return unquote(v)
}

func unquote(v string) string {
	var s string
	if strings.HasPrefix(v, `"`) && json.Unmarshal([]byte(v), &s) == nil {
		return s
	}
	return v
}

func (fm frontMatter) str(k string) string {
	s, _ := fm[k].(string) //nolint:errcheck // absent or another shape reads as empty
	return s
}

func (fm frontMatter) list(k string) []string {
	l, _ := fm[k].([]string) //nolint:errcheck // absent or another shape reads as empty
	return l
}

func (fm frontMatter) mapOfLists(k string) map[string][]string {
	n, _ := fm[k].(map[string]any) //nolint:errcheck // absent or another shape reads as empty
	if len(n) == 0 {
		return nil
	}
	out := make(map[string][]string, len(n))
	for kk, v := range n {
		if l, ok := v.([]string); ok {
			out[kk] = l
		}
	}
	return out
}
