package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// The Use of the verbs every noun shares.
const (
	useList = "list"
	useGet  = "get <id>"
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
	// --version prints exactly what the version command prints. The JSON
	// goes in as a quoted template string, so no version text can act as
	// template syntax.
	cmd.SetVersionTemplate(`{{print ` + strconv.Quote(versionJSON()) + `}}`)
	cmd.SetFlagErrorFunc(flagError)
	cmd.AddCommand(newContactsCmd(), newTimelineCmd(), newMessagesCmd(), newCommentsCmd(), newEventsCmd(), newVersionCmd(), newAgentHelpCmd(), newAuthCmd())
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Args:  usageArgs(cobra.NoArgs),
		Short: "Print the plugin version",
		Example: `  # The version, as JSON
  digisac version`,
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
