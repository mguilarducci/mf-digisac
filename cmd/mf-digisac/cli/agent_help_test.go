package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestAgentHelpPrintsOverviewAndFooterByAudience(t *testing.T) {
	stdout, stderr, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	for _, want := range []string{
		"read-only",
		"Never call the Digisac API directly",
		"never read the saved token",
		"read-only, safe to run:\n    agent-help · version\n",
		"the user's, suggest and don't run:\n    auth\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

// advertisedPaths lists the argv of every command agent-help shows.
func advertisedPaths(cmd *cobra.Command, prefix []string) [][]string {
	var paths [][]string
	for _, sub := range advertised(cmd) {
		path := append(slices.Clone(prefix), sub.Name())
		paths = append(paths, path)
		paths = append(paths, advertisedPaths(sub, path)...)
	}
	return paths
}

func TestEveryCommandIsClassified(t *testing.T) {
	for _, path := range advertisedPaths(NewRootCmd(), nil) {
		key := strings.Join(path, " ")
		if _, ok := commandClasses[key]; !ok {
			t.Errorf("%q is missing from commandClasses", key)
		}
	}
}
