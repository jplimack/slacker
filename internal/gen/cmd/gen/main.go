// Command gen is what go generate runs. It imports only internal/gen, so it builds even when
// the generated files are missing or stale; cmd/slackgen exposes the same step to users.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/jplimack/go-slack/internal/gen"
)

func main() {
	specs := flag.String("specs", "specs", "directory holding the pinned specifications")
	root := flag.String("root", ".", "module root to write generated files under")
	flag.Parse()
	if err := gen.Write(*specs, *root); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}
