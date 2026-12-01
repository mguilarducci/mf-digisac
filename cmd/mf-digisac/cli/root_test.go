package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestEveryExampleRunsTheExecutable guards that runAs can rewrite every
// example: each command line of an example runs the executable.
func TestEveryExampleRunsTheExecutable(t *testing.T) {
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		for _, line := range strings.Split(cmd.Example, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if !commandRun.MatchString(line) {
				t.Errorf("%s example %q does not run %q", cmd.CommandPath(), line, executable)
			}
		}
		for _, c := range cmd.Commands() {
			walk(c)
		}
	}
	walk(NewRootCmd())
}

func TestExamplesNameThePluginCommandUnderMF(t *testing.T) {
	stdout, _, err := run(t, map[string]string{"MF_PLUGIN_NAME": "digisac"}, "", "auth", "login", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if want := pluginName + " auth login"; !strings.Contains(stdout, want) {
		t.Errorf("help = %q, want examples running %q", stdout, want)
	}
}
