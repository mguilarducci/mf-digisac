package cli

import (
	"io"
	"os"
	"regexp"

	"github.com/spf13/cobra"
)

// executable is the name of the shipped binary (.goreleaser.yaml), which
// every example and hint runs.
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
		SilenceUsage:  true,
		SilenceErrors: true,
		// No Args: cobra then rejects an unknown command while it resolves
		// the command line, before --help can print the root's help.
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	// When run as an mf plugin (`mf digisac ...`), show that in help/usage.
	if name := commandName(); name != executable {
		cmd.Annotations = map[string]string{cobra.CommandDisplayNameAnnotation: name}
	}
	// Only JSON is built for now, so --json changes nothing (ADR 0002).
	cmd.PersistentFlags().Bool("json", false, "Print JSON (the only output for now)")
	cmd.SetFlagErrorFunc(flagError)
	cmd.AddCommand(newVersionCmd(), newAuthCmd())
	// Add cobra's completion command now rather than at Execute, so its
	// argument errors are usage errors like every other command's.
	cmd.InitDefaultCompletionCmd()
	if completion, _, err := cmd.Find([]string{"completion"}); err == nil && completion != cmd {
		usageArgsTree(completion)
	}
	// --help prints each example as written: make it run the name the user
	// runs.
	runExamplesAs(cmd, cmd.DisplayName())
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the plugin version",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printJSON(cmd.OutOrStdout(), versionInfo{Version: Version})
		},
	}
}

// versionInfo is what version prints.
type versionInfo struct {
	Version string `json:"version"`
}

// debugWriter is where the API trace goes: the command's stderr when
// DIGISAC_DEBUG=api, else nil (no trace).
func debugWriter(cmd *cobra.Command) io.Writer {
	if os.Getenv("DIGISAC_DEBUG") == "api" {
		return cmd.ErrOrStderr()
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
