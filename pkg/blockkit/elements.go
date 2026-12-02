package blockkit

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// Element limits, in characters unless noted.
const (
	maxButtonTextLen   = 75
	maxButtonURLLen    = 3000
	maxButtonValueLen  = 2000
	maxA11yLabelLen    = 75
	maxAgentPromptLen  = 4000
	maxPlaceholderLen  = 150
	maxCheckboxOptions = 10
	maxRadioOptions    = 10
	maxOverflowOptions = 5
	maxInputTextLen    = 3000
	maxFileInputFiles  = 10
	maxEditorLines     = 100
	unixSecondsDigits  = 10
)

// ButtonElement is the button element.
type ButtonElement struct {
	// Text must be plain_text of at most 75 characters.
	Text     *TextObject `json:"text"`
	ActionID string      `json:"action_id,omitempty"`
	// URL is opened in the browser when the button is clicked.
	URL   string `json:"url,omitempty"`
	Value string `json:"value,omitempty"`
	// Style is "primary" or "danger".
	Style              string              `json:"style,omitempty"`
	Confirm            *ConfirmationDialog `json:"confirm,omitempty"`
	AccessibilityLabel string              `json:"accessibility_label,omitempty"`
	// AgentPrompt is a prompt of up to 4000 characters sent to Slackbot.
	AgentPrompt string `json:"agent_prompt,omitempty"`
	// AgentPromptDisplay needs AgentPrompt.
	AgentPromptDisplay string   `json:"agent_prompt_display,omitempty"`
	VisibleToUserIDs   []string `json:"visible_to_user_ids,omitempty"`
}

// NewButton returns a button with plain_text text and an action_id.
func NewButton(text, actionID string) *ButtonElement {
	return &ButtonElement{Text: NewPlainText(text), ActionID: actionID}
}

// WithActionID sets the action_id.
func (e *ButtonElement) WithActionID(id string) *ButtonElement { e.ActionID = id; return e }

// WithValue sets the value sent with the interaction payload.
func (e *ButtonElement) WithValue(value string) *ButtonElement { e.Value = value; return e }

// WithURL sets the URL opened on click.
func (e *ButtonElement) WithURL(url string) *ButtonElement { e.URL = url; return e }

// WithStyle sets the style, "primary" or "danger".
func (e *ButtonElement) WithStyle(style string) *ButtonElement { e.Style = style; return e }

// WithConfirm sets the confirmation dialog.
func (e *ButtonElement) WithConfirm(c *ConfirmationDialog) *ButtonElement { e.Confirm = c; return e }

// ElementType returns "button".
func (e *ButtonElement) ElementType() string { return TypeButton }

