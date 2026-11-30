package blockkit_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jplimack/go-slack/blockkit"
)

func TestValidateBlocksSurfaces(t *testing.T) {
	t.Parallel()

	input := func(el blockkit.Element) blockkit.Block { return blockkit.NewInput("l", el) }
	table := blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText("a")})

	tests := []struct {
		name    string
		surface blockkit.Surface
		blocks  []blockkit.Block
		path    string // expected error path; empty means valid
	}{
		{"message at 50 blocks", blockkit.SurfaceMessage, plainBlocks(50), ""},
		{"message over 50 blocks", blockkit.SurfaceMessage, plainBlocks(51), "blocks"},
		{"modal at 100 blocks", blockkit.SurfaceModal, plainBlocks(100), ""},
		{"modal over 100 blocks", blockkit.SurfaceModal, plainBlocks(101), "blocks"},
		{"home tab at 100 blocks", blockkit.SurfaceHomeTab, plainBlocks(100), ""},
		{"home tab over 100 blocks", blockkit.SurfaceHomeTab, plainBlocks(101), "blocks"},
		{"unknown surface", blockkit.Surface(0), plainBlocks(1), "blocks"},
		{"null block", blockkit.SurfaceMessage, []blockkit.Block{nil}, "blocks[0]"},

		{"file block in message", blockkit.SurfaceMessage, []blockkit.Block{blockkit.NewFile("E")}, ""},
		{"file block in modal", blockkit.SurfaceModal, []blockkit.Block{blockkit.NewFile("E")}, "blocks[0]"},
		{"markdown in message", blockkit.SurfaceMessage, []blockkit.Block{blockkit.NewMarkdown("x")}, ""},
		{"markdown in home tab", blockkit.SurfaceHomeTab, []blockkit.Block{blockkit.NewMarkdown("x")}, "blocks[0]"},
		{"table in message", blockkit.SurfaceMessage, []blockkit.Block{table}, ""},
		{"table in home tab", blockkit.SurfaceHomeTab, []blockkit.Block{table}, ""},
		{"table in modal", blockkit.SurfaceModal, []blockkit.Block{table}, "blocks[0]"},

		{"datetimepicker in modal", blockkit.SurfaceModal, []blockkit.Block{input(blockkit.NewDatetimePicker("d"))}, ""},
		{"datetimepicker in home tab", blockkit.SurfaceHomeTab, []blockkit.Block{input(blockkit.NewDatetimePicker("d"))}, "blocks[0].element"},
		{"email input in modal", blockkit.SurfaceModal, []blockkit.Block{input(blockkit.NewEmailInput("e"))}, ""},
		{"email input in message", blockkit.SurfaceMessage, []blockkit.Block{input(blockkit.NewEmailInput("e"))}, "blocks[0].element"},
		{"number input in home tab", blockkit.SurfaceHomeTab, []blockkit.Block{input(blockkit.NewNumberInput("n", true))}, "blocks[0].element"},
		{"rich text input in message", blockkit.SurfaceMessage, []blockkit.Block{input(blockkit.NewRichTextInput("r"))}, "blocks[0].element"},
		{"rich text input in home tab", blockkit.SurfaceHomeTab, []blockkit.Block{input(blockkit.NewRichTextInput("r"))}, ""},
		{
			"workflow button in modal", blockkit.SurfaceModal,
			[]blockkit.Block{blockkit.NewActions(blockkit.NewWorkflowButton("r", "w", "u"))},
			"blocks[0].elements[0]",
		},
		{
			"workflow button accessory in message", blockkit.SurfaceMessage,
			[]blockkit.Block{okSection().WithAccessory(blockkit.NewWorkflowButton("r", "w", "u"))},
			"",
		},

		{"block problem keeps its index", blockkit.SurfaceMessage, []blockkit.Block{blockkit.NewDivider(), okSection().WithAccessory(blockkit.NewStaticSelect("s", "p", opts(101)...))}, "blocks[1].accessory.options"},
		{"markdown 12000 in all", blockkit.SurfaceMessage, []blockkit.Block{blockkit.NewMarkdown(rep(6000)), blockkit.NewMarkdown(rep(6000))}, ""},
		{"markdown over 12000 in all", blockkit.SurfaceMessage, []blockkit.Block{blockkit.NewMarkdown(rep(6000)), blockkit.NewMarkdown(rep(6001))}, "blocks"},
		{
			"table cells 10000 in all", blockkit.SurfaceMessage,
			[]blockkit.Block{blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(5000))}), blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(5000))})},
			"",
		},
		{
			"table cells over 10000 in all", blockkit.SurfaceMessage,
			[]blockkit.Block{blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(5000))}), blockkit.NewTable(blockkit.TableRow{blockkit.NewRawText(rep(5001))})},
			"blocks",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := blockkit.ValidateBlocks(tc.surface, tc.blocks)
			if tc.path == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}

				return
			}

			if !errors.Is(err, blockkit.ErrInvalid) {
				t.Fatalf("want an ErrInvalid error, got %v", err)
			}

			if paths := errPaths(err); !slices.Contains(paths, tc.path) {
				t.Errorf("want an error at %q, got %q", tc.path, paths)
			}
		})
	}
}

