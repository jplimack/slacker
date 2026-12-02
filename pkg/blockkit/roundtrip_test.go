package blockkit_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tx0tx/slacker/pkg/blockkit"
)

// normalise decodes JSON into plain values and drops false booleans: every
// documented boolean defaults to false, so an explicit false in a doc example
// is the same payload as an omitted one.
func normalise(t *testing.T, data []byte) any {
	t.Helper()

	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}

	return dropFalse(v)
}

func dropFalse(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if b, ok := e.(bool); ok && !b {
				delete(x, k)

				continue
			}

			x[k] = dropFalse(e)
		}

		return x
	case []any:
		for i, e := range x {
			x[i] = dropFalse(e)
		}

		return x
	default:
		return v
	}
}

func exampleFiles(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob("testdata/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found: %v", err)
	}

	return files
}

var blockTypes = map[string]bool{
	"actions": true, "context": true, "divider": true, "file": true, "header": true, "image_block": true,
	"input": true, "markdown": true, "rich_text": true, "section": true, "table": true, "video": true,
}

// roundTrip decodes an example the way its shape says and encodes it again.
func roundTrip(t *testing.T, data []byte) ([]byte, []byte) {
	t.Helper()

	var head struct {
		Type   string          `json:"type"`
		Blocks json.RawMessage `json:"blocks"`
		Text   json.RawMessage `json:"text"`
		Value  json.RawMessage `json:"value"`
	}

	if err := json.Unmarshal(data, &head); err != nil {
		t.Fatal(err)
	}

	switch {
	case head.Type == blockkit.ViewModal || head.Type == blockkit.ViewHome:
		var v blockkit.View
		if err := json.Unmarshal(data, &v); err != nil {
			t.Fatalf("decode view: %v", err)
		}

		return mustMarshal(t, &v), data
	case head.Type == "" && head.Blocks != nil:
		bs, err := blockkit.UnmarshalBlocks(head.Blocks)
		if err != nil {
			t.Fatalf("decode blocks: %v", err)
		}

		return mustMarshal(t, blockkit.Blocks(bs)), head.Blocks
	case head.Type == "" && head.Text != nil && head.Value != nil:
		var o blockkit.Option
		if err := json.Unmarshal(data, &o); err != nil {
			t.Fatalf("decode option: %v", err)
		}

		return mustMarshal(t, &o), data
	case isBlockType(head.Type):
		bs, err := blockkit.UnmarshalBlocks(append(append([]byte("["), data...), ']'))
		if err != nil {
			t.Fatalf("decode block: %v", err)
		}

		return mustMarshal(t, blockkit.Blocks(bs)), append(append([]byte("["), data...), ']')
	default:
		es, err := blockkit.UnmarshalElements(append(append([]byte("["), data...), ']'))
		if err != nil {
			t.Fatalf("decode element: %v", err)
		}

		return mustMarshal(t, blockkit.Elements(es)), append(append([]byte("["), data...), ']')
	}
}

func isBlockType(typ string) bool {
	return blockTypes[typ]
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T: %v", v, err)
	}

	return b
}

func TestDocExamplesRoundTrip(t *testing.T) {
	t.Parallel()

	for _, file := range exampleFiles(t) {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			back, want := roundTrip(t, data)
			if got, exp := normalise(t, back), normalise(t, want); !reflect.DeepEqual(got, exp) {
				t.Errorf("round trip changed the example\n got: %s\nwant: %s", back, bytes.TrimSpace(want))
			}
		})
	}
}

// collectTypes gathers every "type" value in a decoded JSON document.
func collectTypes(v any, into map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		if s, ok := x["type"].(string); ok {
			into[s] = true
		}

		for _, e := range x {
			collectTypes(e, into)
		}
	case []any:
		for _, e := range x {
			collectTypes(e, into)
		}
	}
}

func TestDocExamplesCoverEveryType(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}

	for _, file := range exampleFiles(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		var v any
		if err = json.Unmarshal(data, &v); err != nil {
			t.Fatal(err)
		}

		collectTypes(v, seen)
	}

	want := []string{
		"actions", "context", "divider", "file", "header", "image", "input", "markdown", "rich_text", "section",
		"table", "video",
		"button", "checkboxes", "datepicker", "datetimepicker", "email_text_input", "file_input",
		"multi_static_select", "multi_external_select", "multi_users_select", "multi_conversations_select",
		"multi_channels_select", "number_input", "overflow", "plain_text_input", "radio_buttons",
		"rich_text_input", "static_select", "external_select", "users_select", "conversations_select",
		"channels_select", "timepicker", "url_text_input", "workflow_button",
		"rich_text_section", "rich_text_list", "rich_text_preformatted", "rich_text_quote", "text", "link",
		"emoji", "user", "usergroup", "channel", "broadcast", "date", "color",
		"plain_text", "mrkdwn", "raw_text", "modal", "home",
	}

	for _, typ := range want {
		if !seen[typ] {
			t.Errorf("no doc example uses type %q", typ)
		}
	}
}

