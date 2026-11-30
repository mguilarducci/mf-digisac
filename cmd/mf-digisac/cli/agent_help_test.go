package cli

import (
	"strings"
	"testing"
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

func TestEveryCommandIsClassified(t *testing.T) {
	for _, path := range commandPaths(NewRootCmd(), nil) {
		key := strings.Join(path, " ")
		if _, ok := commandClasses[key]; !ok {
			t.Errorf("%q is missing from commandClasses", key)
		}
	}
}
