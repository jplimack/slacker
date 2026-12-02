package app_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/tx0tx/slacker/pkg/app"
)

// FuzzConfigManifest loads a Config from JSON, as a config file would supply it, and derives the
// manifest: building may return an error but must not panic, and an accepted manifest must encode.
func FuzzConfigManifest(f *testing.F) {
	b, err := json.Marshal(deployBot().Config())
	if err != nil {
		f.Fatal(err)
	}

	f.Add(b)
	f.Add([]byte(`{}`))

	if golden, rerr := os.ReadFile("testdata/deploy_bot.json"); rerr == nil {
		f.Add(golden)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var cfg app.Config
		if json.Unmarshal(data, &cfg) != nil {
			return
		}

		m, merr := app.FromConfig(cfg).Manifest()
		if merr != nil {
			return
		}

		if _, jerr := m.JSON(); jerr != nil {
			t.Fatalf("JSON of an accepted manifest: %v", jerr)
		}

		if _, yerr := m.YAML(); yerr != nil {
			t.Fatalf("YAML of an accepted manifest: %v", yerr)
		}
	})
}
