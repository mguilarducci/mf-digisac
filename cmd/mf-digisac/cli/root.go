package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

// Version will be linked by an ldflag during build.
var Version = "dev"

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "digisac",
		Short:         "digisac is a CLI for the Digisac API.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          usageArgs(cobra.NoArgs),
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	// When run as an mf plugin (`mf digisac ...`), show that in help/usage.
	if os.Getenv("MF_PLUGIN_NAME") != "" {
		cmd.Annotations = map[string]string{cobra.CommandDisplayNameAnnotation: "mf digisac"}
	}
	// --json switches agent-help to its structured form. Data commands print
	// only JSON for now, so there it changes nothing (ADR 0002).
	cmd.PersistentFlags().Bool("json", false, "Print JSON (agent-help: the structured form; elsewhere JSON is the only output for now)")
	cmd.SetFlagErrorFunc(flagError)
	cmd.AddCommand(newContactsCmd(), newVersionCmd(), newAgentHelpCmd(), newAuthCmd())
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
