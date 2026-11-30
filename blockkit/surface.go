package blockkit

import (
	"fmt"
	"slices"
	"strconv"
)

// Surface is a place blocks can appear.
type Surface int

// Surfaces that carry blocks.
const (
	// SurfaceMessage is a message, with at most 50 blocks.
	SurfaceMessage Surface = iota + 1
	// SurfaceModal is a modal view, with at most 100 blocks.
	SurfaceModal
	// SurfaceHomeTab is an App Home tab view, with at most 100 blocks.
	SurfaceHomeTab
)

// Block limits per surface.
const (
	maxMessageBlocks = 50
	maxViewBlocks    = 100
)

// String returns the surface's name.
func (s Surface) String() string {
	switch s {
	case SurfaceMessage:
		return "message"
	case SurfaceModal:
		return "modal"
	case SurfaceHomeTab:
		return "home tab"
	default:
		return "surface(" + strconv.Itoa(int(s)) + ")"
	}
}

func (s Surface) maxBlocks() int {
	if s == SurfaceMessage {
		return maxMessageBlocks
	}

	return maxViewBlocks
}

// blockSurfaces lists where the blocks that are not usable everywhere may
// appear. Blocks not listed here are allowed on every surface.
var blockSurfaces = map[string][]Surface{
	TypeFile:     {SurfaceMessage},
	TypeMarkdown: {SurfaceMessage},
	TypeTable:    {SurfaceMessage, SurfaceHomeTab},
}

// elementSurfaces lists where the elements that are not usable everywhere may
// appear. Elements not listed here are allowed on every surface.
var elementSurfaces = map[string][]Surface{
	TypeDatetimePicker: {SurfaceMessage, SurfaceModal},
	TypeEmailInput:     {SurfaceModal},
	TypeFileInput:      {SurfaceModal},
	TypeNumberInput:    {SurfaceModal},
	TypeURLInput:       {SurfaceModal},
	TypeRichTextInput:  {SurfaceModal, SurfaceHomeTab},
	TypeWorkflowButton: {SurfaceMessage},
}

// ValidateBlocks checks blocks as they would appear on a surface: the
// surface's block limit (50 for a message, 100 for a modal or Home tab),
// which blocks and elements the surface accepts, the cumulative character
// limits (12,000 for markdown blocks and 10,000 for table cells in one
// payload), and each block's own [Block.Validate] rules. Paths start with
// "blocks[i]".
func ValidateBlocks(surface Surface, blocks []Block) error {
	v := newValidator()
	v.blocks(surface, blocks)

	return v.err()
}

func (v validator) blocks(s Surface, blocks []Block) {
	switch s {
	case SurfaceMessage, SurfaceModal, SurfaceHomeTab:
	default:
		v.sub("blocks").fail("surface is not known")

		return
	}

	v.sub("blocks").count("", len(blocks), 0, s.maxBlocks())

	markdown, table := 0, 0

	for i, b := range blocks {
		bv := v.at("blocks", i)

		if b == nil {
			bv.fail("is null")

			continue
		}

		bv.blockOnSurface(s, b)

		switch x := b.(type) {
		case *MarkdownBlock:
			markdown += charCount(x.Text)
		case *TableBlock:
			table += x.charCount()
		}
	}

	if markdown > maxMarkdownChars {
		v.sub("blocks").failf("markdown blocks hold %d characters in all, the maximum is %d", markdown, maxMarkdownChars)
	}

	if table > maxTableChars {
		v.sub("blocks").failf("table cells hold %d characters in all, the maximum is %d", table, maxTableChars)
	}
}

// blockOnSurface checks one block, and the elements inside it, for s.
func (v validator) blockOnSurface(s Surface, b Block) {
	if allowed, ok := blockSurfaces[b.BlockType()]; ok && !slices.Contains(allowed, s) {
		v.fail(fmt.Sprintf("a %s block is not allowed in a %s", b.BlockType(), s))

		return
	}

	v.validateWith(b)

	for _, c := range childElements(b) {
		if allowed, ok := elementSurfaces[c.element.ElementType()]; ok && !slices.Contains(allowed, s) {
			v.sub(c.path).fail(fmt.Sprintf("a %s element is not allowed in a %s", c.element.ElementType(), s))
		}
	}
}

type childElement struct {
	path    string
	element Element
}

