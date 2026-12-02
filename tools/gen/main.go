// Command gen is what go generate runs (make generate). It imports only internal/gen, so it
// builds even when the generated files are missing or stale.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tx0tx/slacker/internal/gen"
)

func main() {
	specs := flag.String("specs", "api", "directory holding the pinned specifications")
	root := flag.String("root", ".", "module root to write generated files under")
	flag.Parse()
	if err := gen.Write(*specs, *root); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}