func TestViewLimits(t *testing.T) {
	t.Parallel()

	modal := func() *blockkit.View { return blockkit.NewModal("T").WithBlocks(blockkit.NewDivider()) }
	home := func() *blockkit.View { return blockkit.NewHomeTab().WithBlocks(blockkit.NewDivider()) }
	withInput := func() *blockkit.View {
		return blockkit.NewModal("T").WithBlocks(blockkit.NewInput("l", blockkit.NewPlainTextInput("p")))
	}

	runLimitCases(t, []limitCase{
		{"modal title at limit", blockkit.NewModal(rep(24)).WithBlocks(blockkit.NewDivider()), ""},
		{"modal title over limit", blockkit.NewModal(rep(25)).WithBlocks(blockkit.NewDivider()), "title.text"},
		{"modal needs title", &blockkit.View{Type: "modal", Blocks: blockkit.Blocks{blockkit.NewDivider()}}, "title"},
		{"modal submit at limit", modal().WithSubmit(rep(24)), ""},
		{"modal submit over limit", modal().WithSubmit(rep(25)), "submit.text"},
		{"modal close at limit", modal().WithClose(rep(24)), ""},
		{"modal close over limit", modal().WithClose(rep(25)), "close.text"},
		{"modal input needs submit", withInput(), "submit"},
		{"modal input with submit", withInput().WithSubmit("Go"), ""},
		{"modal private_metadata at limit", modal().WithPrivateMetadata(rep(3000)), ""},
		{"modal private_metadata over limit", modal().WithPrivateMetadata(rep(3001)), "private_metadata"},
		{"modal callback_id at limit", modal().WithCallbackID(rep(255)), ""},
		{"modal callback_id over limit", modal().WithCallbackID(rep(256)), "callback_id"},
		{"modal external_id", modal().WithExternalID("ext-1"), ""},
		{"modal needs blocks", blockkit.NewModal("T"), "blocks"},
		{"modal at 100 blocks", blockkit.NewModal("T").WithBlocks(plainBlocks(100)...), ""},
		{"modal over 100 blocks", blockkit.NewModal("T").WithBlocks(plainBlocks(101)...), "blocks"},
		{"modal block problem path", blockkit.NewModal("T").WithBlocks(blockkit.NewHeader(rep(151))), "blocks[0].text.text"},
		{"modal rejects file block", blockkit.NewModal("T").WithBlocks(blockkit.NewFile("E")), "blocks[0]"},
		{"home tab valid", home(), ""},
		{"home tab needs no title", home().WithCallbackID("x"), ""},
		{"home tab needs blocks", blockkit.NewHomeTab(), "blocks"},
		{"home tab at 100 blocks", blockkit.NewHomeTab().WithBlocks(plainBlocks(100)...), ""},
		{"home tab over 100 blocks", blockkit.NewHomeTab().WithBlocks(plainBlocks(101)...), "blocks"},
		{"home tab private_metadata over limit", home().WithPrivateMetadata(rep(3001)), "private_metadata"},
		{"view type unknown", &blockkit.View{Type: "dialog"}, "type"},
	})
}

type fakeCaller struct {
	method string
	args   any
	resp   string
	err    error
}

func (f *fakeCaller) Call(_ context.Context, method string, args, out any) error {
	f.method, f.args = method, args

	if f.resp != "" {
		if err := json.Unmarshal([]byte(f.resp), out); err != nil {
			return err
		}
	}

	return f.err
}

