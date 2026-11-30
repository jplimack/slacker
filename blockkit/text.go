package blockkit

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Text object formats.
const (
	// TextPlain is the plain_text format.
	TextPlain = "plain_text"
	// TextMrkdwn is Slack's mrkdwn format.
	TextMrkdwn = "mrkdwn"
)

const maxTextLen = 3000

// TextObject is the text composition object. It is also an [Element], because
// context blocks accept text objects next to image elements.
type TextObject struct {
	Type string `json:"type"`
	Text string `json:"text"`
	// Emoji escapes emoji in the colon format; plain_text only.
	Emoji bool `json:"emoji,omitempty"`
	// Verbatim turns off automatic link and mention parsing; mrkdwn only.
	Verbatim bool `json:"verbatim,omitempty"`
}

// NewPlainText returns a plain_text object.
func NewPlainText(text string) *TextObject {
	return &TextObject{Type: TextPlain, Text: text}
}

// NewMrkdwn returns an mrkdwn object.
func NewMrkdwn(text string) *TextObject {
	return &TextObject{Type: TextMrkdwn, Text: text}
}

// WithEmoji sets emoji escaping (plain_text only).
func (t *TextObject) WithEmoji(emoji bool) *TextObject {
	t.Emoji = emoji

	return t
}

// WithVerbatim sets verbatim mode (mrkdwn only).
func (t *TextObject) WithVerbatim(verbatim bool) *TextObject {
	t.Verbatim = verbatim

	return t
}

// ElementType returns the text format, "plain_text" or "mrkdwn".
func (t *TextObject) ElementType() string { return t.Type }

// Validate checks the object against the general text limit of 3000
// characters. Fields that document a shorter limit are checked by the type
// that holds them.
func (t *TextObject) Validate() error { return run(t) }

func (t *TextObject) validate(v validator) {
	v.textValue(t, textRule{maxLen: maxTextLen})
}

// textRule is the constraint a field puts on a text object.
type textRule struct {
	maxLen    int
	plainOnly bool
}

func rulePlain(maxLen int) textRule { return textRule{maxLen: maxLen, plainOnly: true} }

func ruleAny(maxLen int) textRule { return textRule{maxLen: maxLen} }

// textValue checks t at the validator's own path.
func (v validator) textValue(t *TextObject, r textRule) {
	switch t.Type {
	case TextPlain:
		if t.Verbatim {
			v.failField("verbatim", "is only usable with mrkdwn text")
		}
	case TextMrkdwn:
		if r.plainOnly {
			v.failField("type", "must be plain_text here")
		}

		if t.Emoji {
			v.failField("emoji", "is only usable with plain_text text")
		}
	default:
		v.failField("type", fmt.Sprintf("is %q, it must be plain_text or mrkdwn", t.Type))
	}

	v.reqStr("text", t.Text, r.maxLen)
}

// reqText checks a required text object field.
func (v validator) reqText(field string, t *TextObject, r textRule) {
	if t == nil {
		v.failField(field, "is required")

		return
	}

	v.sub(field).textValue(t, r)
}

// optText checks an optional text object field.
func (v validator) optText(field string, t *TextObject, r textRule) {
	if t != nil {
		v.sub(field).textValue(t, r)
	}
}

// marshalTyped encodes v, which must marshal to a JSON object, with "type" as
// its first member.
func marshalTyped(typ string, v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("blockkit: marshal %s: %w", typ, err)
	}

	head := `{"type":` + strconv.Quote(typ)
	if len(b) <= len("{}") {
		return []byte(head + "}"), nil
	}

	return append([]byte(head+","), b[1:]...), nil
}
