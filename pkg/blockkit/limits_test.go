package blockkit_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/tx0tx/slacker/pkg/blockkit"
)

func rep(n int) string { return strings.Repeat("a", n) }

func opts(n int) []*blockkit.Option {
	out := make([]*blockkit.Option, n)
	for i := range out {
		out[i] = blockkit.NewOption("o", "v")
	}

	return out
}

func groups(n, perGroup int) []*blockkit.OptionGroup {
	out := make([]*blockkit.OptionGroup, n)
	for i := range out {
		out[i] = blockkit.NewOptionGroup("g", opts(perGroup)...)
	}

	return out
}

func texts(n int) []*blockkit.TextObject {
	out := make([]*blockkit.TextObject, n)
	for i := range out {
		out[i] = blockkit.NewMrkdwn("t")
	}

	return out
}

func buttons(n int) []blockkit.Element {
	out := make([]blockkit.Element, n)
	for i := range out {
		out[i] = blockkit.NewButton("b", "a")
	}

	return out
}

func rawRow(n int) blockkit.TableRow {
	row := make(blockkit.TableRow, n)
	for i := range row {
		row[i] = blockkit.NewRawText("c")
	}

	return row
}

func plainBlocks(n int) []blockkit.Block {
	out := make([]blockkit.Block, n)
	for i := range out {
		out[i] = blockkit.NewDivider()
	}

	return out
}

// errPaths lists the Path of every ValidationError inside err.
func errPaths(err error) []string {
	if err == nil {
		return nil
	}

	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		var out []string
		for _, e := range joined.Unwrap() {
			out = append(out, errPaths(e)...)
		}

		return out
	}

	if ve, ok := errors.AsType[*blockkit.ValidationError](err); ok {
		if ve.Path == "" {
			return []string{rootPath}
		}

		return []string{ve.Path}
	}

	return []string{"<not a ValidationError: " + err.Error() + ">"}
}

// rootPath stands for an error on the validated value itself.
const rootPath = "."

type limitCase struct {
	name string
	v    interface{ Validate() error }
	// path is the ValidationError path expected, rootPath for the value
	// itself; empty means valid.
	path string
}

func runLimitCases(t *testing.T, cases []limitCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.v.Validate()
			if tc.path == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}

				return
			}

			if err == nil {
				t.Fatalf("want an error at %q, got nil", tc.path)
			}

			if !errors.Is(err, blockkit.ErrInvalid) {
				t.Errorf("error does not match ErrInvalid: %v", err)
			}

			if paths := errPaths(err); !slices.Contains(paths, tc.path) {
				t.Errorf("want an error at %q, got paths %q (%v)", tc.path, paths, err)
			}
		})
	}
}

func okSection() *blockkit.SectionBlock { return blockkit.NewSection(blockkit.NewMrkdwn("x")) }

