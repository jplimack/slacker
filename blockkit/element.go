package blockkit

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Element is a block element, a rich text element, or a text object. Every
// element in this package is a pointer to an exported struct;
// [UnknownElement] carries elements of types this package does not model.
type Element interface {
	// ElementType returns the value of the element's "type" member.
	ElementType() string
	// Validate checks required fields and documented limits. Paths in the
	// returned [ValidationError] values are relative to the element.
	Validate() error
}

// Elements is a list of elements that decodes each entry by its "type".
type Elements []Element

// UnmarshalJSON decodes a JSON array of elements.
func (es *Elements) UnmarshalJSON(data []byte) error {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return fmt.Errorf("blockkit: decode elements: %w", err)
	}

	if raws == nil {
		*es = nil

		return nil
	}

	out := make(Elements, 0, len(raws))

	for i, raw := range raws {
		e, err := decodeTyped(raw, elementFactories, newUnknownElement)
		if err != nil {
			return fmt.Errorf("elements[%d]: %w", i, err)
		}

		out = append(out, e)
	}

	*es = out

	return nil
}

// UnmarshalElements decodes a JSON array of elements, dispatching on each
// "type".
func UnmarshalElements(data []byte) ([]Element, error) {
	var es Elements
	if err := es.UnmarshalJSON(data); err != nil {
		return nil, err
	}

	return es, nil
}

// decodeElement decodes one element, as found in a section's accessory or an
// input block's element field.
func decodeElement(raw json.RawMessage) (Element, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil //nolint:nilnil // An absent element is not an error.
	}

	return decodeTyped(raw, elementFactories, newUnknownElement)
}

// UnknownElement holds an element whose type this package does not model. It
// marshals back to exactly the JSON it was decoded from.
type UnknownElement struct {
	Type string
	Raw  json.RawMessage
}

func newUnknownElement(typ string, raw json.RawMessage) Element {
	return &UnknownElement{Type: typ, Raw: slices.Clone(raw)}
}

// ElementType returns the element's "type".
func (e *UnknownElement) ElementType() string { return e.Type }

// Validate accepts the element: its shape is not known here.
func (e *UnknownElement) Validate() error { return nil }

// MarshalJSON returns the stored JSON.
func (e *UnknownElement) MarshalJSON() ([]byte, error) {
	if len(e.Raw) == 0 {
		return marshalTyped(e.Type, struct{}{})
	}

	return e.Raw, nil
}

// UnmarshalJSON stores the JSON and reads its "type".
func (e *UnknownElement) UnmarshalJSON(data []byte) error {
	typ, err := peekType(data)
	if err != nil {
		return err
	}

	e.Type, e.Raw = typ, slices.Clone(data)

	return nil
}

func isUnknown(e Element) bool {
	_, ok := e.(*UnknownElement)

	return ok
}

// Element type names, the value of the "type" member of an element.
const (
	TypeButton                   = "button"
	TypeCheckboxes               = "checkboxes"
	TypeDatePicker               = "datepicker"
	TypeDatetimePicker           = "datetimepicker"
	TypeEmailInput               = "email_text_input"
	TypeFileInput                = "file_input"
	TypeImageElement             = "image"
	TypeMultiStaticSelect        = "multi_static_select"
	TypeMultiExternalSelect      = "multi_external_select"
	TypeMultiUsersSelect         = "multi_users_select"
	TypeMultiConversationsSelect = "multi_conversations_select"
	TypeMultiChannelsSelect      = "multi_channels_select"
	TypeNumberInput              = "number_input"
	TypeOverflow                 = "overflow"
	TypePlainTextInput           = "plain_text_input"
	TypeRadioButtons             = "radio_buttons"
	TypeRichTextInput            = "rich_text_input"
	TypeStaticSelect             = "static_select"
	TypeExternalSelect           = "external_select"
	TypeUsersSelect              = "users_select"
	TypeConversationsSelect      = "conversations_select"
	TypeChannelsSelect           = "channels_select"
	TypeTimePicker               = "timepicker"
	TypeURLInput                 = "url_text_input"
	TypeWorkflowButton           = "workflow_button"
	TypeRichTextSection          = "rich_text_section"
	TypeRichTextList             = "rich_text_list"
	TypeRichTextPreformatted     = "rich_text_preformatted"
	TypeRichTextQuote            = "rich_text_quote"
	TypeText                     = "text"
	TypeLink                     = "link"
	TypeEmoji                    = "emoji"
	TypeUser                     = "user"
	TypeUsergroup                = "usergroup"
	TypeChannel                  = "channel"
	TypeBroadcast                = "broadcast"
	TypeDate                     = "date"
	TypeColor                    = "color"
)

