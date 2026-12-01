package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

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
		Version:       Version,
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
	// --json switches agent-help to its structured form. Data commands print
	// only JSON for now, so there it changes nothing (ADR 0002).
	cmd.PersistentFlags().Bool("json", false, "Print JSON (agent-help: the structured form; elsewhere JSON is the only output for now)")
	// --version prints exactly what the version command prints. The JSON
	// goes in as a quoted template string, so no version text can act as
	// template syntax.
	cmd.SetVersionTemplate(`{{print ` + strconv.Quote(versionJSON()) + `}}`)
	cmd.SetFlagErrorFunc(flagError)
	cmd.AddCommand(newContactsCmd(), newVersionCmd(), newAgentHelpCmd(), newAuthCmd())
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
			if _, err := io.WriteString(cmd.OutOrStdout(), versionJSON()); err != nil {
				return fmt.Errorf("write version: %w", err)
			}
			return nil
		},
	}
}

// versionJSON is what version and --version print.
func versionJSON() string {
	var b strings.Builder
	if err := printJSON(&b, versionInfo{Version: Version}); err != nil {
		panic(err) // a struct of one string always encodes
	}
	return b.String()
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

// runExamplesAs rewrites the examples of cmd and its subcommands as runs of
// root.
func runExamplesAs(cmd *cobra.Command, root string) {
	cmd.Example = runAs(cmd.Example, root)
	for _, c := range cmd.Commands() {
		runExamplesAs(c, root)
	}
}
