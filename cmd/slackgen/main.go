// Command slackgen generates go-slack's code from the pinned specifications and prints app
// manifests for a deployment.
//
//	slackgen generate -specs specs -root .          # regenerate *_gen.go (go generate)
//	slackgen manifest -config deploy.json [-format yaml|json]
//
// The manifest subcommand reads an app.Config as JSON (the same struct the app package's
// options build) and prints the manifest with exactly the scopes that deployment needs.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jplimack/go-slack/app"
	"github.com/jplimack/go-slack/internal/gen"
)

var (
	errUsage  = errors.New("usage: slackgen generate|manifest [flags]")
	errFormat = errors.New("-format must be yaml or json")
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "slackgen:", err)
		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "generate":
		fs := flag.NewFlagSet("generate", flag.ContinueOnError)
		fs.SetOutput(stderr)
		specs := fs.String("specs", "specs", "directory holding the pinned specifications")
		root := fs.String("root", ".", "module root to write generated files under")
		if err := fs.Parse(args[1:]); err != nil {
			return fmt.Errorf("generate: %w", err)
		}
		if err := gen.Write(*specs, *root); err != nil {
			return fmt.Errorf("generate: %w", err)
		}
		return nil
	case "manifest":
		fs := flag.NewFlagSet("manifest", flag.ContinueOnError)
		fs.SetOutput(stderr)
		cfgPath := fs.String("config", "", "deployment config (JSON app.Config)")
		format := fs.String("format", "yaml", "yaml or json")
		if err := fs.Parse(args[1:]); err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
		return printManifest(*cfgPath, *format, stdout, stderr)
	}
	return errUsage
}

func printManifest(cfgPath, format string, stdout, stderr io.Writer) error {
	if cfgPath == "" {
		return fmt.Errorf("manifest: %w", errUsage)
	}
	b, err := os.ReadFile(filepath.Clean(cfgPath))
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	var cfg app.Config
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&cfg); err != nil {
		return fmt.Errorf("decode %s: %w", cfgPath, err)
	}
	m, err := app.FromConfig(cfg).Manifest()
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	var out []byte
	switch format {
	case "yaml":
		out, err = m.YAML()
	case "json":
		out, err = m.JSON()
	default:
		return errFormat
	}
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	if cfg.SocketMode {
		fmt.Fprintln(stderr, "note: Socket Mode needs an app-level token with the connections:write scope (created in the app settings, not part of the manifest)")
	}
	_, err = stdout.Write(out)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