// childElements returns the interactive elements held directly by a block.
func childElements(b Block) []childElement {
	var out []childElement

	switch x := b.(type) {
	case *SectionBlock:
		if x.Accessory != nil {
			out = append(out, childElement{"accessory", x.Accessory})
		}
	case *ActionsBlock:
		for i, e := range x.Elements {
			if e != nil {
				out = append(out, childElement{"elements[" + strconv.Itoa(i) + "]", e})
			}
		}
	case *InputBlock:
		if x.Element != nil {
			out = append(out, childElement{"element", x.Element})
		}
	}

	return out
}

// View types.
const (
	// ViewModal is the type of a modal view.
	ViewModal = "modal"
	// ViewHome is the type of an App Home tab view.
	ViewHome = "home"
)

// View limits, in characters.
const (
	maxViewTitleLen    = 24
	maxViewButtonLen   = 24
	maxPrivateMetadata = 3000
	maxCallbackIDLen   = 255
)

// View is a modal or Home tab view. Build one with [NewModal] or
// [NewHomeTab].
type View struct {
	// Type is "modal" or "home".
	Type string `json:"type"`
	// Title is required for a modal: plain_text of at most 24 characters.
	Title  *TextObject `json:"title,omitempty"`
	Blocks Blocks      `json:"blocks"`
	// Close is plain_text of at most 24 characters.
	Close *TextObject `json:"close,omitempty"`
	// Submit is plain_text of at most 24 characters; a modal with an input
	// block needs it.
	Submit *TextObject `json:"submit,omitempty"`
	// PrivateMetadata is sent back to the app; at most 3000 characters.
	PrivateMetadata string `json:"private_metadata,omitempty"`
	// CallbackID identifies the view; at most 255 characters.
	CallbackID    string `json:"callback_id,omitempty"`
	ClearOnClose  bool   `json:"clear_on_close,omitempty"`
	NotifyOnClose bool   `json:"notify_on_close,omitempty"`
	// ExternalID must be unique among all views of a team.
	ExternalID     string `json:"external_id,omitempty"`
	SubmitDisabled bool   `json:"submit_disabled,omitempty"`
}

// NewModal returns a modal view with a plain_text title.
func NewModal(title string) *View {
	return &View{Type: ViewModal, Title: NewPlainText(title), Blocks: Blocks{}}
}

// NewHomeTab returns an App Home tab view.
func NewHomeTab() *View {
	return &View{Type: ViewHome, Blocks: Blocks{}}
}

// WithBlocks appends blocks.
func (w *View) WithBlocks(blocks ...Block) *View { w.Blocks = append(w.Blocks, blocks...); return w }

// WithSubmit sets a plain_text submit button label.
func (w *View) WithSubmit(text string) *View { w.Submit = NewPlainText(text); return w }

// WithClose sets a plain_text close button label.
func (w *View) WithClose(text string) *View { w.Close = NewPlainText(text); return w }

// WithCallbackID sets the callback_id.
func (w *View) WithCallbackID(id string) *View { w.CallbackID = id; return w }

// WithPrivateMetadata sets the private_metadata.
func (w *View) WithPrivateMetadata(s string) *View { w.PrivateMetadata = s; return w }

// WithExternalID sets the external_id.
func (w *View) WithExternalID(id string) *View { w.ExternalID = id; return w }

// Surface returns the surface the view's type stands for, or zero when the
// type is not "modal" or "home".
func (w *View) Surface() Surface {
	switch w.Type {
	case ViewModal:
		return SurfaceModal
	case ViewHome:
		return SurfaceHomeTab
	default:
		return 0
	}
}

// Validate checks the view and its blocks. Paths are relative to the view, so
// a block problem reads "blocks[2].text".
func (w *View) Validate() error { return run(w) }

func (w *View) validate(v validator) {
	s := w.Surface()
	if s == 0 {
		v.failField("type", fmt.Sprintf("is %q, it must be %q or %q", w.Type, ViewModal, ViewHome))

		return
	}

	if s == SurfaceModal {
		v.reqText("title", w.Title, rulePlain(maxViewTitleLen))
		v.optText("close", w.Close, rulePlain(maxViewButtonLen))
		v.optText("submit", w.Submit, rulePlain(maxViewButtonLen))

		if w.Submit == nil && slices.ContainsFunc(w.Blocks, isInput) {
			v.failField("submit", "is required when an input block is present")
		}
	}

	v.str("private_metadata", w.PrivateMetadata, maxPrivateMetadata)
	v.str("callback_id", w.CallbackID, maxCallbackIDLen)

	if len(w.Blocks) == 0 {
		v.failField("blocks", "is required and needs at least 1 block")

		return
	}

	v.blocks(s, w.Blocks)
}

func isInput(b Block) bool {
	return b != nil && b.BlockType() == TypeInput
}
