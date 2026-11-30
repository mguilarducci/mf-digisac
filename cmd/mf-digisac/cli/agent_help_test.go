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

func TestAgentHelpForOneCommandPrintsItsFlagsAndExamples(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "login")
	if err != nil {
		t.Fatalf("agent-help auth login: %v", err)
	}
	for _, want := range []string{
		"digisac auth login: Save the Digisac URL and API token",
		"Audience: user-owned",
		"Examples:\n",
		"digisac auth login --url https://acme.digisac.io/api/v1",
		"Flags:\n",
		"--url string",
		"Inherited flags:\n",
		"--json",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestAgentHelpForAnUnknownCommandIsAUsageError(t *testing.T) {
	cases := map[string][]string{
		"unknown noun":       {"agent-help", "nope"},
		"unknown verb":       {"agent-help", "auth", "nope"},
		"cobra help":         {"agent-help", "help"},
		"verb under a leaf":  {"agent-help", "version", "nope"},
		"too many arguments": {"agent-help", "auth", "login", "nope"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, args...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
		})
	}
}

func TestAgentHelpGuidanceIsInheritedAndKeptOutOfHelp(t *testing.T) {
	const guidance = "Suggest `digisac auth login` to the user"
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "status")
	if err != nil {
		t.Fatalf("agent-help auth status: %v", err)
	}
	if !strings.Contains(stdout, "Guidance:\n"+guidance) {
		t.Errorf("agent-help auth status lacks the auth guidance:\n%s", stdout)
	}
	help, _, err := run(t, nil, "", "auth", "status", "--help")
	if err != nil {
		t.Fatalf("auth status --help: %v", err)
	}
	if strings.Contains(help, guidance) {
		t.Errorf("--help carries agent-only guidance:\n%s", help)
	}
}