func TestDocExamplesValidate(t *testing.T) {
	t.Parallel()

	for _, file := range exampleFiles(t) {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			var head struct {
				Type   string          `json:"type"`
				Blocks json.RawMessage `json:"blocks"`
			}

			if err = json.Unmarshal(data, &head); err != nil {
				t.Fatal(err)
			}

			switch {
			case head.Type == blockkit.ViewModal || head.Type == blockkit.ViewHome:
				validateViewExample(t, data)
			case head.Type == "" && head.Blocks != nil:
				bs, decodeErr := blockkit.UnmarshalBlocks(head.Blocks)
				if decodeErr != nil {
					t.Fatal(decodeErr)
				}

				validOnSomeSurface(t, bs)
			default:
				// A bare element or option: covered by the round trip test.
			}
		})
	}
}

func validateViewExample(t *testing.T, data []byte) {
	t.Helper()

	var v blockkit.View
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}

	if err := v.Validate(); err != nil {
		t.Errorf("view does not validate: %v", err)
	}
}

func validOnSomeSurface(t *testing.T, bs []blockkit.Block) {
	t.Helper()

	var last error

	for _, s := range []blockkit.Surface{blockkit.SurfaceMessage, blockkit.SurfaceModal, blockkit.SurfaceHomeTab} {
		last = blockkit.ValidateBlocks(s, bs)
		if last == nil {
			return
		}
	}

	t.Errorf("blocks validate on no surface: %v", last)
}

func TestUnknownTypesRoundTrip(t *testing.T) {
	t.Parallel()

	const in = `[{"type":"future_block","anything":{"nested":[1,2,3]},"flag":true},` +
		`{"type":"actions","elements":[{"type":"future_element","x":1},{"type":"button","text":{"type":"plain_text","text":"Go"}}]},` +
		`{"type":"table","rows":[[{"type":"raw_number","value":42}]]}]`

	bs, err := blockkit.UnmarshalBlocks([]byte(in))
	if err != nil {
		t.Fatal(err)
	}

	if u, ok := bs[0].(*blockkit.UnknownBlock); !ok || u.Type != "future_block" || u.BlockType() != "future_block" {
		t.Fatalf("first block = %#v, want an UnknownBlock", bs[0])
	}

	acts, isActions := bs[1].(*blockkit.ActionsBlock)
	if !isActions {
		t.Fatalf("second block = %T", bs[1])
	}

	if _, isUnknown := acts.Elements[0].(*blockkit.UnknownElement); !isUnknown {
		t.Errorf("first element = %T, want UnknownElement", acts.Elements[0])
	}

	if _, isButton := acts.Elements[1].(*blockkit.ButtonElement); !isButton {
		t.Errorf("second element = %T, want ButtonElement", acts.Elements[1])
	}

	if err = blockkit.ValidateBlocks(blockkit.SurfaceMessage, bs); err != nil {
		t.Errorf("unknown types must not fail validation: %v", err)
	}

	out := mustMarshal(t, blockkit.Blocks(bs))
	if !reflect.DeepEqual(normalise(t, out), normalise(t, []byte(in))) {
		t.Errorf("unknown types did not round trip\n got: %s\nwant: %s", out, in)
	}
}

func TestUnmarshalErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"not an array":     `{"type":"divider"}`,
		"missing type":     `[{"block_id":"x"}]`,
		"wrong field type": `[{"type":"section","text":"plain string"}]`,
		"bad accessory":    `[{"type":"section","text":{"type":"mrkdwn","text":"x"},"accessory":{"text":"no type"}}]`,
		"bad element":      `[{"type":"actions","elements":[{"nope":1}]}]`,
		"bad table cell":   `[{"type":"table","rows":[[{"nope":1}]]}]`,
	}

	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := blockkit.UnmarshalBlocks([]byte(in)); err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}
