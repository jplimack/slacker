package blockkit

import (
	"reflect"
	"slices"
)

// Option is the option composition object: one item of a select menu,
// checkbox group, radio button group or overflow menu.
type Option struct {
	Text        *TextObject `json:"text"`
	Value       string      `json:"value"`
	Description *TextObject `json:"description,omitempty"`
	// URL is only available in overflow menus.
	URL string `json:"url,omitempty"`
}

// NewOption returns an option with plain_text text and the given value.
func NewOption(text, value string) *Option {
	return &Option{Text: NewPlainText(text), Value: value}
}

// WithDescription sets a plain_text description.
func (o *Option) WithDescription(description string) *Option {
	o.Description = NewPlainText(description)

	return o
}

// WithURL sets the URL opened when an overflow menu item is chosen.
func (o *Option) WithURL(url string) *Option {
	o.URL = url

	return o
}

// optionKind says where an option is used, which decides its text rules.
type optionKind int

const (
	optionAny      optionKind = iota // Standalone validation: nothing restricted.
	optionMenu                       // Select and multi-select menus: plain_text only.
	optionRich                       // Checkboxes and radio buttons: mrkdwn allowed.
	optionOverflow                   // Overflow menu: plain_text only, url allowed.
)

const (
	maxOptionTextLen  = 75
	maxOptionValueLen = 150
	maxOptionURLLen   = 3000
)

// Validate checks the option's required fields and lengths.
func (o *Option) Validate() error {
	v := newValidator()
	o.validateKind(v, optionAny)

	return v.err()
}

func (o *Option) validateKind(v validator, kind optionKind) {
	rule := textRule{maxLen: maxOptionTextLen, plainOnly: kind == optionMenu || kind == optionOverflow}
	v.reqText("text", o.Text, rule)
	v.reqStr("value", o.Value, maxOptionValueLen)
	v.optText("description", o.Description, textRule{maxLen: maxOptionTextLen, plainOnly: kind != optionRich && kind != optionAny})
	v.str("url", o.URL, maxOptionURLLen)

	if o.URL != "" && kind != optionOverflow && kind != optionAny {
		v.failField("url", "is only available in overflow menus")
	}
}

// options checks a list of options.
func (v validator) options(field string, opts []*Option, minItems, maxItems int, kind optionKind) {
	v.count(field, len(opts), minItems, maxItems)

	for i, o := range opts {
		if o == nil {
			v.at(field, i).fail("is null")

			continue
		}

		o.validateKind(v.at(field, i), kind)
	}
}

// initialOptions checks that every initial option matches one of the options.
func (v validator) initialOptions(field string, initial, opts []*Option) {
	for i, o := range initial {
		if o != nil && !slices.ContainsFunc(opts, func(c *Option) bool { return c != nil && reflect.DeepEqual(c, o) }) {
			v.at(field, i).fail("does not exactly match any of the options")
		}
	}
}

// OptionGroup is the option group composition object.
type OptionGroup struct {
	Label   *TextObject `json:"label"`
	Options []*Option   `json:"options"`
}

// NewOptionGroup returns a group with a plain_text label.
func NewOptionGroup(label string, options ...*Option) *OptionGroup {
	return &OptionGroup{Label: NewPlainText(label), Options: options}
}

const (
	maxGroupLabelLen = 75
	maxOptionGroups  = 100
	maxMenuOptions   = 100
)

// Validate checks the group's label and options.
func (g *OptionGroup) Validate() error { return run(g) }

func (g *OptionGroup) validate(v validator) {
	v.reqText("label", g.Label, rulePlain(maxGroupLabelLen))
	v.options("options", g.Options, 1, maxMenuOptions, optionMenu)
}

// groups checks a list of option groups.
func (v validator) groups(field string, groups []*OptionGroup) {
	v.count(field, len(groups), 1, maxOptionGroups)

	for i, g := range groups {
		if g == nil {
			v.at(field, i).fail("is null")

			continue
		}

		g.validate(v.at(field, i))
	}
}

// allOptions returns the options of a menu that uses options or option groups.
func allOptions(opts []*Option, groups []*OptionGroup) []*Option {
	out := slices.Clone(opts)
	for _, g := range groups {
		if g != nil {
			out = append(out, g.Options...)
		}
	}

	return out
}

// optionSource checks the options / option_groups pair of a static menu: one
// of the two is required and they exclude each other.
func (v validator) optionSource(opts []*Option, groups []*OptionGroup) {
	switch {
	case len(opts) > 0 && len(groups) > 0:
		v.failField("option_groups", "cannot be used together with options")
	case len(groups) > 0:
		v.groups("option_groups", groups)
	default:
		v.options("options", opts, 1, maxMenuOptions, optionMenu)
	}
}

// ConfirmationDialog is the confirmation dialog composition object.
type ConfirmationDialog struct {
	Title *TextObject `json:"title"`
	// Text is documented as plain_text, but the docs example uses mrkdwn.
	Text    *TextObject `json:"text"`
	Confirm *TextObject `json:"confirm"`
	Deny    *TextObject `json:"deny"`
	// Style is "primary" (the default) or "danger".
	Style string `json:"style,omitempty"`
}

// NewConfirmationDialog returns a dialog with plain_text title, explanatory
// text and confirm and deny labels.
func NewConfirmationDialog(title, text, confirm, deny string) *ConfirmationDialog {
	return &ConfirmationDialog{
		Title:   NewPlainText(title),
		Text:    NewPlainText(text),
		Confirm: NewPlainText(confirm),
		Deny:    NewPlainText(deny),
	}
}

