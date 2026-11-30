package blockkit_test

import (
	"testing"

	"github.com/jplimack/go-slack/blockkit"
)

func TestLimitsElements(t *testing.T) {
	t.Parallel()

	runLimitCases(t, []limitCase{
		{"button text at limit", blockkit.NewButton(rep(75), "a"), ""},
		{"button text over limit", blockkit.NewButton(rep(76), "a"), "text.text"},
		{"button text must be plain", &blockkit.ButtonElement{Text: blockkit.NewMrkdwn("x")}, "text.type"},
		{"button action_id at limit", blockkit.NewButton("b", rep(255)), ""},
		{"button action_id over limit", blockkit.NewButton("b", rep(256)), "action_id"},
		{"button url at limit", blockkit.NewButton("b", "a").WithURL(rep(3000)), ""},
		{"button url over limit", blockkit.NewButton("b", "a").WithURL(rep(3001)), "url"},
		{"button value at limit", blockkit.NewButton("b", "a").WithValue(rep(2000)), ""},
		{"button value over limit", blockkit.NewButton("b", "a").WithValue(rep(2001)), "value"},
		{"button style primary", blockkit.NewButton("b", "a").WithStyle("primary"), ""},
		{"button style unknown", blockkit.NewButton("b", "a").WithStyle("loud"), "style"},
		{"button accessibility label at limit", &blockkit.ButtonElement{Text: blockkit.NewPlainText("b"), AccessibilityLabel: rep(75)}, ""},
		{"button accessibility label over limit", &blockkit.ButtonElement{Text: blockkit.NewPlainText("b"), AccessibilityLabel: rep(76)}, "accessibility_label"},
		{"button agent prompt at limit", &blockkit.ButtonElement{Text: blockkit.NewPlainText("b"), AgentPrompt: rep(4000)}, ""},
		{"button agent prompt over limit", &blockkit.ButtonElement{Text: blockkit.NewPlainText("b"), AgentPrompt: rep(4001)}, "agent_prompt"},
		{"button agent prompt display needs prompt", &blockkit.ButtonElement{Text: blockkit.NewPlainText("b"), AgentPromptDisplay: "x"}, "agent_prompt_display"},
		{"button confirm invalid", blockkit.NewButton("b", "a").WithConfirm(blockkit.NewConfirmationDialog(rep(101), "t", "c", "d")), "confirm.title.text"},

		{"checkboxes at limit", blockkit.NewCheckboxes("c", opts(10)...), ""},
		{"checkboxes over limit", blockkit.NewCheckboxes("c", opts(11)...), "options"},
		{"checkboxes need options", blockkit.NewCheckboxes("c"), "options"},
		{"checkboxes mrkdwn option text", blockkit.NewCheckboxes("c", &blockkit.Option{Text: blockkit.NewMrkdwn("*x*"), Value: "v"}), ""},
		{"checkboxes initial option matches", &blockkit.CheckboxesElement{Options: opts(2), InitialOptions: opts(1)}, ""},
		{"checkboxes initial option differs", &blockkit.CheckboxesElement{Options: opts(2), InitialOptions: []*blockkit.Option{blockkit.NewOption("other", "x")}}, "initial_options[0]"},
		{"checkboxes option url", blockkit.NewCheckboxes("c", blockkit.NewOption("a", "b").WithURL("https://x.test")), "options[0].url"},

		{"radio at limit", blockkit.NewRadioButtons("r", opts(10)...), ""},
		{"radio over limit", blockkit.NewRadioButtons("r", opts(11)...), "options"},
		{"radio initial option differs", &blockkit.RadioButtonsElement{Options: opts(2), InitialOption: blockkit.NewOption("x", "y")}, "initial_option[0]"},

		{"overflow at limit", blockkit.NewOverflow("o", opts(5)...), ""},
		{"overflow over limit", blockkit.NewOverflow("o", opts(6)...), "options"},
		{"overflow option with url", blockkit.NewOverflow("o", blockkit.NewOption("a", "b").WithURL("https://x.test")), ""},
		{"overflow option url at limit", blockkit.NewOverflow("o", blockkit.NewOption("a", "b").WithURL(rep(3000))), ""},
		{"overflow option url over limit", blockkit.NewOverflow("o", blockkit.NewOption("a", "b").WithURL(rep(3001))), "options[0].url"},
		{"overflow option text must be plain", blockkit.NewOverflow("o", &blockkit.Option{Text: blockkit.NewMrkdwn("x"), Value: "v"}), "options[0].text.type"},

		{"option text at limit", &blockkit.Option{Text: blockkit.NewPlainText(rep(75)), Value: "v"}, ""},
		{"option text over limit", &blockkit.Option{Text: blockkit.NewPlainText(rep(76)), Value: "v"}, "text.text"},
		{"option value at limit", &blockkit.Option{Text: blockkit.NewPlainText("t"), Value: rep(150)}, ""},
		{"option value over limit", &blockkit.Option{Text: blockkit.NewPlainText("t"), Value: rep(151)}, "value"},
		{"option description at limit", blockkit.NewOption("t", "v").WithDescription(rep(75)), ""},
		{"option description over limit", blockkit.NewOption("t", "v").WithDescription(rep(76)), "description.text"},
		{"option needs value", &blockkit.Option{Text: blockkit.NewPlainText("t")}, "value"},

		{"static select 100 options", blockkit.NewStaticSelect("s", "p", opts(100)...), ""},
		{"static select 101 options", blockkit.NewStaticSelect("s", "p", opts(101)...), "options"},
		{"static select 100 groups", &blockkit.StaticSelectElement{OptionGroups: groups(100, 1)}, ""},
		{"static select 101 groups", &blockkit.StaticSelectElement{OptionGroups: groups(101, 1)}, "option_groups"},
		{"static select group of 100", &blockkit.StaticSelectElement{OptionGroups: groups(1, 100)}, ""},
		{"static select group of 101", &blockkit.StaticSelectElement{OptionGroups: groups(1, 101)}, "option_groups[0].options"},
		{"static select group label at limit", &blockkit.StaticSelectElement{OptionGroups: []*blockkit.OptionGroup{blockkit.NewOptionGroup(rep(75), opts(1)...)}}, ""},
		{"static select group label over limit", &blockkit.StaticSelectElement{OptionGroups: []*blockkit.OptionGroup{blockkit.NewOptionGroup(rep(76), opts(1)...)}}, "option_groups[0].label.text"},
		{"static select options and groups", &blockkit.StaticSelectElement{Options: opts(1), OptionGroups: groups(1, 1)}, "option_groups"},
		{"static select needs options", &blockkit.StaticSelectElement{}, "options"},
		{"static select placeholder at limit", blockkit.NewStaticSelect("s", rep(150), opts(1)...), ""},
		{"static select placeholder over limit", blockkit.NewStaticSelect("s", rep(151), opts(1)...), "placeholder.text"},
		{"static select mrkdwn option", blockkit.NewStaticSelect("s", "p", &blockkit.Option{Text: blockkit.NewMrkdwn("x"), Value: "v"}), "options[0].text.type"},
		{"static select initial option in group", &blockkit.StaticSelectElement{OptionGroups: groups(1, 1), InitialOption: blockkit.NewOption("o", "v")}, ""},
		{"static select initial option unknown", &blockkit.StaticSelectElement{Options: opts(1), InitialOption: blockkit.NewOption("z", "z")}, "initial_option[0]"},
		{"multi static select max items 1", &blockkit.MultiStaticSelectElement{Options: opts(1), MaxSelectedItems: 1}, ""},
		{"multi static select max items negative", &blockkit.MultiStaticSelectElement{Options: opts(1), MaxSelectedItems: -1}, "max_selected_items"},
		{"multi static select initial options", &blockkit.MultiStaticSelectElement{Options: opts(2), InitialOptions: []*blockkit.Option{blockkit.NewOption("q", "q")}}, "initial_options[0]"},
		{"external select min query 0", blockkit.NewExternalSelect("e", "p").WithMinQueryLength(0), ""},
		{"external select min query negative", blockkit.NewExternalSelect("e", "p").WithMinQueryLength(-1), "min_query_length"},
		{"multi external select max items negative", &blockkit.MultiExternalSelectElement{MaxSelectedItems: -2}, "max_selected_items"},
		{"users select valid", blockkit.NewUsersSelect("u", "p"), ""},
		{"multi users select max items negative", &blockkit.MultiUsersSelectElement{MaxSelectedItems: -1}, "max_selected_items"},
		{"conversations select filter empty", blockkit.NewConversationsSelect("c", "p").WithFilter(&blockkit.ConversationFilter{}), "filter"},
		{"conversations select filter kinds", blockkit.NewConversationsSelect("c", "p").WithFilter(&blockkit.ConversationFilter{Include: []string{"im", "mpim", "private", "public"}}), ""},
		{"conversations select filter bad kind", blockkit.NewConversationsSelect("c", "p").WithFilter(&blockkit.ConversationFilter{Include: []string{"dm"}}), "filter.include[0]"},
		{"multi conversations select filter", blockkit.NewMultiConversationsSelect("c", "p").WithFilter(&blockkit.ConversationFilter{ExcludeBotUsers: true}), ""},
		{"channels select valid", blockkit.NewChannelsSelect("c", "p"), ""},
		{"multi channels select max items negative", &blockkit.MultiChannelsSelectElement{MaxSelectedItems: -1}, "max_selected_items"},

		{"datepicker valid date", blockkit.NewDatePicker("d").WithInitialDate("2026-02-28"), ""},
		{"datepicker impossible date", blockkit.NewDatePicker("d").WithInitialDate("2026-02-30"), "initial_date"},
		{"datepicker bad format", blockkit.NewDatePicker("d").WithInitialDate("28/02/2026"), "initial_date"},
		{"datepicker placeholder over limit", blockkit.NewDatePicker("d").WithPlaceholder(rep(151)), "placeholder.text"},
		{"datetimepicker ten digits", &blockkit.DatetimePickerElement{InitialDateTime: 1628633820}, ""},
		{"datetimepicker nine digits", &blockkit.DatetimePickerElement{InitialDateTime: 162863382}, "initial_date_time"},
		{"datetimepicker eleven digits", &blockkit.DatetimePickerElement{InitialDateTime: 16286338200}, "initial_date_time"},
		{"timepicker valid", blockkit.NewTimePicker("t").WithInitialTime("22:25"), ""},
		{"timepicker hour 24", blockkit.NewTimePicker("t").WithInitialTime("24:00"), "initial_time"},
		{"timepicker one digit hour", blockkit.NewTimePicker("t").WithInitialTime("9:05"), "initial_time"},

		{"email input valid", blockkit.NewEmailInput("e"), ""},
		{"email input placeholder over limit", blockkit.NewEmailInput("e").WithPlaceholder(rep(151)), "placeholder.text"},
		{"url input placeholder at limit", blockkit.NewURLInput("u").WithPlaceholder(rep(150)), ""},
		{"url input bad dispatch", &blockkit.URLInputElement{DispatchActionConfig: &blockkit.DispatchActionConfig{TriggerActionsOn: []string{"on_blur"}}}, "dispatch_action_config.trigger_actions_on[0]"},
		{"dispatch both triggers", &blockkit.EmailInputElement{DispatchActionConfig: &blockkit.DispatchActionConfig{TriggerActionsOn: []string{"on_enter_pressed", "on_character_entered"}}}, ""},

		{"plain input min_length at limit", &blockkit.PlainTextInputElement{MinLength: new(3000)}, ""},
		{"plain input min_length over limit", &blockkit.PlainTextInputElement{MinLength: new(3001)}, "min_length"},
		{"plain input min_length zero", &blockkit.PlainTextInputElement{MinLength: new(0)}, ""},
		{"plain input min_length negative", &blockkit.PlainTextInputElement{MinLength: new(-1)}, "min_length"},
		{"plain input max_length at limit", &blockkit.PlainTextInputElement{MaxLength: 3000}, ""},
		{"plain input max_length over limit", &blockkit.PlainTextInputElement{MaxLength: 3001}, "max_length"},
		{"plain input min above max", &blockkit.PlainTextInputElement{MinLength: new(10), MaxLength: 5}, "min_length"},

		{"number input whole", blockkit.NewNumberInput("n", false).WithRange("1", "10"), ""},
		{"number input min above max", blockkit.NewNumberInput("n", true).WithRange("10", "1"), "min_value"},
		{"number input not a number", &blockkit.NumberInputElement{InitialValue: "abc"}, "initial_value"},
		{"number input decimal not allowed", &blockkit.NumberInputElement{InitialValue: "1.5"}, "initial_value"},
		{"number input decimal allowed", &blockkit.NumberInputElement{IsDecimalAllowed: true, InitialValue: "1.5"}, ""},

		{"file input max_files at limit", &blockkit.FileInputElement{MaxFiles: 10}, ""},
		{"file input max_files over limit", &blockkit.FileInputElement{MaxFiles: 11}, "max_files"},
		{"file input max_files negative", &blockkit.FileInputElement{MaxFiles: -1}, "max_files"},

		{"rich text input valid", blockkit.NewRichTextInput("r"), ""},
		{"rich text input needs action_id", &blockkit.RichTextInputElement{}, "action_id"},
		{"rich text input lines at limit", &blockkit.RichTextInputElement{ActionID: "r", MinLines: 1, MaxLines: 100}, ""},
		{"rich text input max_lines over limit", &blockkit.RichTextInputElement{ActionID: "r", MaxLines: 101}, "max_lines"},
		{"rich text input min above max", &blockkit.RichTextInputElement{ActionID: "r", MinLines: 5, MaxLines: 2}, "min_lines"},
		{"rich text input bad initial value", &blockkit.RichTextInputElement{ActionID: "r", InitialValue: blockkit.NewRichText()}, "initial_value.elements"},

		{"image element needs alt", &blockkit.ImageElement{ImageURL: "https://x.test"}, "alt_text"},
		{"image element url at limit", blockkit.NewImageElement(rep(3000), "a"), ""},
		{"image element url over limit", blockkit.NewImageElement(rep(3001), "a"), "image_url"},

		{"workflow button valid", blockkit.NewWorkflowButton("Run", "w", "https://slack.com/shortcuts/x"), ""},
		{"workflow button needs workflow", &blockkit.WorkflowButtonElement{Text: blockkit.NewPlainText("r"), ActionID: "w"}, "workflow"},
		{"workflow button needs trigger url", blockkit.NewWorkflowButton("Run", "w", ""), "workflow.trigger.url"},
		{"workflow button needs action_id", &blockkit.WorkflowButtonElement{Text: blockkit.NewPlainText("r"), Workflow: blockkit.NewWorkflow("u")}, "action_id"},
		{"workflow button text over limit", blockkit.NewWorkflowButton(rep(76), "w", "u"), "text.text"},
		{"workflow trigger parameter needs name", &blockkit.Workflow{Trigger: &blockkit.Trigger{URL: "u", CustomizableInputParameters: []blockkit.InputParameter{{Value: "v"}}}}, "trigger.customizable_input_parameters[0].name"},
	})
}

