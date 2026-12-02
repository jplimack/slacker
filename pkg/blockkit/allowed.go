package blockkit

import "fmt"

// elementSet is a set of element type names.
type elementSet map[string]bool

func setOf(types ...string) elementSet {
	s := make(elementSet, len(types))
	for _, t := range types {
		s[t] = true
	}

	return s
}

var (
	selectMenus = []string{
		TypeStaticSelect, TypeExternalSelect, TypeUsersSelect, TypeConversationsSelect, TypeChannelsSelect,
		TypeMultiStaticSelect, TypeMultiExternalSelect, TypeMultiUsersSelect, TypeMultiConversationsSelect,
		TypeMultiChannelsSelect,
	}

	// sectionAccessories lists the elements a section block accepts.
	sectionAccessories = setOf(append([]string{
		TypeButton, TypeCheckboxes, TypeDatePicker, TypeImageElement, TypeOverflow, TypeRadioButtons,
		TypeTimePicker, TypeWorkflowButton,
	}, selectMenus...)...)

	// actionsElements lists the elements an actions block accepts.
	actionsElements = setOf(append([]string{
		TypeButton, TypeCheckboxes, TypeDatePicker, TypeDatetimePicker, TypeOverflow, TypeRadioButtons,
		TypeRichTextInput, TypeTimePicker, TypeWorkflowButton,
	}, selectMenus...)...)

	// inputElements lists the elements an input block accepts.
	inputElements = setOf(append([]string{
		TypeCheckboxes, TypeDatePicker, TypeDatetimePicker, TypeEmailInput, TypeFileInput, TypeNumberInput,
		TypePlainTextInput, TypeRadioButtons, TypeRichTextInput, TypeTimePicker, TypeURLInput,
	}, selectMenus...)...)

	// contextElements lists the elements a context block accepts.
	contextElements = setOf(TypeImageElement, TextPlain, TextMrkdwn)
)

// element validates e, which must be one of the allowed types. Elements of a
// type this package does not model pass the type check.
func (v validator) element(field string, e Element, allowed elementSet) {
	ev := v.sub(field)

	if e == nil {
		ev.fail("is null")

		return
	}

	if !isUnknown(e) && !allowed[e.ElementType()] {
		ev.fail(fmt.Sprintf("an element of type %q is not allowed here", e.ElementType()))

		return
	}

	ev.validateWith(e)
}
