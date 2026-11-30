package main

import (
	"fmt"
	"os"

	"github.com/mguilarducci/mf-digisac/cmd/mf-digisac/cli"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
