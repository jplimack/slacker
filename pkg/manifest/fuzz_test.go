package manifest_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tx0tx/slacker/pkg/manifest"
)

// FuzzParse feeds Parse arbitrary bytes: it may reject them, but only with ErrInvalid, and a
// manifest it accepts must encode to JSON and YAML and parse again.
func FuzzParse(f *testing.F) {
	files, err := filepath.Glob("testdata/*.json")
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

	f.Add([]byte(`{}`))
	f.Add([]byte(`null`))

	f.Fuzz(func(t *testing.T, data []byte) {
		m, perr := manifest.Parse(data)
		if perr != nil {
			if !errors.Is(perr, manifest.ErrInvalid) {
				t.Fatalf("error %v does not match ErrInvalid", perr)
			}

			return
		}

		j, jerr := m.JSON()
		if jerr != nil {
			t.Fatalf("JSON of an accepted manifest: %v", jerr)
		}

		if _, yerr := m.YAML(); yerr != nil {
			t.Fatalf("YAML of an accepted manifest: %v", yerr)
		}

		if _, rerr := manifest.Parse(j); rerr != nil {
			t.Fatalf("re-parse of own JSON: %v", rerr)
		}
	})
}
