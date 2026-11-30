package cli

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestVersionPrintsJSON(t *testing.T) {
	stdout, stderr, err := run(t, nil, "", "version")
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	if want := map[string]any{"version": "dev"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

// commandPaths lists the argv of every command in the tree.
func commandPaths(cmd *cobra.Command, prefix []string) [][]string {
	var paths [][]string
	for _, sub := range cmd.Commands() {
		path := append(slices.Clone(prefix), sub.Name())
		paths = append(paths, path)
		paths = append(paths, commandPaths(sub, path)...)
	}
	return paths
}

func TestJSONFlagIsAcceptedOnEveryCommand(t *testing.T) {
	for _, path := range commandPaths(NewRootCmd(), nil) {
		t.Run(strings.Join(path, " "), func(t *testing.T) {
			if _, _, err := run(t, nil, "", append(path, "--json", "--help")...); err != nil {
				t.Errorf("%v --json: %v", path, err)
			}
		})
	}
}

func TestJSONFlagChangesNothing(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"auth", "status"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			srv := fakeDigisac(t)
			plain, _, err := run(t, envCredentials(srv), "", args...)
			if err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			withJSON, stderr, err := run(t, envCredentials(srv), "", append(args, "--json")...)
			if err != nil {
				t.Fatalf("%v --json: %v", args, err)
			}
			if withJSON != plain {
				t.Errorf("--json stdout = %q, want %q", withJSON, plain)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestHelpIsText(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"auth", "status", "--help"}, {"version", "--json", "--help"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, _, err := run(t, nil, "", args...)
			if err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			if !strings.Contains(stdout, "Usage:") || json.Valid([]byte(stdout)) {
				t.Errorf("stdout = %q, want help text", stdout)
			}
		})
	}
}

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
