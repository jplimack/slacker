package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// JSON returns the manifest as indented JSON with a trailing newline. Keys are sorted, so
// equal manifests always encode to identical bytes.
func (m *Manifest) JSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return buf.Bytes(), nil
}

// YAML returns the manifest as YAML, the format Slack's app settings page shows. Keys are
// sorted and every string is double-quoted (a JSON string is a valid YAML double-quoted
// scalar), so values such as "on" or "1.0" are never reinterpreted and equal manifests
// always encode to identical bytes.
func (m *Manifest) YAML() ([]byte, error) {
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err = dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	var b strings.Builder
	obj, _ := v.(map[string]any) //nolint:errcheck // a struct always encodes to an object
	writeYAMLMap(&b, obj, 0)
	return []byte(b.String()), nil
}

var plainKey = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_.$/-]*$`)

func yamlKey(k string) string {
	if plainKey.MatchString(k) {
		return k
	}
	return yamlScalar(k)
}

func yamlScalar(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case json.Number:
		return t.String()
	case string:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(t) //nolint:errcheck // encoding a string cannot fail
		return strings.TrimSuffix(buf.String(), "\n")
	}
	return fmt.Sprint(v)
}

func isEmptyComposite(v any) (string, bool) {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			return "{}", true
		}
	case []any:
		if len(t) == 0 {
			return "[]", true
		}
	}
	return "", false
}

func writeYAMLMap(b *strings.Builder, m map[string]any, indent int) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	pad := strings.Repeat(" ", indent)
	for _, k := range keys {
		b.WriteString(pad)
		writeYAMLEntry(b, yamlKey(k), m[k], indent)
	}
}

func writeYAMLEntry(b *strings.Builder, key string, v any, indent int) {
	b.WriteString(key + ":")
	if s, ok := isEmptyComposite(v); ok {
		b.WriteString(" " + s + "\n")
		return
	}
	switch t := v.(type) {
	case map[string]any:
		b.WriteString("\n")
		writeYAMLMap(b, t, indent+2)
	case []any:
		b.WriteString("\n")
		writeYAMLList(b, t, indent+2)
	default:
		b.WriteString(" " + yamlScalar(v) + "\n")
	}
}

func writeYAMLList(b *strings.Builder, l []any, indent int) {
	pad := strings.Repeat(" ", indent)
	for _, it := range l {
		b.WriteString(pad + "- ")
		if s, ok := isEmptyComposite(it); ok {
			b.WriteString(s + "\n")
			continue
		}
		switch t := it.(type) {
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			inner := strings.Repeat(" ", indent+2)
			for i, k := range keys {
				if i > 0 {
					b.WriteString(inner)
				}
				writeYAMLEntry(b, yamlKey(k), t[k], indent+2)
			}
		case []any:
			b.WriteString("\n")
			writeYAMLList(b, t, indent+2)
		default:
			b.WriteString(yamlScalar(it) + "\n")
		}
	}
}

// Parse decodes a JSON manifest, refusing properties the schema does not define (it sets
// additionalProperties to false), and validates it.
func Parse(data []byte) (*Manifest, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}
