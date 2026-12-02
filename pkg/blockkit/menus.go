package blockkit

import "fmt"

// Menu limits.
const (
	maxSelectedItemsMin = 1
)

// menuCommon checks the fields every select menu shares.
func (v validator) menuCommon(actionID string, c *ConfirmationDialog, p *TextObject) {
	v.actionID(actionID)
	v.optConfirm(c)
	v.optText("placeholder", p, rulePlain(maxPlaceholderLen))
}

// maxSelected checks max_selected_items, whose minimum is 1; zero is unset.
func (v validator) maxSelected(n int) {
	if n != 0 && n < maxSelectedItemsMin {
		v.failField("max_selected_items", fmt.Sprintf("is %d, the minimum is %d", n, maxSelectedItemsMin))
	}
}

// minQuery checks min_query_length; nil leaves the default of 3.
func (v validator) minQuery(n *int) {
	if n != nil && *n < 0 {
		v.failField("min_query_length", fmt.Sprintf("is %d, it cannot be negative", *n))
	}
}

// StaticSelectElement is the select menu of static options.
type StaticSelectElement struct {
	ActionID string `json:"action_id,omitempty"`
	// Options holds at most 100 options; use either it or OptionGroups.
	Options []*Option `json:"options,omitempty"`
	// OptionGroups holds at most 100 groups of at most 100 options.
	OptionGroups  []*OptionGroup      `json:"option_groups,omitempty"`
	InitialOption *Option             `json:"initial_option,omitempty"`
	Confirm       *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad   bool                `json:"focus_on_load,omitempty"`
	Placeholder   *TextObject         `json:"placeholder,omitempty"`
}

// NewStaticSelect returns a static select menu with a plain_text placeholder.
func NewStaticSelect(actionID, placeholder string, options ...*Option) *StaticSelectElement {
	return &StaticSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder), Options: options}
}

// WithActionID sets the action_id.
func (e *StaticSelectElement) WithActionID(id string) *StaticSelectElement { e.ActionID = id; return e }

// WithConfirm sets the confirmation dialog.
func (e *StaticSelectElement) WithConfirm(c *ConfirmationDialog) *StaticSelectElement {
	e.Confirm = c

	return e
}

// ElementType returns "static_select".
func (e *StaticSelectElement) ElementType() string { return TypeStaticSelect }

// MarshalJSON encodes the element with its "type".
func (e *StaticSelectElement) MarshalJSON() ([]byte, error) {
	type plain StaticSelectElement

	return marshalTyped(TypeStaticSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *StaticSelectElement) Validate() error { return run(e) }

func (e *StaticSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.optionSource(e.Options, e.OptionGroups)

	if e.InitialOption != nil {
		v.initialOptions("initial_option", []*Option{e.InitialOption}, allOptions(e.Options, e.OptionGroups))
	}
}

// MultiStaticSelectElement is the multi-select menu of static options.
type MultiStaticSelectElement struct {
	ActionID       string              `json:"action_id,omitempty"`
	Options        []*Option           `json:"options,omitempty"`
	OptionGroups   []*OptionGroup      `json:"option_groups,omitempty"`
	InitialOptions []*Option           `json:"initial_options,omitempty"`
	Confirm        *ConfirmationDialog `json:"confirm,omitempty"`
	// MaxSelectedItems is at least 1; zero leaves it unset.
	MaxSelectedItems int         `json:"max_selected_items,omitempty"`
	FocusOnLoad      bool        `json:"focus_on_load,omitempty"`
	Placeholder      *TextObject `json:"placeholder,omitempty"`
}

// NewMultiStaticSelect returns a multi-select menu of static options.
func NewMultiStaticSelect(actionID, placeholder string, options ...*Option) *MultiStaticSelectElement {
	return &MultiStaticSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder), Options: options}
}

// WithActionID sets the action_id.
func (e *MultiStaticSelectElement) WithActionID(id string) *MultiStaticSelectElement {
	e.ActionID = id

	return e
}

// WithConfirm sets the confirmation dialog.
func (e *MultiStaticSelectElement) WithConfirm(c *ConfirmationDialog) *MultiStaticSelectElement {
	e.Confirm = c

	return e
}

// ElementType returns "multi_static_select".
func (e *MultiStaticSelectElement) ElementType() string { return TypeMultiStaticSelect }