// Confirmation dialog limits, in characters.
const (
	maxConfirmTitleLen  = 100
	maxConfirmTextLen   = 300
	maxConfirmButtonLen = 30
)

// Button and confirmation styles.
const (
	// StylePrimary is the primary style.
	StylePrimary = "primary"
	// StyleDanger is the danger style.
	StyleDanger = "danger"
)

// Validate checks the dialog's required fields and lengths.
func (c *ConfirmationDialog) Validate() error { return run(c) }

func (c *ConfirmationDialog) validate(v validator) {
	v.reqText("title", c.Title, rulePlain(maxConfirmTitleLen))
	v.reqText("text", c.Text, ruleAny(maxConfirmTextLen))
	v.reqText("confirm", c.Confirm, rulePlain(maxConfirmButtonLen))
	v.reqText("deny", c.Deny, rulePlain(maxConfirmButtonLen))
	v.oneOf("style", c.Style, StylePrimary, StyleDanger)
}

// optConfirm checks an optional confirmation dialog field.
func (v validator) optConfirm(c *ConfirmationDialog) {
	if c != nil {
		c.validate(v.sub("confirm"))
	}
}

// DispatchActionConfig is the dispatch action configuration object.
type DispatchActionConfig struct {
	// TriggerActionsOn holds "on_enter_pressed" and/or "on_character_entered".
	TriggerActionsOn []string `json:"trigger_actions_on,omitempty"`
}

// Dispatch triggers.
const (
	// DispatchOnEnterPressed dispatches when the user presses enter.
	DispatchOnEnterPressed = "on_enter_pressed"
	// DispatchOnCharacterEntered dispatches when a character is entered or removed.
	DispatchOnCharacterEntered = "on_character_entered"
)

// Validate checks the trigger names.
func (d *DispatchActionConfig) Validate() error { return run(d) }

func (d *DispatchActionConfig) validate(v validator) {
	for i, t := range d.TriggerActionsOn {
		v.at("trigger_actions_on", i).oneOf("", t, DispatchOnEnterPressed, DispatchOnCharacterEntered)
	}
}

// optDispatch checks an optional dispatch action configuration field.
func (v validator) optDispatch(d *DispatchActionConfig) {
	if d != nil {
		d.validate(v.sub("dispatch_action_config"))
	}
}

// ConversationFilter is the conversation filter composition object.
type ConversationFilter struct {
	// Include lists conversation kinds to include: im, mpim, private, public.
	Include                       []string `json:"include,omitempty"`
	ExcludeExternalSharedChannels bool     `json:"exclude_external_shared_channels,omitempty"`
	ExcludeBotUsers               bool     `json:"exclude_bot_users,omitempty"`
}

// Validate checks that at least one field is supplied and that Include holds
// only documented kinds.
func (f *ConversationFilter) Validate() error { return run(f) }

func (f *ConversationFilter) validate(v validator) {
	if len(f.Include) == 0 && !f.ExcludeExternalSharedChannels && !f.ExcludeBotUsers {
		v.fail("needs at least one of include, exclude_external_shared_channels or exclude_bot_users")
	}

	for i, kind := range f.Include {
		if kind == "" {
			v.at("include", i).fail("is empty")
		}

		v.at("include", i).oneOf("", kind, "im", "mpim", "private", "public")
	}
}

// optFilter checks an optional conversation filter field.
func (v validator) optFilter(f *ConversationFilter) {
	if f != nil {
		f.validate(v.sub("filter"))
	}
}

// SlackFile is the Slack file object used by image blocks and elements.
// Exactly one of URL and ID is allowed.
type SlackFile struct {
	URL string `json:"url,omitempty"`
	ID  string `json:"id,omitempty"`
}

// Validate checks that exactly one of url and id is set.
func (f *SlackFile) Validate() error { return run(f) }

func (f *SlackFile) validate(v validator) {
	switch {
	case f.URL == "" && f.ID == "":
		v.fail("needs either url or id")
	case f.URL != "" && f.ID != "":
		v.fail("takes either url or id, not both")
	}
}

// InputParameter is one entry of a trigger's customizable_input_parameters.
type InputParameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Trigger is the trigger composition object.
type Trigger struct {
	// URL is a link trigger URL.
	URL                         string           `json:"url"`
	CustomizableInputParameters []InputParameter `json:"customizable_input_parameters,omitempty"`
}

// Validate checks the trigger URL and parameter names.
func (t *Trigger) Validate() error { return run(t) }

func (t *Trigger) validate(v validator) {
	v.required("url", t.URL)

	for i, p := range t.CustomizableInputParameters {
		if p.Name == "" {
			v.at("customizable_input_parameters", i).failField("name", "is required")
		}
	}
}

// Workflow is the workflow composition object.
type Workflow struct {
	Trigger *Trigger `json:"trigger"`
}

// NewWorkflow returns a workflow that runs the link trigger at url.
func NewWorkflow(url string) *Workflow {
	return &Workflow{Trigger: &Trigger{URL: url}}
}

// Validate checks that a trigger is present and valid.
func (w *Workflow) Validate() error { return run(w) }

func (w *Workflow) validate(v validator) {
	if w.Trigger == nil {
		v.failField("trigger", "is required")

		return
	}

	w.Trigger.validate(v.sub("trigger"))
}
