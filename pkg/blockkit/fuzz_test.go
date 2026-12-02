package blockkit_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tx0tx/slacker/pkg/blockkit"
)

func seedFromTestdata(f *testing.F, prefix string) {
	f.Helper()

	files, err := filepath.Glob("testdata/" + prefix + "*.json")
	if err != nil {
		f.Fatal(err)
	}

	for _, file := range files {
		b, rerr := os.ReadFile(file)
		if rerr != nil {
			f.Fatal(rerr)
		}

		f.Add(b)
	}
}

// FuzzUnmarshalBlocks: decoding may fail but not panic, and what decodes must marshal to JSON
// and validate without panicking.
func FuzzUnmarshalBlocks(f *testing.F) {
	seedFromTestdata(f, "blocks_")
	f.Add([]byte(`[{"type":"divider"}]`))
	f.Add([]byte(`[{"type":"made_up","x":1}]`))
	f.Add([]byte(`{}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		// The testdata files hold one block each; a seed that is an object is wrapped by the
		// array form below so both shapes get exercised.
		inputs := [][]byte{data}
		if trimmed := strings.TrimSpace(string(data)); strings.HasPrefix(trimmed, "{") {
			inputs = append(inputs, []byte("["+trimmed+"]"))
		}

		for _, in := range inputs {
			bs, err := blockkit.UnmarshalBlocks(in)
			if err != nil {
				continue
			}

			if _, merr := json.Marshal(bs); merr != nil {
				t.Fatalf("marshal of decoded blocks: %v", merr)
			}

			for _, b := range bs {
				_ = b.Validate()
			}
		}
	})
}

// FuzzUnmarshalElements is FuzzUnmarshalBlocks for block elements.
func FuzzUnmarshalElements(f *testing.F) {
	seedFromTestdata(f, "block-elements_")
	f.Add([]byte(`[{"type":"button","text":{"type":"plain_text","text":"x"},"action_id":"a"}]`))
	f.Add([]byte(`[{"type":"made_up"}]`))

	f.Fuzz(func(t *testing.T, data []byte) {
		inputs := [][]byte{data}
		if trimmed := strings.TrimSpace(string(data)); strings.HasPrefix(trimmed, "{") {
			inputs = append(inputs, []byte("["+trimmed+"]"))
		}

		for _, in := range inputs {
			els, err := blockkit.UnmarshalElements(in)
			if err != nil {
				continue
			}

			if _, merr := json.Marshal(els); merr != nil {
				t.Fatalf("marshal of decoded elements: %v", merr)
			}

			for _, e := range els {
				_ = e.Validate()
			}
		}
	})
}
