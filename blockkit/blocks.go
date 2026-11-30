package blockkit

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Block limits, in characters unless noted.
const (
	maxSectionTextLen   = 3000
	maxSectionFieldLen  = 2000
	maxSectionFields    = 10
	maxActionsElements  = 25
	maxContextElements  = 10
	maxHeaderTextLen    = 150
	maxImageAltLen      = 2000
	maxImageURLLen      = 3000
	maxImageTitleLen    = 2000
	maxInputLabelLen    = 2000
	maxInputHintLen     = 2000
	maxHeaderLevel      = 4
	maxTableRows        = 100
	maxTableColumns     = 20
	maxTableChars       = 10000
	maxMarkdownChars    = 12000
	videoLimitExclusive = 200
	authorLimitExclusiv = 50
)

// SectionBlock is the section block.
type SectionBlock struct {
	// Text is required unless Fields is set.
	Text    *TextObject `json:"text,omitempty"`
	BlockID string      `json:"block_id,omitempty"`
	// Fields renders in a compact two-column layout; required without Text.
	Fields    []*TextObject `json:"fields,omitempty"`
	Accessory Element       `json:"accessory,omitempty"`
	Expand    bool          `json:"expand,omitempty"`
}

// NewSection returns a section block with the given text.
func NewSection(text *TextObject) *SectionBlock { return &SectionBlock{Text: text} }

// WithBlockID sets the block_id.
func (b *SectionBlock) WithBlockID(id string) *SectionBlock { b.BlockID = id; return b }

// WithFields sets the compact text fields.
func (b *SectionBlock) WithFields(fields ...*TextObject) *SectionBlock {
	b.Fields = fields

	return b
}

// WithAccessory sets the accessory element.
func (b *SectionBlock) WithAccessory(e Element) *SectionBlock { b.Accessory = e; return b }

// WithExpand sets whether the text always expands.
func (b *SectionBlock) WithExpand(expand bool) *SectionBlock { b.Expand = expand; return b }

// BlockType returns "section".
func (b *SectionBlock) BlockType() string { return TypeSection }

// MarshalJSON encodes the block with its "type".
func (b *SectionBlock) MarshalJSON() ([]byte, error) {
	type plain SectionBlock

	return marshalTyped(TypeSection, (*plain)(b))
}

// UnmarshalJSON decodes the block, including its accessory by "type".
func (b *SectionBlock) UnmarshalJSON(data []byte) error {
	type plain SectionBlock

	aux := struct {
		*plain
		Accessory json.RawMessage `json:"accessory"`
	}{plain: (*plain)(b)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("blockkit: decode section: %w", err)
	}

	acc, err := decodeElement(aux.Accessory)
	if err != nil {
		return fmt.Errorf("accessory: %w", err)
	}

	b.Accessory = acc

	return nil
}

// Validate checks the block against the documented limits.
func (b *SectionBlock) Validate() error { return run(b) }

func (b *SectionBlock) validate(v validator) {
	if b.Text == nil && len(b.Fields) == 0 {
		v.fail("needs text or fields")
	}

	v.optText("text", b.Text, ruleAny(maxSectionTextLen))
	v.count("fields", len(b.Fields), 0, maxSectionFields)

	for i, f := range b.Fields {
		if f == nil {
			v.at("fields", i).fail("is null")

			continue
		}

		v.at("fields", i).textValue(f, ruleAny(maxSectionFieldLen))
	}

	v.blockID(b.BlockID)
	if b.Accessory != nil {
		v.element("accessory", b.Accessory, sectionAccessories)
	}
}

// ActionsBlock is the actions block.
type ActionsBlock struct {
	Elements Elements `json:"elements"`
	BlockID  string   `json:"block_id,omitempty"`
}

// NewActions returns an actions block holding the given elements.
func NewActions(elements ...Element) *ActionsBlock { return &ActionsBlock{Elements: elements} }

// WithBlockID sets the block_id.
func (b *ActionsBlock) WithBlockID(id string) *ActionsBlock { b.BlockID = id; return b }

// BlockType returns "actions".
func (b *ActionsBlock) BlockType() string { return TypeActions }