var elementFactories = map[string]func() Element{
	TextPlain:                    func() Element { return &TextObject{} },
	TextMrkdwn:                   func() Element { return &TextObject{} },
	TypeButton:                   func() Element { return &ButtonElement{} },
	TypeCheckboxes:               func() Element { return &CheckboxesElement{} },
	TypeDatePicker:               func() Element { return &DatePickerElement{} },
	TypeDatetimePicker:           func() Element { return &DatetimePickerElement{} },
	TypeEmailInput:               func() Element { return &EmailInputElement{} },
	TypeFileInput:                func() Element { return &FileInputElement{} },
	TypeImageElement:             func() Element { return &ImageElement{} },
	TypeMultiStaticSelect:        func() Element { return &MultiStaticSelectElement{} },
	TypeMultiExternalSelect:      func() Element { return &MultiExternalSelectElement{} },
	TypeMultiUsersSelect:         func() Element { return &MultiUsersSelectElement{} },
	TypeMultiConversationsSelect: func() Element { return &MultiConversationsSelectElement{} },
	TypeMultiChannelsSelect:      func() Element { return &MultiChannelsSelectElement{} },
	TypeNumberInput:              func() Element { return &NumberInputElement{} },
	TypeOverflow:                 func() Element { return &OverflowElement{} },
	TypePlainTextInput:           func() Element { return &PlainTextInputElement{} },
	TypeRadioButtons:             func() Element { return &RadioButtonsElement{} },
	TypeRichTextInput:            func() Element { return &RichTextInputElement{} },
	TypeStaticSelect:             func() Element { return &StaticSelectElement{} },
	TypeExternalSelect:           func() Element { return &ExternalSelectElement{} },
	TypeUsersSelect:              func() Element { return &UsersSelectElement{} },
	TypeConversationsSelect:      func() Element { return &ConversationsSelectElement{} },
	TypeChannelsSelect:           func() Element { return &ChannelsSelectElement{} },
	TypeTimePicker:               func() Element { return &TimePickerElement{} },
	TypeURLInput:                 func() Element { return &URLInputElement{} },
	TypeWorkflowButton:           func() Element { return &WorkflowButtonElement{} },
	TypeRichTextSection:          func() Element { return &RichTextSection{} },
	TypeRichTextList:             func() Element { return &RichTextList{} },
	TypeRichTextPreformatted:     func() Element { return &RichTextPreformatted{} },
	TypeRichTextQuote:            func() Element { return &RichTextQuote{} },
	TypeText:                     func() Element { return &TextElement{} },
	TypeLink:                     func() Element { return &LinkElement{} },
	TypeEmoji:                    func() Element { return &EmojiElement{} },
	TypeUser:                     func() Element { return &UserElement{} },
	TypeUsergroup:                func() Element { return &UsergroupElement{} },
	TypeChannel:                  func() Element { return &ChannelElement{} },
	TypeBroadcast:                func() Element { return &BroadcastElement{} },
	TypeDate:                     func() Element { return &DateElement{} },
	TypeColor:                    func() Element { return &ColorElement{} },
}