// MarshalJSON encodes the element with its "type".
func (e *MultiStaticSelectElement) MarshalJSON() ([]byte, error) {
	type plain MultiStaticSelectElement

	return marshalTyped(TypeMultiStaticSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *MultiStaticSelectElement) Validate() error { return run(e) }

func (e *MultiStaticSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.optionSource(e.Options, e.OptionGroups)
	v.initialOptions("initial_options", e.InitialOptions, allOptions(e.Options, e.OptionGroups))
	v.maxSelected(e.MaxSelectedItems)
}

// ExternalSelectElement is the select menu of an external data source.
type ExternalSelectElement struct {
	ActionID      string  `json:"action_id,omitempty"`
	InitialOption *Option `json:"initial_option,omitempty"`
	// MinQueryLength is the fewest typed characters before Slack asks for
	// options; the default is 3 and nil leaves it unset.
	MinQueryLength *int                `json:"min_query_length,omitempty"`
	Confirm        *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad    bool                `json:"focus_on_load,omitempty"`
	Placeholder    *TextObject         `json:"placeholder,omitempty"`
}

// NewExternalSelect returns an external select menu.
func NewExternalSelect(actionID, placeholder string) *ExternalSelectElement {
	return &ExternalSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *ExternalSelectElement) WithActionID(id string) *ExternalSelectElement {
	e.ActionID = id

	return e
}

// WithMinQueryLength sets the fewest typed characters before a request.
func (e *ExternalSelectElement) WithMinQueryLength(n int) *ExternalSelectElement {
	e.MinQueryLength = &n

	return e
}

// ElementType returns "external_select".
func (e *ExternalSelectElement) ElementType() string { return TypeExternalSelect }

// MarshalJSON encodes the element with its "type".
func (e *ExternalSelectElement) MarshalJSON() ([]byte, error) {
	type plain ExternalSelectElement

	return marshalTyped(TypeExternalSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *ExternalSelectElement) Validate() error { return run(e) }

func (e *ExternalSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.minQuery(e.MinQueryLength)

	if e.InitialOption != nil {
		e.InitialOption.validateKind(v.sub("initial_option"), optionMenu)
	}
}

// MultiExternalSelectElement is the multi-select menu of an external data
// source.
type MultiExternalSelectElement struct {
	ActionID         string              `json:"action_id,omitempty"`
	MinQueryLength   *int                `json:"min_query_length,omitempty"`
	InitialOptions   []*Option           `json:"initial_options,omitempty"`
	Confirm          *ConfirmationDialog `json:"confirm,omitempty"`
	MaxSelectedItems int                 `json:"max_selected_items,omitempty"`
	Placeholder      *TextObject         `json:"placeholder,omitempty"`
}

// NewMultiExternalSelect returns a multi-select menu of an external source.
func NewMultiExternalSelect(actionID, placeholder string) *MultiExternalSelectElement {
	return &MultiExternalSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *MultiExternalSelectElement) WithActionID(id string) *MultiExternalSelectElement {
	e.ActionID = id

	return e
}

// ElementType returns "multi_external_select".
func (e *MultiExternalSelectElement) ElementType() string { return TypeMultiExternalSelect }

// MarshalJSON encodes the element with its "type".
func (e *MultiExternalSelectElement) MarshalJSON() ([]byte, error) {
	type plain MultiExternalSelectElement

	return marshalTyped(TypeMultiExternalSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *MultiExternalSelectElement) Validate() error { return run(e) }

func (e *MultiExternalSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.minQuery(e.MinQueryLength)
	v.options("initial_options", e.InitialOptions, 0, maxMenuOptions, optionMenu)
	v.maxSelected(e.MaxSelectedItems)
}

// UsersSelectElement is the select menu of users.
type UsersSelectElement struct {
	ActionID    string              `json:"action_id,omitempty"`
	InitialUser string              `json:"initial_user,omitempty"`
	Confirm     *ConfirmationDialog `json:"confirm,omitempty"`
	FocusOnLoad bool                `json:"focus_on_load,omitempty"`
	Placeholder *TextObject         `json:"placeholder,omitempty"`
}

// NewUsersSelect returns a users select menu.
func NewUsersSelect(actionID, placeholder string) *UsersSelectElement {
	return &UsersSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *UsersSelectElement) WithActionID(id string) *UsersSelectElement { e.ActionID = id; return e }

// ElementType returns "users_select".
func (e *UsersSelectElement) ElementType() string { return TypeUsersSelect }

// MarshalJSON encodes the element with its "type".
func (e *UsersSelectElement) MarshalJSON() ([]byte, error) {
	type plain UsersSelectElement

	return marshalTyped(TypeUsersSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *UsersSelectElement) Validate() error { return run(e) }

func (e *UsersSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
}

// MultiUsersSelectElement is the multi-select menu of users.
type MultiUsersSelectElement struct {
	ActionID         string              `json:"action_id,omitempty"`
	InitialUsers     []string            `json:"initial_users,omitempty"`
	Confirm          *ConfirmationDialog `json:"confirm,omitempty"`
	MaxSelectedItems int                 `json:"max_selected_items,omitempty"`
	FocusOnLoad      bool                `json:"focus_on_load,omitempty"`
	Placeholder      *TextObject         `json:"placeholder,omitempty"`
}

// NewMultiUsersSelect returns a users multi-select menu.
func NewMultiUsersSelect(actionID, placeholder string) *MultiUsersSelectElement {
	return &MultiUsersSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *MultiUsersSelectElement) WithActionID(id string) *MultiUsersSelectElement {
	e.ActionID = id

	return e
}

// ElementType returns "multi_users_select".
func (e *MultiUsersSelectElement) ElementType() string { return TypeMultiUsersSelect }

// MarshalJSON encodes the element with its "type".
func (e *MultiUsersSelectElement) MarshalJSON() ([]byte, error) {
	type plain MultiUsersSelectElement

	return marshalTyped(TypeMultiUsersSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *MultiUsersSelectElement) Validate() error { return run(e) }

func (e *MultiUsersSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.maxSelected(e.MaxSelectedItems)
}

// ConversationsSelectElement is the select menu of conversations.
type ConversationsSelectElement struct {
	ActionID string `json:"action_id,omitempty"`
	// InitialConversation takes precedence over DefaultToCurrentConversation.
	InitialConversation          string              `json:"initial_conversation,omitempty"`
	DefaultToCurrentConversation bool                `json:"default_to_current_conversation,omitempty"`
	Confirm                      *ConfirmationDialog `json:"confirm,omitempty"`
	// ResponseURLEnabled only works in input blocks of modals.
	ResponseURLEnabled bool                `json:"response_url_enabled,omitempty"`
	Filter             *ConversationFilter `json:"filter,omitempty"`
	FocusOnLoad        bool                `json:"focus_on_load,omitempty"`
	Placeholder        *TextObject         `json:"placeholder,omitempty"`
}

// NewConversationsSelect returns a conversations select menu.
func NewConversationsSelect(actionID, placeholder string) *ConversationsSelectElement {
	return &ConversationsSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *ConversationsSelectElement) WithActionID(id string) *ConversationsSelectElement {
	e.ActionID = id

	return e
}

// WithFilter sets the conversation filter.
func (e *ConversationsSelectElement) WithFilter(f *ConversationFilter) *ConversationsSelectElement {
	e.Filter = f

	return e
}

// ElementType returns "conversations_select".
func (e *ConversationsSelectElement) ElementType() string { return TypeConversationsSelect }

// MarshalJSON encodes the element with its "type".
func (e *ConversationsSelectElement) MarshalJSON() ([]byte, error) {
	type plain ConversationsSelectElement

	return marshalTyped(TypeConversationsSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *ConversationsSelectElement) Validate() error { return run(e) }

func (e *ConversationsSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.optFilter(e.Filter)
}

// MultiConversationsSelectElement is the multi-select menu of conversations.
type MultiConversationsSelectElement struct {
	ActionID string `json:"action_id,omitempty"`
	// InitialConversations is ignored when DefaultToCurrentConversation is set.
	InitialConversations         []string            `json:"initial_conversations,omitempty"`
	DefaultToCurrentConversation bool                `json:"default_to_current_conversation,omitempty"`
	Confirm                      *ConfirmationDialog `json:"confirm,omitempty"`
	MaxSelectedItems             int                 `json:"max_selected_items,omitempty"`
	Filter                       *ConversationFilter `json:"filter,omitempty"`
	FocusOnLoad                  bool                `json:"focus_on_load,omitempty"`
	Placeholder                  *TextObject         `json:"placeholder,omitempty"`
}

// NewMultiConversationsSelect returns a conversations multi-select menu.
func NewMultiConversationsSelect(actionID, placeholder string) *MultiConversationsSelectElement {
	return &MultiConversationsSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *MultiConversationsSelectElement) WithActionID(id string) *MultiConversationsSelectElement {
	e.ActionID = id

	return e
}

// WithFilter sets the conversation filter.
func (e *MultiConversationsSelectElement) WithFilter(f *ConversationFilter) *MultiConversationsSelectElement {
	e.Filter = f

	return e
}

// ElementType returns "multi_conversations_select".
func (e *MultiConversationsSelectElement) ElementType() string { return TypeMultiConversationsSelect }

// MarshalJSON encodes the element with its "type".
func (e *MultiConversationsSelectElement) MarshalJSON() ([]byte, error) {
	type plain MultiConversationsSelectElement

	return marshalTyped(TypeMultiConversationsSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *MultiConversationsSelectElement) Validate() error { return run(e) }

func (e *MultiConversationsSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.maxSelected(e.MaxSelectedItems)
	v.optFilter(e.Filter)
}

// ChannelsSelectElement is the select menu of public channels.
type ChannelsSelectElement struct {
	ActionID       string              `json:"action_id,omitempty"`
	InitialChannel string              `json:"initial_channel,omitempty"`
	Confirm        *ConfirmationDialog `json:"confirm,omitempty"`
	// ResponseURLEnabled only works in input blocks of modals.
	ResponseURLEnabled bool        `json:"response_url_enabled,omitempty"`
	FocusOnLoad        bool        `json:"focus_on_load,omitempty"`
	Placeholder        *TextObject `json:"placeholder,omitempty"`
}

// NewChannelsSelect returns a public channels select menu.
func NewChannelsSelect(actionID, placeholder string) *ChannelsSelectElement {
	return &ChannelsSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *ChannelsSelectElement) WithActionID(id string) *ChannelsSelectElement {
	e.ActionID = id

	return e
}

// ElementType returns "channels_select".
func (e *ChannelsSelectElement) ElementType() string { return TypeChannelsSelect }

// MarshalJSON encodes the element with its "type".
func (e *ChannelsSelectElement) MarshalJSON() ([]byte, error) {
	type plain ChannelsSelectElement

	return marshalTyped(TypeChannelsSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *ChannelsSelectElement) Validate() error { return run(e) }

func (e *ChannelsSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
}

// MultiChannelsSelectElement is the multi-select menu of public channels.
type MultiChannelsSelectElement struct {
	ActionID         string              `json:"action_id,omitempty"`
	InitialChannels  []string            `json:"initial_channels,omitempty"`
	Confirm          *ConfirmationDialog `json:"confirm,omitempty"`
	MaxSelectedItems int                 `json:"max_selected_items,omitempty"`
	FocusOnLoad      bool                `json:"focus_on_load,omitempty"`
	Placeholder      *TextObject         `json:"placeholder,omitempty"`
}

// NewMultiChannelsSelect returns a public channels multi-select menu.
func NewMultiChannelsSelect(actionID, placeholder string) *MultiChannelsSelectElement {
	return &MultiChannelsSelectElement{ActionID: actionID, Placeholder: NewPlainText(placeholder)}
}

// WithActionID sets the action_id.
func (e *MultiChannelsSelectElement) WithActionID(id string) *MultiChannelsSelectElement {
	e.ActionID = id

	return e
}

// ElementType returns "multi_channels_select".
func (e *MultiChannelsSelectElement) ElementType() string { return TypeMultiChannelsSelect }

// MarshalJSON encodes the element with its "type".
func (e *MultiChannelsSelectElement) MarshalJSON() ([]byte, error) {
	type plain MultiChannelsSelectElement

	return marshalTyped(TypeMultiChannelsSelect, (*plain)(e))
}

// Validate checks the element against the documented limits.
func (e *MultiChannelsSelectElement) Validate() error { return run(e) }

func (e *MultiChannelsSelectElement) validate(v validator) {
	v.menuCommon(e.ActionID, e.Confirm, e.Placeholder)
	v.maxSelected(e.MaxSelectedItems)
}
