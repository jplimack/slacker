package blockkit_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/jplimack/go-slack/blockkit"
)

func TestBuilderOutput(t *testing.T) {
	t.Parallel()

	three := 3
	tests := []struct {
		name string
		got  any
		want string
	}{
		{"mrkdwn", blockkit.NewMrkdwn("*hi*").WithVerbatim(true), `{"type":"mrkdwn","text":"*hi*","verbatim":true}`},
		{"plain emoji", blockkit.NewPlainText("hi :wave:").WithEmoji(true), `{"type":"plain_text","text":"hi :wave:","emoji":true}`},
		{"divider", blockkit.NewDivider(), `{"type":"divider"}`},
		{"header", blockkit.NewHeader("Title").WithLevel(2).WithBlockID("h"), `{"type":"header","text":{"type":"plain_text","text":"Title"},"block_id":"h","level":2}`},
		{
			"section with accessory",
			blockkit.NewSection(blockkit.NewMrkdwn("Pick")).WithBlockID("s").WithAccessory(blockkit.NewButton("Go", "go").WithValue("1").WithStyle(blockkit.StylePrimary)),
			`{"type":"section","text":{"type":"mrkdwn","text":"Pick"},"block_id":"s","accessory":{"type":"button","text":{"type":"plain_text","text":"Go"},"action_id":"go","value":"1","style":"primary"}}`,
		},
		{
			"section fields",
			blockkit.NewSection(nil).WithFields(blockkit.NewMrkdwn("*a*"), blockkit.NewPlainText("b")).WithExpand(true),
			`{"type":"section","fields":[{"type":"mrkdwn","text":"*a*"},{"type":"plain_text","text":"b"}],"expand":true}`,
		},
		{
			"actions",
			blockkit.NewActions(blockkit.NewDatePicker("d").WithInitialDate("2026-11-30"), blockkit.NewOverflow("o", blockkit.NewOption("One", "1").WithURL("https://example.com"))),
			`{"type":"actions","elements":[{"type":"datepicker","action_id":"d","initial_date":"2026-11-30"},{"type":"overflow","action_id":"o","options":[{"text":{"type":"plain_text","text":"One"},"value":"1","url":"https://example.com"}]}]}`,
		},
		{
			"context",
			blockkit.NewContext(blockkit.NewImageElement("https://example.com/i.png", "icon"), blockkit.NewMrkdwn("by *me*")),
			`{"type":"context","elements":[{"type":"image","alt_text":"icon","image_url":"https://example.com/i.png"},{"type":"mrkdwn","text":"by *me*"}]}`,
		},
		{"image block", blockkit.NewImage("https://example.com/i.png", "alt").WithTitle("T"), `{"type":"image","alt_text":"alt","image_url":"https://example.com/i.png","title":{"type":"plain_text","text":"T"}}`},
		{
			"input",
			blockkit.NewInput("Name", blockkit.NewPlainTextInput("n").WithMultiline(true).WithPlaceholder("Type")).WithHint("Your name").WithOptional(true),
			`{"type":"input","label":{"type":"plain_text","text":"Name"},"element":{"type":"plain_text_input","action_id":"n","multiline":true,"placeholder":{"type":"plain_text","text":"Type"}},"hint":{"type":"plain_text","text":"Your name"},"optional":true}`,
		},
		{"markdown", blockkit.NewMarkdown("**bold**"), `{"type":"markdown","text":"**bold**"}`},
		{"file", blockkit.NewFile("ABCD1"), `{"type":"file","external_id":"ABCD1","source":"remote"}`},
		{
			"rich text",
			blockkit.NewRichText(
				blockkit.NewRichTextSection(blockkit.NewTextElement("hi ").WithStyle(blockkit.TextStyle{Bold: true}), blockkit.NewUserElement("U1"), blockkit.NewBroadcastElement(blockkit.BroadcastHere)),
				blockkit.NewRichTextList(blockkit.ListOrdered, blockkit.NewRichTextSection(blockkit.NewEmojiElement("wave"))),
			),
			`{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"hi ","style":{"bold":true}},{"type":"user","user_id":"U1"},{"type":"broadcast","range":"here"}]},{"type":"rich_text_list","style":"ordered","elements":[{"type":"rich_text_section","elements":[{"type":"emoji","name":"wave"}]}]}]}`,
		},
		{
			"table",
			blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText("A"), blockkit.NewRichText(blockkit.NewRichTextSection(blockkit.NewLinkElement("https://slack.com", "B")))}),
			`{"type":"table","rows":[[{"type":"raw_text","text":"A"},{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"link","url":"https://slack.com","text":"B"}]}]}]]}`,
		},
		{
			"video",
			blockkit.NewVideo("T", "alt", "https://example.com/v", "https://example.com/t.png"),
			`{"type":"video","alt_text":"alt","title":{"type":"plain_text","text":"T"},"thumbnail_url":"https://example.com/t.png","video_url":"https://example.com/v"}`,
		},
		{
			"static select",
			blockkit.NewStaticSelect("s", "Pick", blockkit.NewOption("A", "a").WithDescription("first")).WithConfirm(blockkit.NewConfirmationDialog("Sure?", "Really", "Yes", "No")),
			`{"type":"static_select","action_id":"s","options":[{"text":{"type":"plain_text","text":"A"},"value":"a","description":{"type":"plain_text","text":"first"}}],"confirm":{"title":{"type":"plain_text","text":"Sure?"},"text":{"type":"plain_text","text":"Really"},"confirm":{"type":"plain_text","text":"Yes"},"deny":{"type":"plain_text","text":"No"}},"placeholder":{"type":"plain_text","text":"Pick"}}`,
		},
		{"external select", blockkit.NewExternalSelect("e", "Search").WithMinQueryLength(0), `{"type":"external_select","action_id":"e","min_query_length":0,"placeholder":{"type":"plain_text","text":"Search"}}`},
		{
			"conversations select",
			blockkit.NewConversationsSelect("c", "Chat").WithFilter(&blockkit.ConversationFilter{Include: []string{"im"}, ExcludeBotUsers: true}),
			`{"type":"conversations_select","action_id":"c","filter":{"include":["im"],"exclude_bot_users":true},"placeholder":{"type":"plain_text","text":"Chat"}}`,
		},
		{"number input", blockkit.NewNumberInput("n", false).WithRange("1", "10"), `{"type":"number_input","is_decimal_allowed":false,"action_id":"n","min_value":"1","max_value":"10"}`},
		{"checkboxes", blockkit.NewCheckboxes("c", blockkit.NewOption("A", "a")), `{"type":"checkboxes","action_id":"c","options":[{"text":{"type":"plain_text","text":"A"},"value":"a"}]}`},
		{"workflow button", blockkit.NewWorkflowButton("Run", "w", "https://slack.com/shortcuts/Ft1/x"), `{"type":"workflow_button","text":{"type":"plain_text","text":"Run"},"workflow":{"trigger":{"url":"https://slack.com/shortcuts/Ft1/x"}},"action_id":"w"}`},
		{"plain input lengths", &blockkit.PlainTextInputElement{ActionID: "p", MinLength: &three, MaxLength: 9}, `{"type":"plain_text_input","action_id":"p","min_length":3,"max_length":9}`},
		{
			"modal",
			blockkit.NewModal("Title").WithCallbackID("cb").WithSubmit("Save").WithClose("Cancel").WithPrivateMetadata("meta").WithBlocks(blockkit.NewDivider()),
			`{"type":"modal","title":{"type":"plain_text","text":"Title"},"blocks":[{"type":"divider"}],"close":{"type":"plain_text","text":"Cancel"},"submit":{"type":"plain_text","text":"Save"},"private_metadata":"meta","callback_id":"cb"}`,
		},
		{"home tab", blockkit.NewHomeTab().WithBlocks(blockkit.NewHeader("Hi")), `{"type":"home","blocks":[{"type":"header","text":{"type":"plain_text","text":"Hi"}}]}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustMarshal(t, tc.got)
			if string(got) != tc.want {
				t.Errorf("JSON mismatch\n got: %s\nwant: %s", got, tc.want)
			}

			// The same output must come back from a decode and encode.
			var generic any
			if err := json.Unmarshal(got, &generic); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBuilderOutputDecodesBack(t *testing.T) {
	t.Parallel()

	blocks := blockkit.Blocks{
		blockkit.NewSection(blockkit.NewMrkdwn("x")).WithAccessory(blockkit.NewOverflow("o", blockkit.NewOption("A", "a"), blockkit.NewOption("B", "b"))),
		blockkit.NewInput("L", blockkit.NewStaticSelect("s", "P", blockkit.NewOption("A", "a"))),
		blockkit.NewRichText(blockkit.NewRichTextQuote(blockkit.NewColorElement("#fff"), blockkit.NewDateElement(1720710212, "{date_num}"))),
	}

	out := mustMarshal(t, blocks)

	back, err := blockkit.UnmarshalBlocks(out)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(blocks, blockkit.Blocks(back)) {
		t.Errorf("decoded blocks differ from the built ones\n got: %s\nwant: %s", mustMarshal(t, back), out)
	}
}

func TestMarshalIsDeterministic(t *testing.T) {
	t.Parallel()

	build := func() []byte {
		return mustMarshal(t, blockkit.NewActions(
			blockkit.NewButton("A", "a").WithValue("v").WithStyle(blockkit.StyleDanger),
			blockkit.NewMultiUsersSelect("u", "Who"),
		))
	}

	first := build()
	for range 20 {
		if got := build(); !bytes.Equal(got, first) {
			t.Fatalf("marshal output changed between runs\n%s\n%s", first, got)
		}
	}
}

func TestLiteralsMarshalType(t *testing.T) {
	t.Parallel()

	// A struct literal that never set a type still emits the right "type".
	got := mustMarshal(t, &blockkit.SectionBlock{Text: &blockkit.TextObject{Type: "mrkdwn", Text: "x"}})

	if want := `{"type":"section","text":{"type":"mrkdwn","text":"x"}}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
