package blockkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Caller invokes a Slack Web API method. The client package implements it:
// it JSON-encodes args as the request body, decodes the response into out and
// returns an error when the response's "ok" is false.
type Caller interface {
	Call(ctx context.Context, method string, args any, out any) error
}

// MethodBlocksValidate is the Web API method Validate calls.
const MethodBlocksValidate = "blocks.validate"

// RemoteProblem is one problem blocks.validate reports.
type RemoteProblem struct {
	// Pointer is a JSON pointer to the invalid element, such as "/0/text/type".
	Pointer string `json:"pointer"`
	// Code is the error code, such as "failed_constraint".
	Code string `json:"code"`
	// Message describes the problem.
	Message string `json:"message"`
	// Constraint says what was expected; its shape depends on Code.
	Constraint json.RawMessage `json:"constraint,omitempty"`
}

// Path converts the JSON pointer into the path style of [ValidationError]:
// "/0/text/type" becomes "blocks[0].text.type".
func (p RemoteProblem) Path() string {
	var b strings.Builder

	b.WriteString("blocks")

	for seg := range strings.SplitSeq(strings.TrimPrefix(p.Pointer, "/"), "/") {
		seg = strings.NewReplacer("~1", "/", "~0", "~").Replace(seg)

		switch {
		case seg == "":
		case isIndex(seg):
			b.WriteString("[" + seg + "]")
		default:
			b.WriteString("." + seg)
		}
	}

	return b.String()
}

func isIndex(s string) bool {
	_, err := strconv.ParseUint(s, 10, 32)

	return err == nil
}

// RemoteError is what [Validate] returns when Slack rejects the blocks, or
// cannot check them.
type RemoteError struct {
	// Code is the "error" member of the response, such as "invalid_blocks".
	Code string
	// Problems lists what Slack found wrong with the payload.
	Problems []RemoteProblem
	// Messages holds response_metadata.messages.
	Messages []string

	cause error
}

// Error implements error.
func (e *RemoteError) Error() string {
	var b strings.Builder

	b.WriteString("blockkit: slack blocks.validate: ")

	if e.Code == "" {
		b.WriteString("not ok")
	} else {
		b.WriteString(e.Code)
	}

	for _, p := range e.Problems {
		b.WriteString("; " + p.Path() + ": " + p.Message)
	}

	for _, m := range e.Messages {
		b.WriteString("; " + m)
	}

	return b.String()
}

// Unwrap returns the error the [Caller] returned, if any.
func (e *RemoteError) Unwrap() error { return e.cause }

// Is reports whether target is [ErrInvalid]: Slack found problems in the
// payload itself.
func (e *RemoteError) Is(target error) bool {
	return target == ErrInvalid && len(e.Problems) > 0
}

type validateResponse struct {
	OK               bool            `json:"ok"`
	Error            string          `json:"error"`
	Errors           []RemoteProblem `json:"errors"`
	ResponseMetadata struct {
		Messages []string `json:"messages"`
	} `json:"response_metadata"`
}

var errNilCaller = errors.New("blockkit: nil Caller")

// Validate asks Slack to check blocks with the blocks.validate method, which
// holds the authoritative rules. It returns nil when Slack accepts them and a
// *[RemoteError] otherwise; the error matches [ErrInvalid] when Slack reported
// problems in the blocks. Errors the Caller returns without a Slack verdict,
// such as a transport failure, are returned wrapped.
func Validate(ctx context.Context, c Caller, blocks []Block) error {
	if c == nil {
		return errNilCaller
	}

	encoded, err := json.Marshal(Blocks(blocks))
	if err != nil {
		return fmt.Errorf("blockkit: encode blocks: %w", err)
	}

	var resp validateResponse

	callErr := c.Call(ctx, MethodBlocksValidate, map[string]string{"blocks": string(encoded)}, &resp)

	switch {
	case len(resp.Errors) > 0 || (!resp.OK && resp.Error != ""):
		return &RemoteError{Code: resp.Error, Problems: resp.Errors, Messages: resp.ResponseMetadata.Messages, cause: callErr}
	case callErr != nil:
		return fmt.Errorf("blockkit: call %s: %w", MethodBlocksValidate, callErr)
	case !resp.OK:
		return &RemoteError{}
	default:
		return nil
	}
}
