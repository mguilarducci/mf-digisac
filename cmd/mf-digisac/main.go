package main

import (
	"fmt"
	"os"

	"github.com/mguilarducci/mf-digisac/cmd/mf-digisac/cli"
)

// main is the only place that prints an error and exits: one JSON line on
// stderr, nothing on stdout, and the exit code derived from the error's code.
func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		e := cli.AsError(err)
		fmt.Fprintln(os.Stderr, e.JSON())
		os.Exit(e.ExitCode())
	}
}
