package main

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"

	"github.com/Soroban-CII/soroindex/pkg/sepmeta"
	"github.com/Soroban-CII/soroindex/internal/clierr"
)

func init() {
	commands["version"] = command{
		summary: "print the binary version",
		run:     runVersion,
	}
}

// runVersion prints the build version and the Go toolchain that built it,
// so bug reports carry enough to reproduce a build.
func runVersion(args []string, stdout, stderr io.Writer) int {
	jsonMode := jsonRequested(args)
	fs := newFlagSet("version", stderr, jsonMode)
	fs.Bool("json", false, "print version as JSON")
	if err := parse(fs, args); err != nil {
		return readExit("version", err, stderr, jsonMode)
	}
	if fs.NArg() != 0 {
		return fail(stderr, jsonMode, "version", clierr.Newf("bad_request", "takes no arguments"))
	}
	if f := fs.Lookup("json"); f != nil && f.Value.String() == "true" {
		data := map[string]string{
			"version":    version,
			"go_version": runtime.Version(),
			"os_arch":    runtime.GOOS + "/" + runtime.GOARCH,
			"parser":     sepmeta.ParserVersion,
		}
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(data); err != nil {
			return exitError
		}
		return exitOK
	}
	if _, err := fmt.Fprintf(stdout, "sep47idx %s (%s, %s/%s)\n", version, runtime.Version(), runtime.GOOS, runtime.GOARCH); err != nil {
		return fail(stderr, jsonMode, "version", err)
	}
	return exitOK
}
