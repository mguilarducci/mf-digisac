package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/spf13/cobra"
)

// executable is the name of the shipped binary (.goreleaser.yaml), which
// every example runs.
const executable = "mf-digisac"

// pluginName is the command as an mf plugin runs it.
const pluginName = "mf digisac"

// commandName is the command as the user runs it: mf digisac as an mf plugin
// (MF_PLUGIN_NAME set), else the executable.
func commandName() string {
	if os.Getenv("MF_PLUGIN_NAME") != "" {
		return pluginName
	}
	return executable
}

// Version will be linked by an ldflag during build.
var Version = "dev"

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           executable,
		Short:         "A read-only CLI for the Digisac API.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	// When run as an mf plugin (`mf digisac ...`), show that in help/usage.
	if name := commandName(); name != executable {
		cmd.Annotations = map[string]string{cobra.CommandDisplayNameAnnotation: name}
	}
	cmd.PersistentFlags().StringP("output", "o", "table", "Output format: table or json")
	cmd.AddCommand(newVersionCmd(), newAuthCmd())
	// --help prints each example as written: make it run the name the user
	// runs.
	runExamplesAs(cmd, cmd.DisplayName())
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the plugin version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "mf-digisac "+Version)
		},
	}
}

// debugWriter is where the API trace goes: the command's stderr when
// DIGISAC_DEBUG=api, else nil (no trace).
func debugWriter(cmd *cobra.Command) io.Writer {
	if os.Getenv("DIGISAC_DEBUG") == "api" {
		return cmd.ErrOrStderr()
	}
	return nil
}

func isJSONOutput(cmd *cobra.Command) bool {
	out, err := cmd.Flags().GetString("output")
	return err == nil && out == "json"
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

// commandRun is a run of the command as examples write it: the executable
// at the start of a word, then a space.
var commandRun = regexp.MustCompile("(^|[\\s`])" + regexp.QuoteMeta(executable) + " ")

// runAs rewrites every run of the command in text as a run of root, the name
// the user runs, so they copy the command they can run.
func runAs(text, root string) string {
	return commandRun.ReplaceAllString(text, "${1}"+root+" ")
}

// runExamplesAs rewrites the examples of cmd and its subcommands as runs of
// root.
func runExamplesAs(cmd *cobra.Command, root string) {
	cmd.Example = runAs(cmd.Example, root)
	for _, c := range cmd.Commands() {
		runExamplesAs(c, root)
	}
}
