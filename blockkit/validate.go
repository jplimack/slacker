package blockkit

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrInvalid is matched, through errors.Is, by every validation error this
// package returns, including the errors Slack reports through [Validate].
var ErrInvalid = errors.New("blockkit: invalid")

// ValidationError describes one violated requirement or limit.
type ValidationError struct {
	// Path locates the offending field, for example
	// "blocks[2].accessory.options[0].text". It is empty for the value that
	// was validated itself.
	Path string
	// Reason says what is wrong.
	Reason string
}

// Error implements error.
func (e *ValidationError) Error() string {
	if e.Path == "" {
		return "blockkit: " + e.Reason
	}

	return "blockkit: " + e.Path + ": " + e.Reason
}

// Is reports whether target is [ErrInvalid].
func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

// validatable is implemented by every type in the package; it appends its
// problems to the validator instead of building error values.
type validatable interface {
	validate(v validator)
}

// validator collects ValidationErrors under a path prefix.
type validator struct {
	path string
	errs *[]*ValidationError
}

func newValidator() validator {
	return validator{errs: new([]*ValidationError)}
}

// run validates x on its own and returns the joined problems.
func run(x validatable) error {
	v := newValidator()
	x.validate(v)

	return v.err()
}

func (v validator) err() error {
	return joinErrors(*v.errs)
}

func joinErrors(errs []*ValidationError) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	}

	out := make([]error, len(errs))
	for i, e := range errs {
		out[i] = e
	}

	return errors.Join(out...)
}

// flatten returns the ValidationErrors inside err, whatever its nesting.
func flatten(err error) []*ValidationError {
	if err == nil {
		return nil
	}

	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		var out []*ValidationError
		for _, e := range joined.Unwrap() {
			out = append(out, flatten(e)...)
		}

		return out
	}

	if ve, ok := errors.AsType[*ValidationError](err); ok {
		return []*ValidationError{ve}
	}

	return []*ValidationError{{Reason: err.Error()}}
}

func joinPath(base, name string) string {
	switch {
	case base == "":
		return name
	case name == "":
		return base
	case strings.HasPrefix(name, "["):
		return base + name
	default:
		return base + "." + name
	}
}

func (v validator) sub(name string) validator {
	return validator{path: joinPath(v.path, name), errs: v.errs}
}

func (v validator) at(name string, i int) validator {
	return v.sub(name + "[" + strconv.Itoa(i) + "]")
}

func (v validator) fail(reason string) {
	*v.errs = append(*v.errs, &ValidationError{Path: v.path, Reason: reason})
}

func (v validator) failf(format string, args ...any) {
	v.fail(fmt.Sprintf(format, args...))
}

// failField records a problem on a named field of the current value.
func (v validator) failField(field, reason string) {
	v.sub(field).fail(reason)
}

// validateWith runs x's own validation at the current path. Types from this
// package report straight into the validator; foreign implementations of
// Block or Element are called through Validate and their paths are re-rooted.
func (v validator) validateWith(x interface{ Validate() error }) {
	if vx, ok := x.(validatable); ok {
		vx.validate(v)

		return
	}

	for _, e := range flatten(x.Validate()) {
		v.sub(e.Path).fail(e.Reason)
	}
}

func charCount(s string) int {
	return utf8.RuneCountInString(s)
}

// str checks the length of an optional string field.
func (v validator) str(field, s string, maxLen int) {
	if n := charCount(s); n > maxLen {
		v.failField(field, fmt.Sprintf("is %d characters, the maximum is %d", n, maxLen))
	}
}

// required checks that a string field is set.
func (v validator) required(field, s string) {
	if s == "" {
		v.failField(field, "is required")
	}
}

// reqStr checks a required string field.
func (v validator) reqStr(field, s string, maxLen int) {
	if s == "" {
		v.failField(field, "is required")

		return
	}

	v.str(field, s, maxLen)
}

// oneOf checks that a non-empty string is one of the allowed values.
func (v validator) oneOf(field, s string, allowed ...string) {
	if s != "" && !slices.Contains(allowed, s) {
		v.failField(field, fmt.Sprintf("is %q, it must be one of %s", s, strings.Join(allowed, ", ")))
	}
}

// count checks the number of items in a list field.
func (v validator) count(field string, n, minItems, maxItems int) {
	switch {
	case n < minItems && minItems == 1:
		v.failField(field, "is required and needs at least 1 item")
	case n < minItems:
		v.failField(field, fmt.Sprintf("has %d items, the minimum is %d", n, minItems))
	case n > maxItems:
		v.failField(field, fmt.Sprintf("has %d items, the maximum is %d", n, maxItems))
	}
}

// intRange checks an optional integer field, 1 to maxVal, where zero means
// "not set".
func (v validator) intRange(field string, n, maxVal int) {
	if n != 0 && (n < 1 || n > maxVal) {
		v.failField(field, fmt.Sprintf("is %d, it must be between 1 and %d", n, maxVal))
	}
}

// noLimit marks a list that has a minimum but no documented maximum.
const noLimit = math.MaxInt

const (
	maxBlockIDLen  = 255
	maxActionIDLen = 255
)

func (v validator) blockID(id string) {
	v.str("block_id", id, maxBlockIDLen)
}

func (v validator) actionID(id string) {
	v.str("action_id", id, maxActionIDLen)
}