func TestLimitsCompositionObjects(t *testing.T) {
	t.Parallel()

	dialog := blockkit.NewConfirmationDialog

	runLimitCases(t, []limitCase{
		{"confirm title at limit", dialog(rep(100), "t", "c", "d"), ""},
		{"confirm title over limit", dialog(rep(101), "t", "c", "d"), "title.text"},
		{"confirm text at limit", dialog("t", rep(300), "c", "d"), ""},
		{"confirm text over limit", dialog("t", rep(301), "c", "d"), "text.text"},
		{"confirm button at limit", dialog("t", "t", rep(30), "d"), ""},
		{"confirm button over limit", dialog("t", "t", rep(31), "d"), "confirm.text"},
		{"confirm deny at limit", dialog("t", "t", "c", rep(30)), ""},
		{"confirm deny over limit", dialog("t", "t", "c", rep(31)), "deny.text"},
		{"confirm style danger", &blockkit.ConfirmationDialog{Title: blockkit.NewPlainText("t"), Text: blockkit.NewPlainText("t"), Confirm: blockkit.NewPlainText("c"), Deny: blockkit.NewPlainText("d"), Style: "danger"}, ""},
		{"confirm style unknown", &blockkit.ConfirmationDialog{Title: blockkit.NewPlainText("t"), Text: blockkit.NewPlainText("t"), Confirm: blockkit.NewPlainText("c"), Deny: blockkit.NewPlainText("d"), Style: "loud"}, "style"},
		{"confirm needs every field", &blockkit.ConfirmationDialog{}, "title"},
		{"text object at limit", blockkit.NewMrkdwn(rep(3000)), ""},
		{"text object over limit", blockkit.NewMrkdwn(rep(3001)), "text"},
		{"slack file needs one", &blockkit.SlackFile{}, rootPath},
		{"slack file url", &blockkit.SlackFile{URL: "https://x.test/f"}, ""},
		{"trigger needs url", &blockkit.Trigger{}, "url"},
		{"workflow needs trigger", &blockkit.Workflow{}, "trigger"},
		{"conversation filter needs a field", &blockkit.ConversationFilter{}, rootPath},
		{"option group needs options", &blockkit.OptionGroup{Label: blockkit.NewPlainText("l")}, "options"},
		{"option group label at limit", blockkit.NewOptionGroup(rep(75), opts(1)...), ""},
		{"option group label over limit", blockkit.NewOptionGroup(rep(76), opts(1)...), "label.text"},
	})
}
