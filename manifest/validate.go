// Package manifest holds Slack app manifest types generated from Slack's official manifest
// JSON Schema (github.com/slackapi/manifest-schema, schemas/manifest.schema.1.0.0.json, pinned
// in specs/SOURCES.md), the schema's constraints as Go validation, and deterministic JSON and
// YAML encoders.
package manifest

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"
)

// ErrInvalid is matched (with errors.Is) by every validation error.
var ErrInvalid = errors.New("invalid manifest")

// ValidationError is one schema constraint a manifest breaks.
type ValidationError struct {
	// Path is the dotted JSON path, e.g. "features.slash_commands[0].command".
	Path string
	// Reason says which constraint failed.
	Reason string
}

func (e *ValidationError) Error() string { return "manifest: " + e.Path + ": " + e.Reason }

// Is reports whether target is ErrInvalid.
func (e *ValidationError) Is(target error) bool { return target == ErrInvalid }

// Validate checks m against every constraint of the manifest JSON Schema that Go can check
// (patterns in SkippedPatterns are not checked). It returns nil or errors joined with
// errors.Join, each a *ValidationError.
func (m *Manifest) Validate() error {
	var e errs
	m.validate("", &e)
	return errors.Join(e...)
}

type errs []error

func (e *errs) add(path, reason string) {
	*e = append(*e, &ValidationError{Path: path, Reason: reason})
}

func join(p, k string) string {
	if p == "" {
		return k
	}
	return p + "." + k
}

func index(p string, i int) string { return p + "[" + strconv.Itoa(i) + "]" }

// checkString checks lengths in characters (-1 = no bound), a pattern and an enum.
func checkString(e *errs, path, v string, minLen, maxLen int, re *regexp.Regexp, enum []string) {
	n := utf8.RuneCountInString(v)
	if minLen >= 0 && n < minLen {
		e.add(path, fmt.Sprintf("must be at least %d characters, is %d", minLen, n))
	}
	if maxLen >= 0 && n > maxLen {
		e.add(path, fmt.Sprintf("must be at most %d characters, is %d", maxLen, n))
	}
	if re != nil && !re.MatchString(v) {
		e.add(path, fmt.Sprintf("%q does not match %s", v, re))
	}
	if len(enum) > 0 && !slices.Contains(enum, v) {
		e.add(path, fmt.Sprintf("%q is not one of %v", v, enum))
	}
}

func checkCount(e *errs, path, what string, n, minN, maxN int) {
	if minN >= 0 && n < minN {
		e.add(path, fmt.Sprintf("must have at least %d %s, has %d", minN, what, n))
	}
	if maxN >= 0 && n > maxN {
		e.add(path, fmt.Sprintf("must have at most %d %s, has %d", maxN, what, n))
	}
}

func checkUnique(e *errs, path string, v []string) {
	seen := make(map[string]bool, len(v))
	for i, s := range v {
		if seen[s] {
			e.add(index(path, i), fmt.Sprintf("%q is duplicated", s))
		}
		seen[s] = true
	}
}

func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