func TestLimitsTextAndBlocks(t *testing.T) {
	t.Parallel()

	runLimitCases(t, []limitCase{
		{"section text at limit", blockkit.NewSection(blockkit.NewMrkdwn(rep(3000))), ""},
		{"section text over limit", blockkit.NewSection(blockkit.NewMrkdwn(rep(3001))), "text.text"},
		{"section empty text", blockkit.NewSection(blockkit.NewMrkdwn("")), "text.text"},
		{"section needs text or fields", &blockkit.SectionBlock{}, rootPath},
		{"section fields at limit", &blockkit.SectionBlock{Fields: texts(10)}, ""},
		{"section fields over limit", &blockkit.SectionBlock{Fields: texts(11)}, "fields"},
		{"section field at limit", &blockkit.SectionBlock{Fields: []*blockkit.TextObject{blockkit.NewMrkdwn(rep(2000))}}, ""},
		{"section field over limit", &blockkit.SectionBlock{Fields: []*blockkit.TextObject{blockkit.NewMrkdwn(rep(2001))}}, "fields[0].text"},
		{"section block_id at limit", okSection().WithBlockID(rep(255)), ""},
		{"section block_id over limit", okSection().WithBlockID(rep(256)), "block_id"},
		{"section accessory not allowed", okSection().WithAccessory(blockkit.NewPlainTextInput("p")), "accessory"},
		{"section accessory invalid", okSection().WithAccessory(blockkit.NewButton(rep(76), "a")), "accessory.text.text"},
		{"text emoji on mrkdwn", blockkit.NewSection(blockkit.NewMrkdwn("x").WithEmoji(true)), "text.emoji"},
		{"text verbatim on plain_text", blockkit.NewSection(blockkit.NewPlainText("x").WithVerbatim(true)), "text.verbatim"},
		{"text unknown type", blockkit.NewSection(&blockkit.TextObject{Type: "html", Text: "x"}), "text.type"},

		{"header text at limit", blockkit.NewHeader(rep(150)), ""},
		{"header text over limit", blockkit.NewHeader(rep(151)), "text.text"},
		{"header text must be plain", &blockkit.HeaderBlock{Text: blockkit.NewMrkdwn("x")}, "text.type"},
		{"header level 4", blockkit.NewHeader("x").WithLevel(4), ""},
		{"header level 5", blockkit.NewHeader("x").WithLevel(5), "level"},
		{"header text required", &blockkit.HeaderBlock{}, "text"},

		{"actions at limit", blockkit.NewActions(buttons(25)...), ""},
		{"actions over limit", blockkit.NewActions(buttons(26)...), "elements"},
		{"actions empty", blockkit.NewActions(), "elements"},
		{"actions element not allowed", blockkit.NewActions(blockkit.NewPlainTextInput("p")), "elements[0]"},
		{"actions element invalid", blockkit.NewActions(blockkit.NewButton("b", rep(256))), "elements[0].action_id"},

		{"context at limit", blockkit.NewContext(append(buttonsAsContext(9), blockkit.NewMrkdwn("x"))...), ""},
		{"context over limit", blockkit.NewContext(append(buttonsAsContext(10), blockkit.NewMrkdwn("x"))...), "elements"},
		{"context element not allowed", blockkit.NewContext(blockkit.NewButton("b", "a")), "elements[0]"},

		{"divider block_id over limit", blockkit.NewDivider().WithBlockID(rep(256)), "block_id"},

		{"file block valid", blockkit.NewFile("E1"), ""},
		{"file block needs external_id", &blockkit.FileBlock{Source: "remote"}, "external_id"},
		{"file block source must be remote", &blockkit.FileBlock{ExternalID: "E", Source: "local"}, "source"},

		{"image alt at limit", blockkit.NewImage("https://x.test/i.png", rep(2000)), ""},
		{"image alt over limit", blockkit.NewImage("https://x.test/i.png", rep(2001)), "alt_text"},
		{"image url at limit", blockkit.NewImage(rep(3000), "alt"), ""},
		{"image url over limit", blockkit.NewImage(rep(3001), "alt"), "image_url"},
		{"image needs a source", &blockkit.ImageBlock{AltText: "alt"}, rootPath},
		{"image takes one source", &blockkit.ImageBlock{AltText: "a", ImageURL: "https://x.test", SlackFile: &blockkit.SlackFile{ID: "F1"}}, rootPath},
		{"image title at limit", blockkit.NewImage("https://x.test", "a").WithTitle(rep(2000)), ""},
		{"image title over limit", blockkit.NewImage("https://x.test", "a").WithTitle(rep(2001)), "title.text"},
		{"image slack_file with both", &blockkit.ImageBlock{AltText: "a", SlackFile: &blockkit.SlackFile{ID: "F1", URL: "u"}}, "slack_file"},
		{"image slack_file with id", &blockkit.ImageBlock{AltText: "a", SlackFile: &blockkit.SlackFile{ID: "F1"}}, ""},

		{"input label at limit", blockkit.NewInput(rep(2000), blockkit.NewPlainTextInput("p")), ""},
		{"input label over limit", blockkit.NewInput(rep(2001), blockkit.NewPlainTextInput("p")), "label.text"},
		{"input hint at limit", blockkit.NewInput("l", blockkit.NewPlainTextInput("p")).WithHint(rep(2000)), ""},
		{"input hint over limit", blockkit.NewInput("l", blockkit.NewPlainTextInput("p")).WithHint(rep(2001)), "hint.text"},
		{"input element required", &blockkit.InputBlock{Label: blockkit.NewPlainText("l")}, "element"},
		{"input element not allowed", blockkit.NewInput("l", blockkit.NewButton("b", "a")), "element"},
		{"input dispatch with file_input", blockkit.NewInput("l", blockkit.NewFileInput("f")).WithDispatchAction(true), "dispatch_action"},
		{"input dispatch with text", blockkit.NewInput("l", blockkit.NewPlainTextInput("p")).WithDispatchAction(true), ""},

		{"markdown at limit", blockkit.NewMarkdown(rep(12000)), ""},
		{"markdown over limit", blockkit.NewMarkdown(rep(12001)), "text"},
		{"markdown text required", blockkit.NewMarkdown(""), "text"},

		{"rich_text element allowed", blockkit.NewRichText(blockkit.NewRichTextSection(blockkit.NewTextElement("x"))), ""},
		{"rich_text needs elements", blockkit.NewRichText(), "elements"},
		{"rich_text rejects inline element", blockkit.NewRichText(blockkit.NewTextElement("x")), "elements[0]"},
		{"rich_text section rejects container", blockkit.NewRichText(blockkit.NewRichTextSection(blockkit.NewRichTextSection())), "elements[0].elements[0]"},
		{"rich_text preformatted accepts text and link", blockkit.NewRichText(blockkit.NewRichTextPreformatted(blockkit.NewTextElement("x"), blockkit.NewLinkElement("https://x.test", ""))), ""},
		{"rich_text preformatted rejects emoji", blockkit.NewRichText(blockkit.NewRichTextPreformatted(blockkit.NewEmojiElement("x"))), "elements[0].elements[0]"},
		{"rich_text list style", blockkit.NewRichTextList("roman", blockkit.NewRichTextSection(blockkit.NewTextElement("x"))), "style"},
		{"rich_text broadcast range", blockkit.NewBroadcastElement("nobody"), "range"},
		{"rich_text text required", blockkit.NewTextElement(""), "text"},
		{"rich_text link needs url", blockkit.NewLinkElement("", "x"), "url"},
		{"rich_text date needs format", blockkit.NewDateElement(1, ""), "format"},
		{"rich_text user needs id", blockkit.NewUserElement(""), "user_id"},

		{"table 100 rows", blockkit.NewTable(repeatRows(100, rawRow(1))...), ""},
		{"table 101 rows", blockkit.NewTable(repeatRows(101, rawRow(1))...), "rows"},
		{"table 20 cells", blockkit.NewTable(rawRow(20)), ""},
		{"table 21 cells", blockkit.NewTable(rawRow(21)), "rows[0]"},
		{"table 20 column settings", &blockkit.TableBlock{Rows: []blockkit.TableRow{rawRow(1)}, ColumnSettings: make([]*blockkit.ColumnSetting, 20)}, ""},
		{"table 21 column settings", &blockkit.TableBlock{Rows: []blockkit.TableRow{rawRow(1)}, ColumnSettings: make([]*blockkit.ColumnSetting, 21)}, "column_settings"},
		{"table align", &blockkit.TableBlock{Rows: []blockkit.TableRow{rawRow(1)}, ColumnSettings: []*blockkit.ColumnSetting{{Align: "middle"}}}, "column_settings[0].align"},
		{"table chars at limit", blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(10000))}), ""},
		{"table chars over limit", blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(10001))}), rootPath},
		{"table needs rows", blockkit.NewTable(), "rows"},

		{"video valid", okVideo(), ""},
		{"video title under 200", withVideoTitle(rep(199)), ""},
		{"video title at 200", withVideoTitle(rep(200)), "title.text"},
		{"video author under 50", withVideoAuthor(rep(49)), ""},
		{"video author at 50", withVideoAuthor(rep(50)), "author_name"},
		{"video url must be https", blockkit.NewVideo("t", "a", "http://x.test/v", "https://x.test/t.png"), "video_url"},
		{"video needs thumbnail", blockkit.NewVideo("t", "a", "https://x.test/v", ""), "thumbnail_url"},
		{"video needs alt text", blockkit.NewVideo("t", "", "https://x.test/v", "https://x.test/t.png"), "alt_text"},
	})
}

func buttonsAsContext(n int) []blockkit.Element {
	out := make([]blockkit.Element, n)
	for i := range out {
		out[i] = blockkit.NewImageElement("https://x.test/i.png", "i")
	}

	return out
}

func repeatRows(n int, row blockkit.TableRow) []blockkit.TableRow {
	out := make([]blockkit.TableRow, n)
	for i := range out {
		out[i] = row
	}

	return out
}

func okVideo() *blockkit.VideoBlock {
	return blockkit.NewVideo("t", "a", "https://x.test/v", "https://x.test/t.png")
}

func withVideoTitle(s string) *blockkit.VideoBlock {
	v := okVideo()
	v.Title = blockkit.NewPlainText(s)

	return v
}

func withVideoAuthor(s string) *blockkit.VideoBlock {
	v := okVideo()
	v.AuthorName = s

	return v
}
