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
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	// When run as an mf plugin (`mf digisac ...`), show that in help/usage.
	if os.Getenv("MF_PLUGIN_NAME") != "" {
		cmd.Annotations = map[string]string{cobra.CommandDisplayNameAnnotation: "mf digisac"}
	}
	cmd.PersistentFlags().StringP("output", "o", "table", "Output format: table or json")
	cmd.AddCommand(newVersionCmd(), newAuthCmd())
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the plugin version",
		Args:  cobra.NoArgs,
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

func isJSONOutput(cmd *cobra.Command) bool {
	out, err := cmd.Flags().GetString("output")
	return err == nil && out == "json"
}
