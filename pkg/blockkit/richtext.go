package blockkit

// RichTextBlock is the rich_text block. It is also a table cell.
type RichTextBlock struct {
	// Elements holds rich_text_section, rich_text_list,
	// rich_text_preformatted and rich_text_quote elements.
	Elements Elements `json:"elements"`
	BlockID  string   `json:"block_id,omitempty"`
}

// NewRichText returns a rich_text block holding the given elements.
func NewRichText(elements ...Element) *RichTextBlock { return &RichTextBlock{Elements: elements} }

// WithBlockID sets the block_id.
func (b *RichTextBlock) WithBlockID(id string) *RichTextBlock { b.BlockID = id; return b }

// BlockType returns "rich_text".
func (b *RichTextBlock) BlockType() string { return TypeRichText }

// MarshalJSON encodes the block with its "type".
func (b *RichTextBlock) MarshalJSON() ([]byte, error) {
	type plain RichTextBlock

	return marshalTyped(TypeRichText, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *RichTextBlock) Validate() error { return run(b) }

var (
	richTextContainers = setOf(TypeRichTextSection, TypeRichTextList, TypeRichTextPreformatted, TypeRichTextQuote)
	richTextInline     = setOf(
		TypeText, TypeLink, TypeEmoji, TypeUser, TypeUsergroup, TypeChannel, TypeBroadcast, TypeDate, TypeColor,
	)
	richTextCode = setOf(TypeText, TypeLink)
)

func (b *RichTextBlock) validate(v validator) {
	v.blockID(b.BlockID)
	v.richElements(b.Elements, richTextContainers)
}

// richElements checks a required list of rich text elements.
func (v validator) richElements(elements Elements, allowed elementSet) {
	v.count("elements", len(elements), 1, noLimit)

	for i, e := range elements {
		v.at("elements", i).element("", e, allowed)
	}
}

// richTextChars totals the text a list of rich text elements shows.
func richTextChars(elements Elements) int {
	n := 0

	for _, e := range elements {
		switch x := e.(type) {
		case *TextElement:
			n += charCount(x.Text)
		case *LinkElement:
			n += charCount(x.Text)
		case *RichTextSection:
			n += richTextChars(x.Elements)
		case *RichTextQuote:
			n += richTextChars(x.Elements)
		case *RichTextPreformatted:
			n += richTextChars(x.Elements)
		case *RichTextList:
			for _, s := range x.Elements {
				n += richTextChars(s.Elements)
			}
		}
	}

	return n
}

// RichTextSection is the rich_text_section element.
type RichTextSection struct {
	Elements Elements `json:"elements"`
}

// NewRichTextSection returns a rich_text_section holding inline elements.
func NewRichTextSection(elements ...Element) *RichTextSection {
	return &RichTextSection{Elements: elements}
}

// ElementType returns "rich_text_section".
func (e *RichTextSection) ElementType() string { return TypeRichTextSection }

// MarshalJSON encodes the element with its "type".
func (e *RichTextSection) MarshalJSON() ([]byte, error) {
	type plain RichTextSection

	return marshalTyped(TypeRichTextSection, (*plain)(e))
}

// Validate checks the element.
func (e *RichTextSection) Validate() error { return run(e) }

func (e *RichTextSection) validate(v validator) {
	v.richElements(e.Elements, richTextInline)
}

// RichTextList is the rich_text_list element.
type RichTextList struct {
	// Style is "bullet" or "ordered".
	Style    string             `json:"style"`
	Elements []*RichTextSection `json:"elements"`
	// Indent is the sub-list indent level.
	Indent *int `json:"indent,omitempty"`
	// Offset shifts the number of the first item of an ordered list.
	Offset *int `json:"offset,omitempty"`
	// Border turns the border on (1) or off (0).
	Border *int `json:"border,omitempty"`
}

// Rich text list styles.
const (
	// ListBullet is a bulleted list.
	ListBullet = "bullet"
	// ListOrdered is a numbered list.
	ListOrdered = "ordered"
)

// NewRichTextList returns a list with the given style and items.
func NewRichTextList(style string, items ...*RichTextSection) *RichTextList {
	return &RichTextList{Style: style, Elements: items}
}

// ElementType returns "rich_text_list".
func (e *RichTextList) ElementType() string { return TypeRichTextList }

// MarshalJSON encodes the element with its "type".
func (e *RichTextList) MarshalJSON() ([]byte, error) {
	type plain RichTextList

	return marshalTyped(TypeRichTextList, (*plain)(e))
}

// Validate checks the element.
func (e *RichTextList) Validate() error { return run(e) }

func (e *RichTextList) validate(v validator) {
	v.required("style", e.Style)
	v.oneOf("style", e.Style, ListBullet, ListOrdered)
	v.count("elements", len(e.Elements), 1, noLimit)

	for i, s := range e.Elements {
		if s == nil {
			v.at("elements", i).fail("is null")

			continue
		}

		s.validate(v.at("elements", i))
	}
}

// RichTextPreformatted is the rich_text_preformatted element.
type RichTextPreformatted struct {
	// Elements holds text and link elements.
	Elements Elements `json:"elements"`
	Border   *int     `json:"border,omitempty"`
	// Language names the code's language for syntax highlighting.
	Language string `json:"language,omitempty"`
}

// NewRichTextPreformatted returns a code block holding text and link elements.
func NewRichTextPreformatted(elements ...Element) *RichTextPreformatted {
	return &RichTextPreformatted{Elements: elements}
}

// ElementType returns "rich_text_preformatted".
func (e *RichTextPreformatted) ElementType() string { return TypeRichTextPreformatted }

// MarshalJSON encodes the element with its "type".
func (e *RichTextPreformatted) MarshalJSON() ([]byte, error) {
	type plain RichTextPreformatted

	return marshalTyped(TypeRichTextPreformatted, (*plain)(e))
}

// Validate checks the element.
func (e *RichTextPreformatted) Validate() error { return run(e) }

func (e *RichTextPreformatted) validate(v validator) {
	v.richElements(e.Elements, richTextCode)
}

// RichTextQuote is the rich_text_quote element.
type RichTextQuote struct {
	Elements Elements `json:"elements"`
	Border   *int     `json:"border,omitempty"`
}

// NewRichTextQuote returns a quote holding inline elements.
func NewRichTextQuote(elements ...Element) *RichTextQuote {
	return &RichTextQuote{Elements: elements}
}

// ElementType returns "rich_text_quote".
func (e *RichTextQuote) ElementType() string { return TypeRichTextQuote }

// MarshalJSON encodes the element with its "type".
func (e *RichTextQuote) MarshalJSON() ([]byte, error) {
	type plain RichTextQuote

	return marshalTyped(TypeRichTextQuote, (*plain)(e))
}

// Validate checks the element.
func (e *RichTextQuote) Validate() error { return run(e) }

func (e *RichTextQuote) validate(v validator) {
	v.richElements(e.Elements, richTextInline)
}

// TextStyle holds the optional boolean style properties of rich text
// elements. Which of them an element honours is documented per element.
type TextStyle struct {
	Bold            bool `json:"bold,omitempty"`
	Code            bool `json:"code,omitempty"`
	Italic          bool `json:"italic,omitempty"`
	Strike          bool `json:"strike,omitempty"`
	Highlight       bool `json:"highlight,omitempty"`
	ClientHighlight bool `json:"client_highlight,omitempty"`
	Underline       bool `json:"underline,omitempty"`
	Unlink          bool `json:"unlink,omitempty"`
}

// TextElement is the rich text "text" element.
type TextElement struct {
	Text  string     `json:"text"`
	Style *TextStyle `json:"style,omitempty"`
}

// NewTextElement returns a rich text "text" element.
func NewTextElement(text string) *TextElement { return &TextElement{Text: text} }

// WithStyle sets the style.
func (e *TextElement) WithStyle(style TextStyle) *TextElement { e.Style = &style; return e }

// ElementType returns "text".
func (e *TextElement) ElementType() string { return TypeText }

// MarshalJSON encodes the element with its "type".
func (e *TextElement) MarshalJSON() ([]byte, error) {
	type plain TextElement

	return marshalTyped(TypeText, (*plain)(e))
}

// Validate checks the element.
func (e *TextElement) Validate() error { return run(e) }

func (e *TextElement) validate(v validator) { v.required("text", e.Text) }

// LinkElement is the rich text link element.
type LinkElement struct {
	URL string `json:"url"`
	// Text is shown instead of the URL.
	Text       string     `json:"text,omitempty"`
	Unsafe     bool       `json:"unsafe,omitempty"`
	FromLLM    bool       `json:"from_llm,omitempty"`
	IsSlackURL bool       `json:"is_slack_url,omitempty"`
	Truncated  bool       `json:"truncated,omitempty"`
	Style      *TextStyle `json:"style,omitempty"`
}

// NewLinkElement returns a link; text may be empty to show the URL.
func NewLinkElement(url, text string) *LinkElement { return &LinkElement{URL: url, Text: text} }

// ElementType returns "link".
func (e *LinkElement) ElementType() string { return TypeLink }

// MarshalJSON encodes the element with its "type".
func (e *LinkElement) MarshalJSON() ([]byte, error) {
	type plain LinkElement

	return marshalTyped(TypeLink, (*plain)(e))
}

// Validate checks the element.
func (e *LinkElement) Validate() error { return run(e) }

func (e *LinkElement) validate(v validator) { v.required("url", e.URL) }

// EmojiElement is the rich text emoji element.
type EmojiElement struct {
	// Name is the emoji name, such as "wave" or "wave::skin-tone-2".
	Name string `json:"name"`
	// Unicode is the emoji's unicode code point, where applicable.
	Unicode string `json:"unicode,omitempty"`
}

// NewEmojiElement returns an emoji element.
func NewEmojiElement(name string) *EmojiElement { return &EmojiElement{Name: name} }

// ElementType returns "emoji".
func (e *EmojiElement) ElementType() string { return TypeEmoji }

// MarshalJSON encodes the element with its "type".
func (e *EmojiElement) MarshalJSON() ([]byte, error) {
	type plain EmojiElement

	return marshalTyped(TypeEmoji, (*plain)(e))
}

// Validate checks the element.
func (e *EmojiElement) Validate() error { return run(e) }

func (e *EmojiElement) validate(v validator) { v.required("name", e.Name) }

// UserElement is the rich text user mention element.
type UserElement struct {
	UserID  string     `json:"user_id"`
	Style   *TextStyle `json:"style,omitempty"`
	FromLLM bool       `json:"from_llm,omitempty"`
}

// NewUserElement returns a user mention.
func NewUserElement(userID string) *UserElement { return &UserElement{UserID: userID} }

// ElementType returns "user".
func (e *UserElement) ElementType() string { return TypeUser }

// MarshalJSON encodes the element with its "type".
func (e *UserElement) MarshalJSON() ([]byte, error) {
	type plain UserElement

	return marshalTyped(TypeUser, (*plain)(e))
}

// Validate checks the element.
func (e *UserElement) Validate() error { return run(e) }

func (e *UserElement) validate(v validator) { v.required("user_id", e.UserID) }

// UsergroupElement is the rich text user group mention element.
type UsergroupElement struct {
	UsergroupID string     `json:"usergroup_id"`
	Style       *TextStyle `json:"style,omitempty"`
}

// NewUsergroupElement returns a user group mention.
func NewUsergroupElement(usergroupID string) *UsergroupElement {
	return &UsergroupElement{UsergroupID: usergroupID}
}

// ElementType returns "usergroup".
func (e *UsergroupElement) ElementType() string { return TypeUsergroup }

// MarshalJSON encodes the element with its "type".
func (e *UsergroupElement) MarshalJSON() ([]byte, error) {
	type plain UsergroupElement

	return marshalTyped(TypeUsergroup, (*plain)(e))
}

// Validate checks the element.
func (e *UsergroupElement) Validate() error { return run(e) }

func (e *UsergroupElement) validate(v validator) { v.required("usergroup_id", e.UsergroupID) }

// ChannelElement is the rich text channel mention element.
type ChannelElement struct {
	ChannelID string `json:"channel_id"`
	// TabID is the ID of a specific channel tab.
	TabID   string     `json:"tab_id,omitempty"`
	Style   *TextStyle `json:"style,omitempty"`
	FromLLM bool       `json:"from_llm,omitempty"`
}

// NewChannelElement returns a channel mention.
func NewChannelElement(channelID string) *ChannelElement {
	return &ChannelElement{ChannelID: channelID}
}

// ElementType returns "channel".
func (e *ChannelElement) ElementType() string { return TypeChannel }

// MarshalJSON encodes the element with its "type".
func (e *ChannelElement) MarshalJSON() ([]byte, error) {
	type plain ChannelElement

	return marshalTyped(TypeChannel, (*plain)(e))
}

// Validate checks the element.
func (e *ChannelElement) Validate() error { return run(e) }

func (e *ChannelElement) validate(v validator) { v.required("channel_id", e.ChannelID) }

// Broadcast ranges.
const (
	// BroadcastHere notifies the active members of a channel.
	BroadcastHere = "here"
	// BroadcastChannel notifies all members of a channel.
	BroadcastChannel = "channel"
	// BroadcastEveryone notifies everyone in the #general channel.
	BroadcastEveryone = "everyone"
)

// BroadcastElement is the rich text broadcast element.
type BroadcastElement struct {
	// Range is "here", "channel" or "everyone".
	Range string     `json:"range"`
	Style *TextStyle `json:"style,omitempty"`
}

// NewBroadcastElement returns a broadcast mention with the given range.
func NewBroadcastElement(rng string) *BroadcastElement { return &BroadcastElement{Range: rng} }

// ElementType returns "broadcast".
func (e *BroadcastElement) ElementType() string { return TypeBroadcast }

// MarshalJSON encodes the element with its "type".
func (e *BroadcastElement) MarshalJSON() ([]byte, error) {
	type plain BroadcastElement

	return marshalTyped(TypeBroadcast, (*plain)(e))
}

// Validate checks the element.
func (e *BroadcastElement) Validate() error { return run(e) }

func (e *BroadcastElement) validate(v validator) {
	v.required("range", e.Range)
	v.oneOf("range", e.Range, BroadcastHere, BroadcastChannel, BroadcastEveryone)
}

// DateElement is the rich text date element.
type DateElement struct {
	// Timestamp is a Unix timestamp in seconds.
	Timestamp int64 `json:"timestamp"`
	// Format is a template such as "{date_num} at {time}".
	Format   string `json:"format"`
	Timezone string `json:"timezone,omitempty"`
	URL      string `json:"url,omitempty"`
	// Fallback is shown when the date cannot be displayed.
	Fallback string     `json:"fallback,omitempty"`
	Style    *TextStyle `json:"style,omitempty"`
}

// NewDateElement returns a date element.
func NewDateElement(timestamp int64, format string) *DateElement {
	return &DateElement{Timestamp: timestamp, Format: format}
}

// ElementType returns "date".
func (e *DateElement) ElementType() string { return TypeDate }

// MarshalJSON encodes the element with its "type".
func (e *DateElement) MarshalJSON() ([]byte, error) {
	type plain DateElement

	return marshalTyped(TypeDate, (*plain)(e))
}

// Validate checks the element.
func (e *DateElement) Validate() error { return run(e) }

func (e *DateElement) validate(v validator) {
	if e.Timestamp == 0 {
		v.failField("timestamp", "is required")
	}

	v.required("format", e.Format)
}

// ColorElement is the rich text color element.
type ColorElement struct {
	// Value is a hex color such as "#ff0000".
	Value string     `json:"value"`
	Style *TextStyle `json:"style,omitempty"`
}

// NewColorElement returns a color swatch.
func NewColorElement(value string) *ColorElement { return &ColorElement{Value: value} }

// ElementType returns "color".
func (e *ColorElement) ElementType() string { return TypeColor }

// MarshalJSON encodes the element with its "type".
func (e *ColorElement) MarshalJSON() ([]byte, error) {
	type plain ColorElement

	return marshalTyped(TypeColor, (*plain)(e))
}

// Validate checks the element.
func (e *ColorElement) Validate() error { return run(e) }

func (e *ColorElement) validate(v validator) { v.required("value", e.Value) }
