package gen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type docMethod struct {
	Name       string              `json:"name"`
	HTTPMethod string              `json:"http_method"`
	RateLimit  string              `json:"rate_limit"`
	Deprecated bool                `json:"deprecated"`
	Scopes     map[string][]string `json:"scopes"`
	Args       []docArg            `json:"args"`
}

type docArg struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

type docEvent struct {
	Name    string   `json:"name"`
	Subtype string   `json:"subtype"`
	Scopes  []string `json:"scopes"`
	APIs    []string `json:"apis"`
}

type docScope struct {
	Name       string   `json:"name"`
	TokenTypes []string `json:"token_types"`
}

type openAPI struct {
	Paths map[string]map[string]struct {
		Parameters []struct {
			Name     string `json:"name"`
			In       string `json:"in"`
			Type     string `json:"type"`
			Required bool   `json:"required"`
		} `json:"parameters"`
	} `json:"paths"`
}

// Sources is everything the table generator reads, already decoded.
type Sources struct {
	Methods []docMethod
	Events  []docEvent
	Scopes  []docScope
	OpenAPI openAPI
	// AsyncEvents maps AsyncAPI event names to their x-scopes-required.
	AsyncEvents map[string][]string
}

// LoadSources reads the pinned specifications under dir.
func LoadSources(dir string) (*Sources, error) {
	s := &Sources{}
	for _, f := range []struct {
		path string
		dst  any
	}{
		{"docs/methods.json", &s.Methods},
		{"docs/events.json", &s.Events},
		{"docs/scopes.json", &s.Scopes},
		{"webapi/slack_web.api.slack.com.json", &s.OpenAPI},
	} {
		if err := readJSON(filepath.Join(dir, f.path), f.dst); err != nil {
			return nil, err
		}
	}
	var async struct {
		Topics map[string]struct {
			Subscribe struct {
				ExternalDocs struct {
					URL string `json:"url"`
				} `json:"externalDocs"`
				Scopes []string `json:"x-scopes-required"`
			} `json:"subscribe"`
		} `json:"topics"`
	}
	if err := readJSON(filepath.Join(dir, "events", "slack_events_api_async_v1.json"), &async); err != nil {
		return nil, err
	}
	s.AsyncEvents = map[string][]string{}
	for _, t := range async.Topics {
		u := t.Subscribe.ExternalDocs.URL
		s.AsyncEvents[u[strings.LastIndex(u, "/")+1:]] = t.Subscribe.Scopes
	}
	return s, nil
}

func readJSON(path string, dst any) error {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err = json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

var tokenTypeNames = map[string]string{
	"bot":           "Bot",
	"user":          "User",
	"configuration": "Configuration",
	"app-level":     "AppLevel",
	"app_level":     "AppLevel",
	"legacy bot":    "LegacyBot",
	"legacy_bot":    "LegacyBot",
}

func tokenConst(s string) (string, error) {
	c, ok := tokenTypeNames[strings.ToLower(s)]
	if !ok {
		return "", fmt.Errorf("%w: unknown token type %q", errSpec, s)
	}
	return c, nil
}

// scopeNamer maps a scope name as a reference page wrote it to the scope reference's name.
// Some pages give a scope in its URL form (app_mentions.read for app_mentions:read); a name
// that is not a known scope but matches one's URL form is replaced by that scope.
func scopeNamer(s *Sources) func(string) string {
	known := map[string]bool{}
	bySlug := map[string]string{}
	for _, sc := range s.Scopes {
		known[sc.Name] = true
		bySlug[strings.ReplaceAll(sc.Name, ":", ".")] = sc.Name
	}
	return func(name string) string {
		if known[name] {
			return name
		}
		if n, ok := bySlug[name]; ok {
			return n
		}
		return name
	}
}

func mapStrings(in []string, f func(string) string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = f(s)
	}
	return out
}

// Tables renders spec/tables_gen.go.
func Tables(s *Sources) ([]byte, error) {
	var b strings.Builder
	b.WriteString(header("api/docs/*.json, api/webapi/slack_web.api.slack.com.json"))
	b.WriteString("package spec\n\n")
	if err := writeMethods(&b, s); err != nil {
		return nil, err
	}
	writeEvents(&b, s)
	if err := writeScopes(&b, s); err != nil {
		return nil, err
	}
	return formatGo("pkg/spec/tables_gen.go", b.String())
}