// MarshalJSON encodes the element with its "type".
func (e *ButtonElement) MarshalJSON() ([]byte, error) {
	type plain ButtonElement

	return marshalTyped(TypeButton, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *ButtonElement) Validate() error { return run(e) }

func (e *ButtonElement) validate(v validator) {
	v.reqText("text", e.Text, rulePlain(maxButtonTextLen))
	v.actionID(e.ActionID)
	v.str("url", e.URL, maxButtonURLLen)
	v.str("value", e.Value, maxButtonValueLen)
	v.oneOf("style", e.Style, StylePrimary, StyleDanger)
	v.optConfirm(e.Confirm)
	v.str("accessibility_label", e.AccessibilityLabel, maxA11yLabelLen)
	v.str("agent_prompt", e.AgentPrompt, maxAgentPromptLen)

	if e.AgentPromptDisplay != "" && e.AgentPrompt == "" {
		v.failField("agent_prompt_display", "requires agent_prompt")
	}
}

// CheckboxesElement is the checkboxes element.
type CheckboxesElement struct {
	ActionID string `json:"action_id,omitempty"`
	// Options holds at most 10 options.
	Options          []*Option           `json:"options"`
	InitialOptions   []*Option           `json:"initial_options,omitempty"`
	Confirm          *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad      bool                `json:"focus_on_load,omitempty"`
	VisibleToUserIDs []string            `json:"visible_to_user_ids,omitempty"`
}

// NewCheckboxes returns a checkbox group.
func NewCheckboxes(actionID string, options ...*Option) *CheckboxesElement {
	return &CheckboxesElement{ActionID: actionID, Options: options}
}

// WithActionID sets the action_id.
func (e *CheckboxesElement) WithActionID(id string) *CheckboxesElement { e.ActionID = id; return e }

// WithConfirm sets the confirmation dialog.
func (e *CheckboxesElement) WithConfirm(c *ConfirmationDialog) *CheckboxesElement {
	e.Confirm = c

	return e
}

// ElementType returns "checkboxes".
func (e *CheckboxesElement) ElementType() string { return TypeCheckboxes }

// MarshalJSON encodes the element with its "type".
func (e *CheckboxesElement) MarshalJSON() ([]byte, error) {
	type plain CheckboxesElement

	return marshalTyped(TypeCheckboxes, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *CheckboxesElement) Validate() error { return run(e) }

func (e *CheckboxesElement) validate(v validator) {
	v.actionID(e.ActionID)
	v.options("options", e.Options, 1, maxCheckboxOptions, optionRich)
	v.initialOptions("initial_options", e.InitialOptions, e.Options)
	v.optConfirm(e.Confirm)
}

// RadioButtonsElement is the radio button group element.
type RadioButtonsElement struct {
	ActionID string `json:"action_id,omitempty"`
	// Options holds at most 10 options.
	Options       []*Option           `json:"options"`
	InitialOption *Option             `json:"initial_option,omitempty"`
	Confirm       *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad   bool                `json:"focus_on_load,omitempty"`
}

// NewRadioButtons returns a radio button group.
func NewRadioButtons(actionID string, options ...*Option) *RadioButtonsElement {
	return &RadioButtonsElement{ActionID: actionID, Options: options}
}

// WithActionID sets the action_id.
func (e *RadioButtonsElement) WithActionID(id string) *RadioButtonsElement { e.ActionID = id; return e }

// WithConfirm sets the confirmation dialog.
func (e *RadioButtonsElement) WithConfirm(c *ConfirmationDialog) *RadioButtonsElement {
	e.Confirm = c

	return e
}

// ElementType returns "radio_buttons".
func (e *RadioButtonsElement) ElementType() string { return TypeRadioButtons }

// MarshalJSON encodes the element with its "type".
func (e *RadioButtonsElement) MarshalJSON() ([]byte, error) {
	type plain RadioButtonsElement

	return marshalTyped(TypeRadioButtons, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *RadioButtonsElement) Validate() error { return run(e) }

func (e *RadioButtonsElement) validate(v validator) {
	v.actionID(e.ActionID)
	v.options("options", e.Options, 1, maxRadioOptions, optionRich)
	v.optConfirm(e.Confirm)

	if e.InitialOption != nil {
		v.initialOptions("initial_option", []*Option{e.InitialOption}, e.Options)
	}
}

// OverflowElement is the overflow menu element.
type OverflowElement struct {
	ActionID string `json:"action_id,omitempty"`
	// Options holds at most five options; only overflow options may carry a URL.
	Options []*Option           `json:"options"`
	Confirm *ConfirmationDialog `json:"confirm,omitempty"`
}

// NewOverflow returns an overflow menu.
func NewOverflow(actionID string, options ...*Option) *OverflowElement {
	return &OverflowElement{ActionID: actionID, Options: options}
}

// WithActionID sets the action_id.
func (e *OverflowElement) WithActionID(id string) *OverflowElement { e.ActionID = id; return e }

// WithConfirm sets the confirmation dialog.
func (e *OverflowElement) WithConfirm(c *ConfirmationDialog) *OverflowElement {
	e.Confirm = c

	return e
}

// ElementType returns "overflow".
func (e *OverflowElement) ElementType() string { return TypeOverflow }

// MarshalJSON encodes the element with its "type".
func (e *OverflowElement) MarshalJSON() ([]byte, error) {
	type plain OverflowElement

	return marshalTyped(TypeOverflow, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *OverflowElement) Validate() error { return run(e) }

func (e *OverflowElement) validate(v validator) {
	v.actionID(e.ActionID)
	v.options("options", e.Options, 1, maxOverflowOptions, optionOverflow)
	v.optConfirm(e.Confirm)
}

// DatePickerElement is the date picker element.
type DatePickerElement struct {
	ActionID string `json:"action_id,omitempty"`
	// InitialDate is formatted YYYY-MM-DD.
	InitialDate string              `json:"initial_date,omitempty"`
	Confirm     *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad bool                `json:"focus_on_load,omitempty"`
	Placeholder *TextObject         `json:"placeholder,omitempty"`
}

// NewDatePicker returns a date picker.
func NewDatePicker(actionID string) *DatePickerElement { return &DatePickerElement{ActionID: actionID} }

// WithActionID sets the action_id.
func (e *DatePickerElement) WithActionID(id string) *DatePickerElement { e.ActionID = id; return e }

// WithInitialDate sets the preselected date, formatted YYYY-MM-DD.
func (e *DatePickerElement) WithInitialDate(date string) *DatePickerElement {
	e.InitialDate = date

	return e
}

// WithPlaceholder sets a plain_text placeholder.
func (e *DatePickerElement) WithPlaceholder(text string) *DatePickerElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// ElementType returns "datepicker".
func (e *DatePickerElement) ElementType() string { return TypeDatePicker }

// MarshalJSON encodes the element with its "type".
func (e *DatePickerElement) MarshalJSON() ([]byte, error) {
	type plain DatePickerElement

	return marshalTyped(TypeDatePicker, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *DatePickerElement) Validate() error { return run(e) }

func (e *DatePickerElement) validate(v validator) {
	v.actionID(e.ActionID)

	if e.InitialDate != "" {
		if _, err := time.Parse(time.DateOnly, e.InitialDate); err != nil {
			v.failField("initial_date", "must be a date formatted YYYY-MM-DD")
		}
	}

	v.optConfirm(e.Confirm)
	v.optText("placeholder", e.Placeholder, rulePlain(maxPlaceholderLen))
}

// DatetimePickerElement is the datetime picker element.
type DatetimePickerElement struct {
	ActionID string `json:"action_id,omitempty"`
	// InitialDateTime is a 10-digit Unix timestamp in seconds.
	InitialDateTime int64               `json:"initial_date_time,omitempty"`
	Confirm         *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad     bool                `json:"focus_on_load,omitempty"`
}

// NewDatetimePicker returns a datetime picker.
func NewDatetimePicker(actionID string) *DatetimePickerElement {
	return &DatetimePickerElement{ActionID: actionID}
}

// WithActionID sets the action_id.
func (e *DatetimePickerElement) WithActionID(id string) *DatetimePickerElement {
	e.ActionID = id

	return e
}

// ElementType returns "datetimepicker".
func (e *DatetimePickerElement) ElementType() string { return TypeDatetimePicker }

// MarshalJSON encodes the element with its "type".
func (e *DatetimePickerElement) MarshalJSON() ([]byte, error) {
	type plain DatetimePickerElement

	return marshalTyped(TypeDatetimePicker, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *DatetimePickerElement) Validate() error { return run(e) }

func (e *DatetimePickerElement) validate(v validator) {
	v.actionID(e.ActionID)

	if e.InitialDateTime != 0 && len(strconv.FormatInt(e.InitialDateTime, 10)) != unixSecondsDigits {
		v.failField("initial_date_time", "must be a 10-digit Unix timestamp in seconds")
	}

	v.optConfirm(e.Confirm)
}

// TimePickerElement is the time picker element.
type TimePickerElement struct {
	ActionID string `json:"action_id,omitempty"`
	// InitialTime is formatted HH:mm on a 24-hour clock.
	InitialTime string              `json:"initial_time,omitempty"`
	Confirm     *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad bool                `json:"focus_on_load,omitempty"`
	Placeholder *TextObject         `json:"placeholder,omitempty"`
	// Timezone is an IANA name such as "America/Chicago".
	Timezone string `json:"timezone,omitempty"`
}

// NewTimePicker returns a time picker.
func NewTimePicker(actionID string) *TimePickerElement { return &TimePickerElement{ActionID: actionID} }

// WithActionID sets the action_id.
func (e *TimePickerElement) WithActionID(id string) *TimePickerElement { e.ActionID = id; return e }

// WithInitialTime sets the preselected time, formatted HH:mm.
func (e *TimePickerElement) WithInitialTime(t string) *TimePickerElement { e.InitialTime = t; return e }

// WithPlaceholder sets a plain_text placeholder.
func (e *TimePickerElement) WithPlaceholder(text string) *TimePickerElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// ElementType returns "timepicker".
func (e *TimePickerElement) ElementType() string { return TypeTimePicker }

// MarshalJSON encodes the element with its "type".
func (e *TimePickerElement) MarshalJSON() ([]byte, error) {
	type plain TimePickerElement

	return marshalTyped(TypeTimePicker, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *TimePickerElement) Validate() error { return run(e) }

func (e *TimePickerElement) validate(v validator) {
	v.actionID(e.ActionID)

	if e.InitialTime != "" {
		if _, err := time.Parse("15:04", e.InitialTime); err != nil || len(e.InitialTime) != len("15:04") {
			v.failField("initial_time", "must be a time formatted HH:mm")
		}
	}

	v.optConfirm(e.Confirm)
	v.optText("placeholder", e.Placeholder, rulePlain(maxPlaceholderLen))
}

// textInput holds the checks the single-line text inputs share.
func (v validator) textInput(actionID string, d *DispatchActionConfig, p *TextObject) {
	v.actionID(actionID)
	v.optDispatch(d)
	v.optText("placeholder", p, rulePlain(maxPlaceholderLen))
}

// EmailInputElement is the email input element.
type EmailInputElement struct {
	ActionID             string                `json:"action_id,omitempty"`
	InitialValue         string                `json:"initial_value,omitempty"`
	DispatchActionConfig *DispatchActionConfig `json:"dispatch_action_config,omitempty"`
	FocusOnLoad          bool                  `json:"focus_on_load,omitempty"`
	Placeholder          *TextObject           `json:"placeholder,omitempty"`
}

// NewEmailInput returns an email input.
func NewEmailInput(actionID string) *EmailInputElement { return &EmailInputElement{ActionID: actionID} }

// WithActionID sets the action_id.
func (e *EmailInputElement) WithActionID(id string) *EmailInputElement { e.ActionID = id; return e }

// WithPlaceholder sets a plain_text placeholder.
func (e *EmailInputElement) WithPlaceholder(text string) *EmailInputElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// ElementType returns "email_text_input".
func (e *EmailInputElement) ElementType() string { return TypeEmailInput }

// MarshalJSON encodes the element with its "type".
func (e *EmailInputElement) MarshalJSON() ([]byte, error) {
	type plain EmailInputElement

	return marshalTyped(TypeEmailInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *EmailInputElement) Validate() error { return run(e) }

func (e *EmailInputElement) validate(v validator) {
	v.textInput(e.ActionID, e.DispatchActionConfig, e.Placeholder)
}

// URLInputElement is the URL input element.
type URLInputElement struct {
	ActionID             string                `json:"action_id,omitempty"`
	InitialValue         string                `json:"initial_value,omitempty"`
	DispatchActionConfig *DispatchActionConfig `json:"dispatch_action_config,omitempty"`
	FocusOnLoad          bool                  `json:"focus_on_load,omitempty"`
	Placeholder          *TextObject           `json:"placeholder,omitempty"`
}

// NewURLInput returns a URL input.
func NewURLInput(actionID string) *URLInputElement { return &URLInputElement{ActionID: actionID} }

// WithActionID sets the action_id.
func (e *URLInputElement) WithActionID(id string) *URLInputElement { e.ActionID = id; return e }

// WithPlaceholder sets a plain_text placeholder.
func (e *URLInputElement) WithPlaceholder(text string) *URLInputElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// ElementType returns "url_text_input".
func (e *URLInputElement) ElementType() string { return TypeURLInput }

// MarshalJSON encodes the element with its "type".
func (e *URLInputElement) MarshalJSON() ([]byte, error) {
	type plain URLInputElement

	return marshalTyped(TypeURLInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *URLInputElement) Validate() error { return run(e) }

func (e *URLInputElement) validate(v validator) {
	v.textInput(e.ActionID, e.DispatchActionConfig, e.Placeholder)
}

// PlainTextInputElement is the plain-text input element.
type PlainTextInputElement struct {
	ActionID     string `json:"action_id,omitempty"`
	InitialValue string `json:"initial_value,omitempty"`
	Multiline    bool   `json:"multiline,omitempty"`
	// MinLength is between 0 and 3000; nil leaves it unset.
	MinLength *int `json:"min_length,omitempty"`
	// MaxLength is between 1 and 3000; zero leaves it unset.
	MaxLength            int                   `json:"max_length,omitempty"`
	DispatchActionConfig *DispatchActionConfig `json:"dispatch_action_config,omitempty"`
	FocusOnLoad          bool                  `json:"focus_on_load,omitempty"`
	Placeholder          *TextObject           `json:"placeholder,omitempty"`
}

// NewPlainTextInput returns a plain-text input.
func NewPlainTextInput(actionID string) *PlainTextInputElement {
	return &PlainTextInputElement{ActionID: actionID}
}

// WithActionID sets the action_id.
func (e *PlainTextInputElement) WithActionID(id string) *PlainTextInputElement {
	e.ActionID = id

	return e
}

// WithPlaceholder sets a plain_text placeholder.
func (e *PlainTextInputElement) WithPlaceholder(text string) *PlainTextInputElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// WithMultiline sets whether the input is a larger textarea.
func (e *PlainTextInputElement) WithMultiline(multiline bool) *PlainTextInputElement {
	e.Multiline = multiline

	return e
}

// ElementType returns "plain_text_input".
func (e *PlainTextInputElement) ElementType() string { return TypePlainTextInput }

// MarshalJSON encodes the element with its "type".
func (e *PlainTextInputElement) MarshalJSON() ([]byte, error) {
	type plain PlainTextInputElement

	return marshalTyped(TypePlainTextInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *PlainTextInputElement) Validate() error { return run(e) }

func (e *PlainTextInputElement) validate(v validator) {
	v.textInput(e.ActionID, e.DispatchActionConfig, e.Placeholder)

	if e.MinLength != nil && (*e.MinLength < 0 || *e.MinLength > maxInputTextLen) {
		v.failField("min_length", fmt.Sprintf("is %d, it must be between 0 and %d", *e.MinLength, maxInputTextLen))
	}

	v.intRange("max_length", e.MaxLength, maxInputTextLen)

	if e.MinLength != nil && e.MaxLength != 0 && *e.MinLength > e.MaxLength {
		v.failField("min_length", "cannot be greater than max_length")
	}
}

// NumberInputElement is the number input element.
type NumberInputElement struct {
	// IsDecimalAllowed is required; false permits whole numbers only.
	IsDecimalAllowed     bool                  `json:"is_decimal_allowed"`
	ActionID             string                `json:"action_id,omitempty"`
	InitialValue         string                `json:"initial_value,omitempty"`
	MinValue             string                `json:"min_value,omitempty"`
	MaxValue             string                `json:"max_value,omitempty"`
	DispatchActionConfig *DispatchActionConfig `json:"dispatch_action_config,omitempty"`
	FocusOnLoad          bool                  `json:"focus_on_load,omitempty"`
	Placeholder          *TextObject           `json:"placeholder,omitempty"`
}

// NewNumberInput returns a number input.
func NewNumberInput(actionID string, decimalAllowed bool) *NumberInputElement {
	return &NumberInputElement{ActionID: actionID, IsDecimalAllowed: decimalAllowed}
}

// WithActionID sets the action_id.
func (e *NumberInputElement) WithActionID(id string) *NumberInputElement { e.ActionID = id; return e }

// WithRange sets the minimum and maximum value.
func (e *NumberInputElement) WithRange(minValue, maxValue string) *NumberInputElement {
	e.MinValue, e.MaxValue = minValue, maxValue

	return e
}

// ElementType returns "number_input".
func (e *NumberInputElement) ElementType() string { return TypeNumberInput }

// MarshalJSON encodes the element with its "type".
func (e *NumberInputElement) MarshalJSON() ([]byte, error) {
	type plain NumberInputElement

	return marshalTyped(TypeNumberInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *NumberInputElement) Validate() error { return run(e) }

// number parses a numeric string field; ok is false when it is empty or bad.
func (v validator) number(field, s string, decimal bool) (float64, bool) {
	if s == "" {
		return 0, false
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		v.failField(field, "must be a number")

		return 0, false
	}

	if !decimal && f != math.Trunc(f) {
		v.failField(field, "must be a whole number when is_decimal_allowed is false")
	}

	return f, true
}

func (e *NumberInputElement) validate(v validator) {
	v.textInput(e.ActionID, e.DispatchActionConfig, e.Placeholder)
	v.number("initial_value", e.InitialValue, e.IsDecimalAllowed)

	minV, hasMin := v.number("min_value", e.MinValue, e.IsDecimalAllowed)
	maxV, hasMax := v.number("max_value", e.MaxValue, e.IsDecimalAllowed)

	if hasMin && hasMax && minV > maxV {
		v.failField("min_value", "cannot be greater than max_value")
	}
}

// FileInputElement is the file input element.
type FileInputElement struct {
	ActionID string `json:"action_id,omitempty"`
	// FileTypes lists accepted file extensions.
	FileTypes []string `json:"filetypes,omitempty"`
	// MaxFiles is between 1 and 10 (the default); zero leaves it unset.
	MaxFiles int `json:"max_files,omitempty"`
}

// NewFileInput returns a file input.
func NewFileInput(actionID string) *FileInputElement { return &FileInputElement{ActionID: actionID} }

// WithActionID sets the action_id.
func (e *FileInputElement) WithActionID(id string) *FileInputElement { e.ActionID = id; return e }

// ElementType returns "file_input".
func (e *FileInputElement) ElementType() string { return TypeFileInput }

// MarshalJSON encodes the element with its "type".
func (e *FileInputElement) MarshalJSON() ([]byte, error) {
	type plain FileInputElement

	return marshalTyped(TypeFileInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *FileInputElement) Validate() error { return run(e) }

func (e *FileInputElement) validate(v validator) {
	v.actionID(e.ActionID)
	v.intRange("max_files", e.MaxFiles, maxFileInputFiles)
}

// RichTextInputElement is the rich text input element.
type RichTextInputElement struct {
	// ActionID is required for this element.
	ActionID             string                `json:"action_id"`
	InitialValue         *RichTextBlock        `json:"initial_value,omitempty"`
	DispatchActionConfig *DispatchActionConfig `json:"dispatch_action_config,omitempty"`
	FocusOnLoad          bool                  `json:"focus_on_load,omitempty"`
	Placeholder          *TextObject           `json:"placeholder,omitempty"`
	// MinLines and MaxLines are between 1 and 100; zero leaves them unset.
	MinLines int `json:"min_lines,omitempty"`
	MaxLines int `json:"max_lines,omitempty"`
}

// NewRichTextInput returns a rich text input.
func NewRichTextInput(actionID string) *RichTextInputElement {
	return &RichTextInputElement{ActionID: actionID}
}

// WithActionID sets the action_id.
func (e *RichTextInputElement) WithActionID(id string) *RichTextInputElement {
	e.ActionID = id

	return e
}

// WithPlaceholder sets a plain_text placeholder.
func (e *RichTextInputElement) WithPlaceholder(text string) *RichTextInputElement {
	e.Placeholder = NewPlainText(text)

	return e
}

// ElementType returns "rich_text_input".
func (e *RichTextInputElement) ElementType() string { return TypeRichTextInput }

// MarshalJSON encodes the element with its "type".
func (e *RichTextInputElement) MarshalJSON() ([]byte, error) {
	type plain RichTextInputElement

	return marshalTyped(TypeRichTextInput, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *RichTextInputElement) Validate() error { return run(e) }

func (e *RichTextInputElement) validate(v validator) {
	v.reqStr("action_id", e.ActionID, maxActionIDLen)
	v.optDispatch(e.DispatchActionConfig)
	v.optText("placeholder", e.Placeholder, rulePlain(maxPlaceholderLen))
	v.intRange("min_lines", e.MinLines, maxEditorLines)
	v.intRange("max_lines", e.MaxLines, maxEditorLines)

	if e.MinLines != 0 && e.MaxLines != 0 && e.MinLines > e.MaxLines {
		v.failField("min_lines", "cannot be greater than max_lines")
	}

	if e.InitialValue != nil {
		e.InitialValue.validate(v.sub("initial_value"))
	}
}

// ImageElement is the image element, used in section accessories and context
// blocks.
type ImageElement struct {
	AltText   string     `json:"alt_text"`
	ImageURL  string     `json:"image_url,omitempty"`
	SlackFile *SlackFile `json:"slack_file,omitempty"`
}

// NewImageElement returns an image element for a publicly hosted image.
func NewImageElement(imageURL, altText string) *ImageElement {
	return &ImageElement{ImageURL: imageURL, AltText: altText}
}

// ElementType returns "image".
func (e *ImageElement) ElementType() string { return TypeImageElement }

// MarshalJSON encodes the element with its "type".
func (e *ImageElement) MarshalJSON() ([]byte, error) {
	type plain ImageElement

	return marshalTyped(TypeImageElement, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *ImageElement) Validate() error { return run(e) }

func (e *ImageElement) validate(v validator) {
	v.required("alt_text", e.AltText)
	v.imageSource(e.ImageURL, e.SlackFile)
}

// WorkflowButtonElement is the workflow button element.
type WorkflowButtonElement struct {
	// Text must be plain_text of at most 75 characters.
	Text     *TextObject `json:"text"`
	Workflow *Workflow   `json:"workflow"`
	// ActionID is required for this element.
	ActionID           string `json:"action_id"`
	Style              string `json:"style,omitempty"`
	AccessibilityLabel string `json:"accessibility_label,omitempty"`
}

// NewWorkflowButton returns a button that runs the link trigger at triggerURL.
func NewWorkflowButton(text, actionID, triggerURL string) *WorkflowButtonElement {
	return &WorkflowButtonElement{Text: NewPlainText(text), ActionID: actionID, Workflow: NewWorkflow(triggerURL)}
}

// WithActionID sets the action_id.
func (e *WorkflowButtonElement) WithActionID(id string) *WorkflowButtonElement {
	e.ActionID = id

	return e
}

// WithStyle sets the style, "primary" or "danger".
func (e *WorkflowButtonElement) WithStyle(style string) *WorkflowButtonElement {
	e.Style = style

	return e
}

// ElementType returns "workflow_button".
func (e *WorkflowButtonElement) ElementType() string { return TypeWorkflowButton }

// MarshalJSON encodes the element with its "type".
func (e *WorkflowButtonElement) MarshalJSON() ([]byte, error) {
	type plain WorkflowButtonElement

	return marshalTyped(TypeWorkflowButton, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *WorkflowButtonElement) Validate() error { return run(e) }

func (e *WorkflowButtonElement) validate(v validator) {
	v.reqText("text", e.Text, rulePlain(maxButtonTextLen))
	v.reqStr("action_id", e.ActionID, maxActionIDLen)
	v.oneOf("style", e.Style, StylePrimary, StyleDanger)
	v.str("accessibility_label", e.AccessibilityLabel, maxA11yLabelLen)

	if e.Workflow == nil {
		v.failField("workflow", "is required")

		return
	}

	e.Workflow.validate(v.sub("workflow"))
}