// MarshalJSON encodes the block with its "type".
func (b *ActionsBlock) MarshalJSON() ([]byte, error) {
	type plain ActionsBlock

	return marshalTyped(TypeActions, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *ActionsBlock) Validate() error { return run(b) }

func (b *ActionsBlock) validate(v validator) {
	v.count("elements", len(b.Elements), 1, maxActionsElements)
	v.blockID(b.BlockID)

	for i, e := range b.Elements {
		v.at("elements", i).element("", e, actionsElements)
	}
}

// ContextBlock is the context block.
type ContextBlock struct {
	// Elements holds image elements and text objects.
	Elements Elements `json:"elements"`
	BlockID  string   `json:"block_id,omitempty"`
}

// NewContext returns a context block holding the given elements.
func NewContext(elements ...Element) *ContextBlock { return &ContextBlock{Elements: elements} }

// WithBlockID sets the block_id.
func (b *ContextBlock) WithBlockID(id string) *ContextBlock { b.BlockID = id; return b }

// BlockType returns "context".
func (b *ContextBlock) BlockType() string { return TypeContext }

// MarshalJSON encodes the block with its "type".
func (b *ContextBlock) MarshalJSON() ([]byte, error) {
	type plain ContextBlock

	return marshalTyped(TypeContext, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *ContextBlock) Validate() error { return run(b) }

func (b *ContextBlock) validate(v validator) {
	v.count("elements", len(b.Elements), 1, maxContextElements)
	v.blockID(b.BlockID)

	for i, e := range b.Elements {
		v.at("elements", i).element("", e, contextElements)
	}
}

// DividerBlock is the divider block.
type DividerBlock struct {
	BlockID string `json:"block_id,omitempty"`
}

// NewDivider returns a divider block.
func NewDivider() *DividerBlock { return &DividerBlock{} }

// WithBlockID sets the block_id.
func (b *DividerBlock) WithBlockID(id string) *DividerBlock { b.BlockID = id; return b }

// BlockType returns "divider".
func (b *DividerBlock) BlockType() string { return TypeDivider }

// MarshalJSON encodes the block with its "type".
func (b *DividerBlock) MarshalJSON() ([]byte, error) {
	type plain DividerBlock

	return marshalTyped(TypeDivider, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *DividerBlock) Validate() error { return run(b) }

func (b *DividerBlock) validate(v validator) { v.blockID(b.BlockID) }

// FileBlock is the file block, which shows a remote file. Slack returns it
// when retrieving messages; apps cannot add it to surfaces directly.
type FileBlock struct {
	ExternalID string `json:"external_id"`
	// Source is always "remote".
	Source  string `json:"source"`
	BlockID string `json:"block_id,omitempty"`
}

// SourceRemote is the only documented source of a file block.
const SourceRemote = "remote"

// NewFile returns a file block for a remote file.
func NewFile(externalID string) *FileBlock {
	return &FileBlock{ExternalID: externalID, Source: SourceRemote}
}

// WithBlockID sets the block_id.
func (b *FileBlock) WithBlockID(id string) *FileBlock { b.BlockID = id; return b }

// BlockType returns "file".
func (b *FileBlock) BlockType() string { return TypeFile }

// MarshalJSON encodes the block with its "type".
func (b *FileBlock) MarshalJSON() ([]byte, error) {
	type plain FileBlock

	return marshalTyped(TypeFile, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *FileBlock) Validate() error { return run(b) }

func (b *FileBlock) validate(v validator) {
	v.required("external_id", b.ExternalID)
	v.required("source", b.Source)
	v.oneOf("source", b.Source, SourceRemote)
	v.blockID(b.BlockID)
}

// HeaderBlock is the header block.
type HeaderBlock struct {
	// Text must be plain_text.
	Text    *TextObject `json:"text"`
	BlockID string      `json:"block_id,omitempty"`
	// Level is the heading level, 1 to 4; zero leaves it unset.
	Level int `json:"level,omitempty"`
}

// NewHeader returns a header block with plain_text text.
func NewHeader(text string) *HeaderBlock { return &HeaderBlock{Text: NewPlainText(text)} }

// WithBlockID sets the block_id.
func (b *HeaderBlock) WithBlockID(id string) *HeaderBlock { b.BlockID = id; return b }

// WithLevel sets the heading level, 1 to 4.
func (b *HeaderBlock) WithLevel(level int) *HeaderBlock { b.Level = level; return b }

// BlockType returns "header".
func (b *HeaderBlock) BlockType() string { return TypeHeader }

// MarshalJSON encodes the block with its "type".
func (b *HeaderBlock) MarshalJSON() ([]byte, error) {
	type plain HeaderBlock

	return marshalTyped(TypeHeader, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *HeaderBlock) Validate() error { return run(b) }

func (b *HeaderBlock) validate(v validator) {
	v.reqText("text", b.Text, rulePlain(maxHeaderTextLen))
	v.blockID(b.BlockID)

	if b.Level != 0 && (b.Level < 1 || b.Level > maxHeaderLevel) {
		v.failField("level", fmt.Sprintf("is %d, it must be between 1 and %d", b.Level, maxHeaderLevel))
	}
}

// imageSource checks the image_url / slack_file pair of an image block or
// element.
func (v validator) imageSource(imageURL string, file *SlackFile) {
	v.str("image_url", imageURL, maxImageURLLen)

	switch {
	case imageURL == "" && file == nil:
		v.fail("needs image_url or slack_file")
	case imageURL != "" && file != nil:
		v.fail("takes image_url or slack_file, not both")
	case file != nil:
		file.validate(v.sub("slack_file"))
	}
}

// ImageBlock is the image block.
type ImageBlock struct {
	AltText   string      `json:"alt_text"`
	ImageURL  string      `json:"image_url,omitempty"`
	SlackFile *SlackFile  `json:"slack_file,omitempty"`
	Title     *TextObject `json:"title,omitempty"`
	BlockID   string      `json:"block_id,omitempty"`
}

// NewImage returns an image block for a publicly hosted image.
func NewImage(imageURL, altText string) *ImageBlock {
	return &ImageBlock{ImageURL: imageURL, AltText: altText}
}

// WithBlockID sets the block_id.
func (b *ImageBlock) WithBlockID(id string) *ImageBlock { b.BlockID = id; return b }

// WithTitle sets a plain_text title.
func (b *ImageBlock) WithTitle(title string) *ImageBlock { b.Title = NewPlainText(title); return b }

// BlockType returns "image".
func (b *ImageBlock) BlockType() string { return TypeImage }

// MarshalJSON encodes the block with its "type".
func (b *ImageBlock) MarshalJSON() ([]byte, error) {
	type plain ImageBlock

	return marshalTyped(TypeImage, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *ImageBlock) Validate() error { return run(b) }

func (b *ImageBlock) validate(v validator) {
	v.reqStr("alt_text", b.AltText, maxImageAltLen)
	v.imageSource(b.ImageURL, b.SlackFile)
	v.optText("title", b.Title, rulePlain(maxImageTitleLen))
	v.blockID(b.BlockID)
}

// InputBlock is the input block.
type InputBlock struct {
	// Label must be plain_text.
	Label   *TextObject `json:"label"`
	Element Element     `json:"element"`
	// DispatchAction asks for a block_actions payload on input; it cannot be
	// used with a file_input element.
	DispatchAction bool   `json:"dispatch_action,omitempty"`
	BlockID        string `json:"block_id,omitempty"`
	// Hint must be plain_text.
	Hint     *TextObject `json:"hint,omitempty"`
	Optional bool        `json:"optional,omitempty"`
}

// NewInput returns an input block with a plain_text label.
func NewInput(label string, element Element) *InputBlock {
	return &InputBlock{Label: NewPlainText(label), Element: element}
}

// WithBlockID sets the block_id.
func (b *InputBlock) WithBlockID(id string) *InputBlock { b.BlockID = id; return b }

// WithHint sets a plain_text hint.
func (b *InputBlock) WithHint(hint string) *InputBlock { b.Hint = NewPlainText(hint); return b }

// WithOptional sets whether the input may stay empty.
func (b *InputBlock) WithOptional(optional bool) *InputBlock { b.Optional = optional; return b }

// WithDispatchAction sets whether the element dispatches block_actions.
func (b *InputBlock) WithDispatchAction(dispatch bool) *InputBlock {
	b.DispatchAction = dispatch

	return b
}

// BlockType returns "input".
func (b *InputBlock) BlockType() string { return TypeInput }

// MarshalJSON encodes the block with its "type".
func (b *InputBlock) MarshalJSON() ([]byte, error) {
	type plain InputBlock

	return marshalTyped(TypeInput, (*plain)(b))
}

// UnmarshalJSON decodes the block, including its element by "type".
func (b *InputBlock) UnmarshalJSON(data []byte) error {
	type plain InputBlock

	aux := struct {
		*plain
		Element json.RawMessage `json:"element"`
	}{plain: (*plain)(b)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("blockkit: decode input: %w", err)
	}

	el, err := decodeElement(aux.Element)
	if err != nil {
		return fmt.Errorf("element: %w", err)
	}

	b.Element = el

	return nil
}

// Validate checks the block against the documented limits.
func (b *InputBlock) Validate() error { return run(b) }

func (b *InputBlock) validate(v validator) {
	v.reqText("label", b.Label, rulePlain(maxInputLabelLen))
	v.optText("hint", b.Hint, rulePlain(maxInputHintLen))
	v.blockID(b.BlockID)

	if b.Element == nil {
		v.failField("element", "is required")

		return
	}

	v.element("element", b.Element, inputElements)

	if b.DispatchAction && b.Element.ElementType() == TypeFileInput {
		v.failField("dispatch_action", "cannot be true with a file_input element")
	}
}

// MarkdownBlock is the markdown block. The cumulative limit for all markdown
// blocks in one payload is 12,000 characters.
type MarkdownBlock struct {
	Text string `json:"text"`
	// BlockID is ignored by Slack and not retained.
	BlockID string `json:"block_id,omitempty"`
}

// NewMarkdown returns a markdown block.
func NewMarkdown(text string) *MarkdownBlock { return &MarkdownBlock{Text: text} }

// WithBlockID sets the block_id.
func (b *MarkdownBlock) WithBlockID(id string) *MarkdownBlock { b.BlockID = id; return b }

// BlockType returns "markdown".
func (b *MarkdownBlock) BlockType() string { return TypeMarkdown }

// MarshalJSON encodes the block with its "type".
func (b *MarkdownBlock) MarshalJSON() ([]byte, error) {
	type plain MarkdownBlock

	return marshalTyped(TypeMarkdown, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *MarkdownBlock) Validate() error { return run(b) }

func (b *MarkdownBlock) validate(v validator) {
	v.reqStr("text", b.Text, maxMarkdownChars)
	v.blockID(b.BlockID)
}

// ColumnSetting describes one table column.
type ColumnSetting struct {
	// Align is "left" (the default), "center" or "right".
	Align     string `json:"align,omitempty"`
	IsWrapped bool   `json:"is_wrapped,omitempty"`
}

// TableCell is a table cell: [RawTextCell], a [RichTextBlock] or an
// [UnknownCell] (raw_number cells decode into one).
type TableCell interface {
	// CellType returns the cell's "type".
	CellType() string
	// Validate checks the cell.
	Validate() error
}

// RawTextCell is a table cell with plain text.
type RawTextCell struct {
	Text string `json:"text"`
}

// NewRawText returns a raw_text table cell.
func NewRawText(text string) *RawTextCell { return &RawTextCell{Text: text} }

// CellType returns "raw_text".
func (c *RawTextCell) CellType() string { return "raw_text" }

// MarshalJSON encodes the cell with its "type".
func (c *RawTextCell) MarshalJSON() ([]byte, error) {
	type plain RawTextCell

	return marshalTyped("raw_text", (*plain)(c))
}

// Validate checks that the text is present.
func (c *RawTextCell) Validate() error { return run(c) }

func (c *RawTextCell) validate(v validator) { v.required("text", c.Text) }

// UnknownCell holds a table cell this package does not model, such as
// raw_number. It marshals back to exactly the JSON it was decoded from.
type UnknownCell struct {
	Type string
	Raw  json.RawMessage
}

// CellType returns the cell's "type".
func (c *UnknownCell) CellType() string { return c.Type }

// Validate accepts the cell: its shape is not known here.
func (c *UnknownCell) Validate() error { return nil }

// MarshalJSON returns the stored JSON.
func (c *UnknownCell) MarshalJSON() ([]byte, error) {
	if len(c.Raw) == 0 {
		return marshalTyped(c.Type, struct{}{})
	}

	return c.Raw, nil
}

// CellType returns "rich_text".
func (b *RichTextBlock) CellType() string { return TypeRichText }

// TableRow is one row of a table.
type TableRow []TableCell

// UnmarshalJSON decodes a JSON array of cells, dispatching on "type".
func (r *TableRow) UnmarshalJSON(data []byte) error {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return fmt.Errorf("blockkit: decode table row: %w", err)
	}

	if raws == nil {
		*r = nil

		return nil
	}

	out := make(TableRow, 0, len(raws))

	for i, raw := range raws {
		cell, err := decodeCell(raw)
		if err != nil {
			return fmt.Errorf("cells[%d]: %w", i, err)
		}

		out = append(out, cell)
	}

	*r = out

	return nil
}

func decodeCell(raw json.RawMessage) (TableCell, error) {
	typ, err := peekType(raw)
	if err != nil {
		return nil, err
	}

	var cell TableCell

	switch typ {
	case "raw_text":
		cell = &RawTextCell{}
	case TypeRichText:
		cell = &RichTextBlock{}
	default:
		return &UnknownCell{Type: typ, Raw: append(json.RawMessage(nil), raw...)}, nil
	}

	if decodeErr := json.Unmarshal(raw, cell); decodeErr != nil {
		return nil, fmt.Errorf("blockkit: decode %s cell: %w", typ, decodeErr)
	}

	return cell, nil
}

// TableBlock is the table block.
type TableBlock struct {
	BlockID string `json:"block_id,omitempty"`
	// Rows holds at most 100 rows of at most 20 cells each.
	Rows []TableRow `json:"rows"`
	// ColumnSettings describes up to 20 leading columns; a nil entry keeps a
	// column's defaults.
	ColumnSettings []*ColumnSetting `json:"column_settings,omitempty"`
}

// NewTable returns a table block with the given rows.
func NewTable(rows ...TableRow) *TableBlock { return &TableBlock{Rows: rows} }

// WithBlockID sets the block_id.
func (b *TableBlock) WithBlockID(id string) *TableBlock { b.BlockID = id; return b }

// BlockType returns "table".
func (b *TableBlock) BlockType() string { return TypeTable }

// MarshalJSON encodes the block with its "type".
func (b *TableBlock) MarshalJSON() ([]byte, error) {
	type plain TableBlock

	return marshalTyped(TypeTable, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *TableBlock) Validate() error { return run(b) }

func (b *TableBlock) validate(v validator) {
	v.blockID(b.BlockID)
	v.count("rows", len(b.Rows), 1, maxTableRows)
	v.count("column_settings", len(b.ColumnSettings), 0, maxTableColumns)

	for i, row := range b.Rows {
		rv := v.at("rows", i)
		rv.count("", len(row), 1, maxTableColumns)

		for j, cell := range row {
			if cell == nil {
				rv.at("", j).fail("is null")

				continue
			}

			rv.sub("[" + strconv.Itoa(j) + "]").validateWith(cell)
		}
	}

	for i, cs := range b.ColumnSettings {
		if cs != nil {
			v.at("column_settings", i).oneOf("align", cs.Align, "left", "center", "right")
		}
	}

	if n := b.charCount(); n > maxTableChars {
		v.failf("cells hold %d characters, the maximum for a table is %d", n, maxTableChars)
	}
}

// charCount totals the text in the table's cells.
func (b *TableBlock) charCount() int {
	n := 0

	for _, row := range b.Rows {
		for _, cell := range row {
			switch c := cell.(type) {
			case *RawTextCell:
				n += charCount(c.Text)
			case *RichTextBlock:
				n += richTextChars(c.Elements)
			}
		}
	}

	return n
}

// VideoBlock is the video block.
type VideoBlock struct {
	AltText string `json:"alt_text"`
	// AuthorName must be shorter than 50 characters.
	AuthorName string `json:"author_name,omitempty"`
	BlockID    string `json:"block_id,omitempty"`
	// Description must be plain_text of fewer than 200 characters.
	Description     *TextObject `json:"description,omitempty"`
	ProviderIconURL string      `json:"provider_icon_url,omitempty"`
	ProviderName    string      `json:"provider_name,omitempty"`
	// Title must be plain_text of fewer than 200 characters.
	Title *TextObject `json:"title"`
	// TitleURL must be an HTTPS URL.
	TitleURL     string `json:"title_url,omitempty"`
	ThumbnailURL string `json:"thumbnail_url"`
	// VideoURL must be an HTTPS URL.
	VideoURL string `json:"video_url"`
}

// NewVideo returns a video block.
func NewVideo(title, altText, videoURL, thumbnailURL string) *VideoBlock {
	return &VideoBlock{Title: NewPlainText(title), AltText: altText, VideoURL: videoURL, ThumbnailURL: thumbnailURL}
}

// WithBlockID sets the block_id.
func (b *VideoBlock) WithBlockID(id string) *VideoBlock { b.BlockID = id; return b }

// BlockType returns "video".
func (b *VideoBlock) BlockType() string { return TypeVideo }

// MarshalJSON encodes the block with its "type".
func (b *VideoBlock) MarshalJSON() ([]byte, error) {
	type plain VideoBlock

	return marshalTyped(TypeVideo, (*plain)(b))
}

// Validate checks the block against the documented limits.
func (b *VideoBlock) Validate() error { return run(b) }

func (b *VideoBlock) validate(v validator) {
	v.required("alt_text", b.AltText)
	v.str("author_name", b.AuthorName, authorLimitExclusiv-1)
	v.reqText("title", b.Title, rulePlain(videoLimitExclusive-1))
	v.optText("description", b.Description, rulePlain(videoLimitExclusive-1))
	v.required("thumbnail_url", b.ThumbnailURL)
	v.required("video_url", b.VideoURL)
	v.https("video_url", b.VideoURL)
	v.https("title_url", b.TitleURL)
	v.blockID(b.BlockID)
}

// https checks that a non-empty URL uses the https scheme.
func (v validator) https(field, url string) {
	if url != "" && !strings.HasPrefix(strings.ToLower(url), "https://") {
		v.failField(field, "must be an HTTPS URL")
	}
}