func writeMethods(b *strings.Builder, s *Sources) error {
	name := scopeNamer(s)
	ms := slices.Clone(s.Methods)
	slices.SortFunc(ms, func(x, y docMethod) int { return strings.Compare(x.Name, y.Name) })
	b.WriteString("var methods = []Method{\n")
	for i := range ms {
		m := &ms[i]
		fmt.Fprintf(b, "{Name: %q, HTTPMethod: %q, RateLimit: %q", m.Name, m.HTTPMethod, m.RateLimit)
		if m.Deprecated {
			b.WriteString(", Deprecated: true")
		}
		if err := writeMethodScopes(b, m, name); err != nil {
			return err
		}
		writeArgs(b, m.Args, openAPITypes(s.OpenAPI, m.Name))
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	return nil
}

func writeMethodScopes(b *strings.Builder, m *docMethod, name func(string) string) error {
	if len(m.Scopes) == 0 {
		return nil
	}
	b.WriteString(", Scopes: map[TokenType][]string{")
	for _, k := range sortedKeys(m.Scopes) {
		c, err := tokenConst(k)
		if err != nil {
			return fmt.Errorf("method %s: %w", m.Name, err)
		}
		fmt.Fprintf(b, "%s: %s, ", c, stringSlice(sortedCopy(mapStrings(m.Scopes[k], name))))
	}
	b.WriteString("}")
	return nil
}

// writeArgs writes documented arguments, taking a missing type from the OpenAPI spec.
func writeArgs(b *strings.Builder, args []docArg, openAPITypes map[string]string) {
	if len(args) == 0 {
		return
	}
	b.WriteString(", Args: []Arg{")
	for _, a := range args {
		t := a.Type
		if t == "" {
			t = openAPITypes[a.Name]
		}
		fmt.Fprintf(b, "{Name: %q", a.Name)
		if t != "" {
			fmt.Fprintf(b, ", Type: %q", t)
		}
		if a.Required {
			b.WriteString(", Required: true")
		}
		b.WriteString("}, ")
	}
	b.WriteString("}")
}

// openAPITypes returns the parameter types the OpenAPI spec gives for a method, used where
// the reference page leaves an argument's type out.
func openAPITypes(o openAPI, method string) map[string]string {
	out := map[string]string{}
	for _, op := range o.Paths["/"+method] {
		for _, p := range op.Parameters {
			if p.Type != "" {
				out[p.Name] = p.Type
			}
		}
	}
	return out
}

func writeEvents(b *strings.Builder, s *Sources) {
	var es []docEvent
	for _, e := range s.Events {
		if e.Subtype == "" {
			es = append(es, e)
		}
	}
	slices.SortFunc(es, func(x, y docEvent) int { return strings.Compare(x.Name, y.Name) })
	name := scopeNamer(s)
	b.WriteString("var events = []Event{\n")
	for _, e := range es {
		fmt.Fprintf(b, "{Name: %q", e.Name)
		if len(e.Scopes) > 0 {
			fmt.Fprintf(b, ", Scopes: %s", stringSlice(sortedCopy(mapStrings(e.Scopes, name))))
		}
		if slices.Contains(e.APIs, "Events") {
			b.WriteString(", EventsAPI: true")
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
}

func writeScopes(b *strings.Builder, s *Sources) error {
	ss := slices.Clone(s.Scopes)
	slices.SortFunc(ss, func(x, y docScope) int { return strings.Compare(x.Name, y.Name) })
	b.WriteString("var scopes = []Scope{\n")
	for _, sc := range ss {
		consts := make([]string, 0, len(sc.TokenTypes))
		for _, t := range sc.TokenTypes {
			c, err := tokenConst(t)
			if err != nil {
				return fmt.Errorf("scope %s: %w", sc.Name, err)
			}
			consts = append(consts, c)
		}
		slices.Sort(consts)
		fmt.Fprintf(b, "{Name: %q", sc.Name)
		if len(consts) > 0 {
			fmt.Fprintf(b, ", TokenTypes: []TokenType{%s}", strings.Join(slices.Compact(consts), ", "))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func sortedCopy(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}

func stringSlice(in []string) string {
	q := make([]string, len(in))
	for i, s := range in {
		q[i] = strconv.Quote(s)
	}
	return "[]string{" + strings.Join(q, ", ") + "}"
}