func TestValidateRemote(t *testing.T) {
	t.Parallel()

	blocks := []blockkit.Block{blockkit.NewSection(blockkit.NewMrkdwn("hi"))}
	errTransport := errors.New("connection reset")
	errNotOK := errors.New("slack: invalid_blocks")

	const invalid = `{"ok":false,"error":"invalid_blocks","errors":[{"code":"failed_constraint","message":"unsupported type: invalid","pointer":"/0/text/type","constraint":{"type":"enum","expected":["plain_text","mrkdwn"]}}]}`

	tests := []struct {
		name         string
		caller       *fakeCaller
		wantErr      bool
		wantInvalid  bool
		wantContains string
		wantIs       error
	}{
		{name: "ok", caller: &fakeCaller{resp: `{"ok":true}`}},
		{name: "problems with ok false and no error", caller: &fakeCaller{resp: invalid}, wantErr: true, wantInvalid: true, wantContains: "blocks[0].text.type: unsupported type: invalid"},
		{name: "problems with a caller error", caller: &fakeCaller{resp: invalid, err: errNotOK}, wantErr: true, wantInvalid: true, wantIs: errNotOK},
		{name: "invalid arguments", caller: &fakeCaller{resp: `{"ok":false,"error":"invalid_arguments","response_metadata":{"messages":["must provide exactly one of blocks"]}}`, err: errNotOK}, wantErr: true, wantContains: "must provide exactly one of blocks"},
		{name: "transport failure", caller: &fakeCaller{err: errTransport}, wantErr: true, wantIs: errTransport},
		{name: "ok false without detail", caller: &fakeCaller{resp: `{"ok":false}`}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := blockkit.Validate(t.Context(), tc.caller, blocks)
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("want nil, got %v", err)
				}

				return
			}

			if err == nil {
				t.Fatal("want an error, got nil")
			}

			if got := errors.Is(err, blockkit.ErrInvalid); got != tc.wantInvalid {
				t.Errorf("errors.Is(err, ErrInvalid) = %v, want %v (%v)", got, tc.wantInvalid, err)
			}

			if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
				t.Errorf("error does not wrap %v: %v", tc.wantIs, err)
			}

			if tc.wantContains != "" && !strings.Contains(err.Error(), tc.wantContains) {
				t.Errorf("error %q does not contain %q", err, tc.wantContains)
			}
		})
	}
}

func TestValidateRemoteRequest(t *testing.T) {
	t.Parallel()

	fake := &fakeCaller{resp: `{"ok":true}`}

	if err := blockkit.Validate(t.Context(), fake, []blockkit.Block{blockkit.NewDivider()}); err != nil {
		t.Fatal(err)
	}

	if fake.method != "blocks.validate" {
		t.Errorf("method = %q, want blocks.validate", fake.method)
	}

	body := mustMarshal(t, fake.args)
	if want := `{"blocks":"[{\"type\":\"divider\"}]"}`; string(body) != want {
		t.Errorf("request body = %s, want %s", body, want)
	}
}

func TestValidateRemoteNilCaller(t *testing.T) {
	t.Parallel()

	if err := blockkit.Validate(t.Context(), nil, nil); err == nil {
		t.Error("want an error for a nil Caller")
	}
}

func TestRemoteProblemPath(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"/0/text/type":                 "blocks[0].text.type",
		"/2/accessory/options/1/value": "blocks[2].accessory.options[1].value",
		"":                             "blocks",
		"/a~1b":                        "blocks.a/b",
	}

	for pointer, want := range tests {
		if got := (blockkit.RemoteProblem{Pointer: pointer}).Path(); got != want {
			t.Errorf("Path(%q) = %q, want %q", pointer, got, want)
		}
	}
}

func TestValidationErrorFormat(t *testing.T) {
	t.Parallel()

	err := blockkit.ValidateBlocks(blockkit.SurfaceMessage, []blockkit.Block{
		blockkit.NewDivider(),
		blockkit.NewDivider(),
		okSection().WithAccessory(blockkit.NewOverflow("o", blockkit.NewOption(rep(76), "v"))),
	})

	var ve *blockkit.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want a ValidationError, got %v", err)
	}

	if ve.Path != "blocks[2].accessory.options[0].text.text" {
		t.Errorf("Path = %q", ve.Path)
	}

	if want := "blockkit: blocks[2].accessory.options[0].text.text: is 76 characters, the maximum is 75"; ve.Error() != want {
		t.Errorf("Error() = %q, want %q", ve.Error(), want)
	}
}

func TestSeveralProblemsAreJoined(t *testing.T) {
	t.Parallel()

	err := blockkit.NewSection(blockkit.NewMrkdwn(rep(3001))).WithBlockID(rep(256)).Validate()

	if paths := errPaths(err); len(paths) != 2 {
		t.Errorf("want 2 problems, got %q", paths)
	}

	if !errors.Is(err, blockkit.ErrInvalid) {
		t.Error("joined error must match ErrInvalid")
	}
}
