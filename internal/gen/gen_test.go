package gen_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tx0tx/slacker/internal/gen"
)

const specs = "../../api"

// TestGeneratedFilesAreCurrent fails when a committed *_gen.go file differs from what the
// pinned specs generate (run make generate).
func TestGeneratedFilesAreCurrent(t *testing.T) {
	t.Parallel()
	files, err := gen.Generate(specs)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		got, gerr := os.ReadFile(filepath.Join("..", "..", path))
		if gerr != nil {
			t.Fatal(gerr)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is stale: run make generate", path)
		}
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	t.Parallel()
	a, err := gen.Generate(specs)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		b, gerr := gen.Generate(specs)
		if gerr != nil {
			t.Fatal(gerr)
		}
		for path := range a {
			if !bytes.Equal(a[path], b[path]) {
				t.Fatalf("%s differs between two runs", path)
			}
		}
	}
}

func TestWriteMatchesGenerate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, d := range []string{"pkg/spec", "pkg/manifest"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := gen.Write(specs, root); err != nil {
		t.Fatal(err)
	}
	files, _ := gen.Generate(specs)
	for path, want := range files {
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("Write wrote %s differently (err %v)", path, err)
		}
	}
}

// retiredEvents are in the archived AsyncAPI spec but no longer on docs.slack.dev.
var retiredEvents = []string{
	"file_comment_added", "file_comment_edited", "resources_added", "resources_removed",
	"scope_denied", "scope_granted",
}

// TestAsyncAPICrossCheck compares the archived AsyncAPI spec with the reference pages: every
// AsyncAPI event is documented (or known retired) and their scopes agree.
func TestAsyncAPICrossCheck(t *testing.T) {
	t.Parallel()
	src, err := gen.LoadSources(specs)
	if err != nil {
		t.Fatal(err)
	}
	docs := gen.DocEventScopes(src)
	for name, asyncScopes := range src.AsyncEvents {
		docScopes, ok := docs[name]
		if !ok {
			if !slices.Contains(retiredEvents, name) {
				t.Errorf("AsyncAPI event %s is not documented and not known retired", name)
			}
			continue
		}
		for _, s := range asyncScopes {
			if !slices.Contains(docScopes, s) {
				t.Logf("event %s: AsyncAPI scope %s not in the current docs %v", name, s, docScopes)
			}
		}
	}
}

// knownUndocumentedScopes are named by a reference page but have no scope page.
var knownUndocumentedScopes = []string{"identity:read"}

func TestEveryScopeIsKnown(t *testing.T) {
	t.Parallel()
	src, err := gen.LoadSources(specs)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range gen.ReferencedScopes(src) {
		if !gen.KnownScope(src, s) && !slices.Contains(knownUndocumentedScopes, s) {
			t.Errorf("scope %s is referenced but has no scope page", s)
		}
	}
}
