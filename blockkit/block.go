package blockkit

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Block type names, the value of the "type" member of a block.
const (
	TypeActions  = "actions"
	TypeContext  = "context"
	TypeDivider  = "divider"
	TypeFile     = "file"
	TypeHeader   = "header"
	TypeImage    = "image"
	TypeInput    = "input"
	TypeMarkdown = "markdown"
	TypeRichText = "rich_text"
	TypeSection  = "section"
	TypeTable    = "table"
	TypeVideo    = "video"
)

// Block is a Block Kit layout block. Every block in this package is a pointer
// to an exported struct; [UnknownBlock] carries blocks of types this package
// does not model.
type Block interface {
	// BlockType returns the value of the block's "type" member.
	BlockType() string
	// Validate checks required fields and documented limits. Paths in the
	// returned [ValidationError] values are relative to the block.
	Validate() error
}

// Blocks is a list of blocks that decodes each entry by its "type".
type Blocks []Block

// UnmarshalJSON decodes a JSON array of blocks.
func (bs *Blocks) UnmarshalJSON(data []byte) error {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return fmt.Errorf("blockkit: decode blocks: %w", err)
	}

	if raws == nil {
		*bs = nil

		return nil
	}

	out := make(Blocks, 0, len(raws))

	for i, raw := range raws {
		b, err := decodeTyped(raw, blockFactories, newUnknownBlock)
		if err != nil {
			return fmt.Errorf("blocks[%d]: %w", i, err)
		}

		out = append(out, b)
	}

	*bs = out

	return nil
}

// UnmarshalBlocks decodes a JSON array of blocks, dispatching on each "type".
func UnmarshalBlocks(data []byte) ([]Block, error) {
	var bs Blocks
	if err := bs.UnmarshalJSON(data); err != nil {
		return nil, err
	}

	return bs, nil
}

// UnknownBlock holds a block whose type this package does not model. It
// marshals back to exactly the JSON it was decoded from.
type UnknownBlock struct {
	Type string
	Raw  json.RawMessage
}

func newUnknownBlock(typ string, raw json.RawMessage) Block {
	return &UnknownBlock{Type: typ, Raw: slices.Clone(raw)}
}

// BlockType returns the block's "type".
func (b *UnknownBlock) BlockType() string { return b.Type }

// Validate accepts the block: its shape is not known here.
func (b *UnknownBlock) Validate() error { return nil }

// MarshalJSON returns the stored JSON.
func (b *UnknownBlock) MarshalJSON() ([]byte, error) {
	if len(b.Raw) == 0 {
		return marshalTyped(b.Type, struct{}{})
	}

	return b.Raw, nil
}

// UnmarshalJSON stores the JSON and reads its "type".
func (b *UnknownBlock) UnmarshalJSON(data []byte) error {
	typ, err := peekType(data)
	if err != nil {
		return err
	}

	b.Type, b.Raw = typ, slices.Clone(data)

	return nil
}

var errMissingType = errors.New("blockkit: object has no \"type\"")

func peekType(raw []byte) (string, error) {
	var head struct {
		Type string `json:"type"`
	}

	if err := json.Unmarshal(raw, &head); err != nil {
		return "", fmt.Errorf("blockkit: read type: %w", err)
	}

	if head.Type == "" {
		return "", errMissingType
	}

	return head.Type, nil
}

// decodeTyped decodes raw into the value its "type" selects, or into the
// unknown form when the type has no factory.
func decodeTyped[T any](raw json.RawMessage, factories map[string]func() T, unknown func(string, json.RawMessage) T) (T, error) {
	var zero T

	typ, err := peekType(raw)
	if err != nil {
		return zero, err
	}

	factory, ok := factories[typ]
	if !ok {
		return unknown(typ, raw), nil
	}

	x := factory()
	if decodeErr := json.Unmarshal(raw, x); decodeErr != nil {
		return zero, fmt.Errorf("blockkit: decode %s: %w", typ, decodeErr)
	}

	return x, nil
}

var blockFactories = map[string]func() Block{
	TypeActions:  func() Block { return &ActionsBlock{} },
	TypeContext:  func() Block { return &ContextBlock{} },
	TypeDivider:  func() Block { return &DividerBlock{} },
	TypeFile:     func() Block { return &FileBlock{} },
	TypeHeader:   func() Block { return &HeaderBlock{} },
	TypeImage:    func() Block { return &ImageBlock{} },
	TypeInput:    func() Block { return &InputBlock{} },
	TypeMarkdown: func() Block { return &MarkdownBlock{} },
	TypeRichText: func() Block { return &RichTextBlock{} },
	TypeSection:  func() Block { return &SectionBlock{} },
	TypeTable:    func() Block { return &TableBlock{} },
	TypeVideo:    func() Block { return &VideoBlock{} },
}
